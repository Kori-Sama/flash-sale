package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/segmentio/kafka-go"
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
	runtime, err := app.NewRuntime(ctx, "order-service", true, true)
	if err != nil {
		log.Fatal(err)
	}
	defer runtime.Close(context.Background())
	repo := store.New(runtime.DB)
	orderCreatedWriter := events.NewWriter(runtime.Config.KafkaBrokers, events.TopicOrderCreated)
	stockReleasedWriter := events.NewWriter(runtime.Config.KafkaBrokers, events.TopicStockReleased)
	defer orderCreatedWriter.Close()
	defer stockReleasedWriter.Close()

	if !runtime.Config.ConsumerDisabled {
		go consumeOrderRequests(context.Background(), runtime, repo, orderCreatedWriter, stockReleasedWriter)
		go consumePaymentResults(context.Background(), runtime, repo, events.TopicPaymentSucceeded, "order-service-payment-succeeded", stockReleasedWriter)
		go consumePaymentResults(context.Background(), runtime, repo, events.TopicPaymentFailed, "order-service-payment-failed", stockReleasedWriter)
		go consumePaymentResults(context.Background(), runtime, repo, events.TopicPaymentExpired, "order-service-payment-expired", stockReleasedWriter)
	}

	router := chi.NewRouter()
	router.Use(metrics.Middleware("order-service"))
	router.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		httpx.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	router.Handle("/metrics", metrics.Handler())
	router.Get("/orders", func(w http.ResponseWriter, r *http.Request) {
		userID := r.Header.Get("X-User-ID")
		orders, err := repo.ListOrdersByUser(r.Context(), userID)
		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, "failed to load orders")
			return
		}
		httpx.JSON(w, http.StatusOK, orders)
	})
	router.Get("/orders/{orderID}", func(w http.ResponseWriter, r *http.Request) {
		userID := r.Header.Get("X-User-ID")
		order, err := repo.GetOrderByUser(r.Context(), userID, chi.URLParam(r, "orderID"))
		if err == store.ErrNotFound {
			httpx.Error(w, http.StatusNotFound, "order not found")
			return
		}
		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, "failed to load order")
			return
		}
		httpx.JSON(w, http.StatusOK, order)
	})

	server := &http.Server{Addr: runtime.Config.HTTPAddr, Handler: otelhttp.NewHandler(router, "order-service"), ReadHeaderTimeout: 5 * time.Second}
	runtime.Logger.Info("order-service listening", "addr", runtime.Config.HTTPAddr)
	log.Fatal(server.ListenAndServe())
}

func consumeOrderRequests(ctx context.Context, runtime *app.Runtime, repo *store.Repository, orderCreatedWriter, stockReleasedWriter *kafka.Writer) {
	reader := events.NewReader(runtime.Config.KafkaBrokers, events.TopicSeckillOrderRequested, "order-service-order-requested")
	defer reader.Close()
	for {
		msg, err := reader.FetchMessage(ctx)
		if err != nil {
			runtime.Logger.Error("order request consumer stopped", "error", err)
			return
		}
		var payload events.SeckillOrderRequested
		if err := events.DecodeMessage(msg, &payload); err != nil {
			_ = reader.CommitMessages(ctx, msg)
			continue
		}
		order, created, err := repo.CreateOrderFromAttempt(ctx, payload, runtime.Config.PaymentTTL)
		if err != nil {
			_ = redisx.SetAttemptStatus(ctx, runtime.Redis, payload.AttemptID, model.AttemptStatusRejected, map[string]string{"reason": "ORDER_CREATE_FAILED"}, runtime.Config.AttemptTTL)
			_ = events.PublishJSON(ctx, stockReleasedWriter, payload.AttemptID, events.StockReleased{AttemptID: payload.AttemptID, UserID: payload.UserID, SeckillItemID: payload.SeckillItemID, ReleasedAtUTC: time.Now().UTC().Format(time.RFC3339)})
			_ = reader.CommitMessages(ctx, msg)
			continue
		}
		_ = redisx.SetAttemptStatus(ctx, runtime.Redis, payload.AttemptID, model.AttemptStatusOrderCreated, map[string]string{"order_id": order.ID}, runtime.Config.AttemptTTL)
		if created {
			_ = events.PublishJSON(ctx, orderCreatedWriter, order.ID, events.OrderCreated{OrderID: order.ID, AttemptID: order.AttemptID, UserID: order.UserID, SeckillItemID: order.SeckillItemID, ProductID: order.ProductID, AmountCents: order.AmountCents, CreatedAtUTC: order.CreatedAt.UTC().Format(time.RFC3339)})
		}
		_ = reader.CommitMessages(ctx, msg)
	}
}

func consumePaymentResults(ctx context.Context, runtime *app.Runtime, repo *store.Repository, topic, groupID string, stockReleasedWriter *kafka.Writer) {
	reader := events.NewReader(runtime.Config.KafkaBrokers, topic, groupID)
	defer reader.Close()
	for {
		msg, err := reader.FetchMessage(ctx)
		if err != nil {
			runtime.Logger.Error("payment result consumer stopped", "topic", topic, "error", err)
			return
		}
		var payload events.PaymentResult
		if err := events.DecodeMessage(msg, &payload); err != nil {
			_ = reader.CommitMessages(ctx, msg)
			continue
		}
		if topic == events.TopicPaymentSucceeded {
			if _, changed, err := repo.MarkOrderPaid(ctx, payload.OrderID); err == nil && changed {
				_ = redisx.SetAttemptStatus(ctx, runtime.Redis, payload.AttemptID, model.AttemptStatusPaid, map[string]string{"order_id": payload.OrderID}, runtime.Config.AttemptTTL)
			}
		} else {
			if _, changed, err := repo.MarkOrderCancelled(ctx, payload.OrderID); err == nil && changed {
				_ = redisx.SetAttemptStatus(ctx, runtime.Redis, payload.AttemptID, model.AttemptStatusCancelled, map[string]string{"order_id": payload.OrderID}, runtime.Config.AttemptTTL)
				_ = events.PublishJSON(ctx, stockReleasedWriter, payload.AttemptID, events.StockReleased{AttemptID: payload.AttemptID, UserID: payload.UserID, SeckillItemID: payload.SeckillItemID, ReleasedAtUTC: time.Now().UTC().Format(time.RFC3339)})
			}
		}
		_ = reader.CommitMessages(ctx, msg)
	}
}
