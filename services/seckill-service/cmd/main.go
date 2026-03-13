package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	"github.com/kori/flash-sale/internal/app"
	"github.com/kori/flash-sale/internal/events"
	"github.com/kori/flash-sale/internal/httpx"
	"github.com/kori/flash-sale/internal/metrics"
	"github.com/kori/flash-sale/internal/model"
	"github.com/kori/flash-sale/internal/redisx"
	"github.com/kori/flash-sale/internal/store"
)

func main() {
	ctx := context.Background()
	runtime, err := app.NewRuntime(ctx, "seckill-service", true, true)
	if err != nil {
		log.Fatal(err)
	}
	defer runtime.Close(context.Background())
	repo := store.New(runtime.DB)
	writer := events.NewWriter(runtime.Config.KafkaBrokers, events.TopicSeckillOrderRequested)
	defer writer.Close()

	if !runtime.Config.ConsumerDisabled {
		go consumeStockRelease(context.Background(), runtime)
	}

	router := chi.NewRouter()
	router.Use(metrics.Middleware("seckill-service"))
	router.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		httpx.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	router.Handle("/metrics", metrics.Handler())
	router.Post("/attempts", func(w http.ResponseWriter, r *http.Request) {
		userID := r.Header.Get("X-User-ID")
		if userID == "" {
			httpx.Error(w, http.StatusUnauthorized, "missing user identity")
			return
		}
		var req model.CreateAttemptRequest
		if err := httpx.Decode(r, &req); err != nil {
			httpx.Error(w, http.StatusBadRequest, "invalid body")
			return
		}
		item, err := repo.GetSeckillItem(r.Context(), req.SeckillItemID)
		if err == store.ErrNotFound {
			httpx.Error(w, http.StatusNotFound, "seckill item not found")
			return
		}
		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, "failed to load seckill item")
			return
		}
		if err := redisx.WarmStock(r.Context(), runtime.Redis, item.ID, item.StockTotal); err != nil {
			httpx.Error(w, http.StatusInternalServerError, "failed to warm stock")
			return
		}
		attemptID := uuid.NewString()
		script := redis.NewScript(redisx.AcquireAttemptScript)
		result, err := script.Run(r.Context(), runtime.Redis, []string{
			redisx.StockKey(item.ID),
			redisx.UserLockKey(item.ID, userID),
			redisx.AttemptKey(attemptID),
		},
			time.Now().UnixMilli(),
			item.SessionStartsAt.UnixMilli(),
			item.SessionEndsAt.UnixMilli(),
			attemptID,
			userID,
			item.ProductID,
			item.ID,
			strconv.FormatInt(item.PriceCents, 10),
			int(runtime.Config.AttemptTTL/time.Second),
		).Result()
		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, "failed to process attempt")
			return
		}
		queued, reason := parseAcquireResult(result)
		if !queued {
			_ = redisx.SetAttemptStatus(r.Context(), runtime.Redis, attemptID, model.AttemptStatusRejected, map[string]string{
				"reason":          reason,
				"user_id":         userID,
				"product_id":      item.ProductID,
				"seckill_item_id": item.ID,
			}, runtime.Config.AttemptTTL)
			httpx.JSON(w, http.StatusOK, model.CreateAttemptResponse{AttemptID: attemptID, Status: model.AttemptStatusRejected, Reason: reason})
			return
		}
		payload := events.SeckillOrderRequested{AttemptID: attemptID, UserID: userID, ProductID: item.ProductID, SeckillItemID: item.ID, AmountCents: item.PriceCents, RequestedAtUTC: time.Now().UTC().Format(time.RFC3339)}
		if err := events.PublishJSON(r.Context(), writer, attemptID, payload); err != nil {
			_ = redisx.ReleaseStock(r.Context(), runtime.Redis, item.ID, userID)
			_ = redisx.SetAttemptStatus(r.Context(), runtime.Redis, attemptID, model.AttemptStatusRejected, map[string]string{"reason": "ENQUEUE_FAILED"}, runtime.Config.AttemptTTL)
			httpx.Error(w, http.StatusServiceUnavailable, "failed to queue attempt")
			return
		}
		httpx.JSON(w, http.StatusAccepted, model.CreateAttemptResponse{AttemptID: attemptID, Status: model.AttemptStatusQueued})
	})
	router.Get("/attempts/{attemptID}", func(w http.ResponseWriter, r *http.Request) {
		userID := r.Header.Get("X-User-ID")
		data, err := runtime.Redis.HGetAll(r.Context(), redisx.AttemptKey(chi.URLParam(r, "attemptID"))).Result()
		if err != nil || len(data) == 0 {
			httpx.Error(w, http.StatusNotFound, "attempt not found")
			return
		}
		if data["user_id"] != "" && data["user_id"] != userID {
			httpx.Error(w, http.StatusNotFound, "attempt not found")
			return
		}
		amount, _ := strconv.ParseInt(data["amount_cents"], 10, 64)
		httpx.JSON(w, http.StatusOK, model.Attempt{
			AttemptID:     data["attempt_id"],
			Status:        data["status"],
			Reason:        data["reason"],
			UserID:        data["user_id"],
			ProductID:     data["product_id"],
			SeckillItemID: data["seckill_item_id"],
			OrderID:       data["order_id"],
			AmountCents:   amount,
			UpdatedAt:     data["updated_at"],
		})
	})

	server := &http.Server{Addr: runtime.Config.HTTPAddr, Handler: otelhttp.NewHandler(router, "seckill-service"), ReadHeaderTimeout: 5 * time.Second}
	runtime.Logger.Info("seckill-service listening", "addr", runtime.Config.HTTPAddr)
	log.Fatal(server.ListenAndServe())
}

func consumeStockRelease(ctx context.Context, runtime *app.Runtime) {
	reader := events.NewReader(runtime.Config.KafkaBrokers, events.TopicStockReleased, "seckill-service-stock-release")
	defer reader.Close()
	for {
		msg, err := reader.FetchMessage(ctx)
		if err != nil {
			runtime.Logger.Error("stock release consumer stopped", "error", err)
			return
		}
		var payload events.StockReleased
		if err := events.DecodeMessage(msg, &payload); err == nil {
			_ = redisx.ReleaseStock(ctx, runtime.Redis, payload.SeckillItemID, payload.UserID)
			_ = redisx.SetAttemptStatus(ctx, runtime.Redis, payload.AttemptID, model.AttemptStatusCancelled, map[string]string{"reason": "STOCK_RELEASED"}, runtime.Config.AttemptTTL)
		}
		_ = reader.CommitMessages(ctx, msg)
	}
}

func parseAcquireResult(value any) (bool, string) {
	result, ok := value.([]any)
	if !ok || len(result) != 2 {
		return false, "UNKNOWN"
	}
	queued := fmt.Sprint(result[0]) == "1"
	return queued, fmt.Sprint(result[1])
}
