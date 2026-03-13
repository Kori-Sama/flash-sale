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
	"github.com/kori/flash-sale/internal/store"
)

func main() {
	ctx := context.Background()
	runtime, err := app.NewRuntime(ctx, "payment-service", true, false)
	if err != nil {
		log.Fatal(err)
	}
	defer runtime.Close(context.Background())
	repo := store.New(runtime.DB)
	successWriter := events.NewWriter(runtime.Config.KafkaBrokers, events.TopicPaymentSucceeded)
	failWriter := events.NewWriter(runtime.Config.KafkaBrokers, events.TopicPaymentFailed)
	expiredWriter := events.NewWriter(runtime.Config.KafkaBrokers, events.TopicPaymentExpired)
	defer successWriter.Close()
	defer failWriter.Close()
	defer expiredWriter.Close()

	if !runtime.Config.ConsumerDisabled {
		go scanExpiredPayments(context.Background(), runtime, repo, expiredWriter)
	}

	router := chi.NewRouter()
	router.Use(metrics.Middleware("payment-service"))
	router.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		httpx.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	router.Handle("/metrics", metrics.Handler())
	router.Post("/payments", func(w http.ResponseWriter, r *http.Request) {
		userID := r.Header.Get("X-User-ID")
		var req model.CreatePaymentRequest
		if err := httpx.Decode(r, &req); err != nil {
			httpx.Error(w, http.StatusBadRequest, "invalid body")
			return
		}
		payment, err := repo.CreateOrGetPayment(r.Context(), userID, req.OrderID, runtime.Config.PaymentTTL)
		if err == store.ErrNotFound {
			httpx.Error(w, http.StatusNotFound, "order not found")
			return
		}
		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, "failed to create payment")
			return
		}
		httpx.JSON(w, http.StatusCreated, payment)
	})
	router.Get("/payments/{paymentID}", func(w http.ResponseWriter, r *http.Request) {
		payment, err := repo.GetPayment(r.Context(), chi.URLParam(r, "paymentID"))
		if err == store.ErrNotFound {
			httpx.Error(w, http.StatusNotFound, "payment not found")
			return
		}
		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, "failed to load payment")
			return
		}
		httpx.JSON(w, http.StatusOK, payment)
	})
	router.Post("/payments/{paymentID}/mock-success", func(w http.ResponseWriter, r *http.Request) {
		transitionPayment(w, r, repo, successWriter, model.PaymentStatusSuccess)
	})
	router.Post("/payments/{paymentID}/mock-fail", func(w http.ResponseWriter, r *http.Request) {
		transitionPayment(w, r, repo, failWriter, model.PaymentStatusFailed)
	})

	server := &http.Server{Addr: runtime.Config.HTTPAddr, Handler: otelhttp.NewHandler(router, "payment-service"), ReadHeaderTimeout: 5 * time.Second}
	runtime.Logger.Info("payment-service listening", "addr", runtime.Config.HTTPAddr)
	log.Fatal(server.ListenAndServe())
}

func transitionPayment(w http.ResponseWriter, r *http.Request, repo *store.Repository, writer *kafka.Writer, nextStatus string) {
	payment, order, changed, err := repo.TransitionPayment(r.Context(), chi.URLParam(r, "paymentID"), nextStatus)
	if err == store.ErrNotFound {
		httpx.Error(w, http.StatusNotFound, "payment not found")
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to transition payment")
		return
	}
	if changed {
		payload := events.PaymentResult{PaymentID: payment.ID, OrderID: order.ID, UserID: order.UserID, AttemptID: order.AttemptID, SeckillItemID: order.SeckillItemID, ProductID: order.ProductID, ResultAtUTC: time.Now().UTC().Format(time.RFC3339)}
		_ = events.PublishJSON(r.Context(), writer, payment.ID, payload)
	}
	httpx.JSON(w, http.StatusOK, payment)
}

func scanExpiredPayments(ctx context.Context, runtime *app.Runtime, repo *store.Repository, writer *kafka.Writer) {
	ticker := time.NewTicker(runtime.Config.ScanInterval)
	defer ticker.Stop()
	for range ticker.C {
		payments, err := repo.ListExpiredPayments(ctx, time.Now().UTC(), 100)
		if err != nil {
			continue
		}
		for _, payment := range payments {
			updated, order, changed, err := repo.TransitionPayment(ctx, payment.ID, model.PaymentStatusExpired)
			if err != nil || !changed {
				continue
			}
			payload := events.PaymentResult{PaymentID: updated.ID, OrderID: order.ID, UserID: order.UserID, AttemptID: order.AttemptID, SeckillItemID: order.SeckillItemID, ProductID: order.ProductID, ResultAtUTC: time.Now().UTC().Format(time.RFC3339)}
			_ = events.PublishJSON(ctx, writer, updated.ID, payload)
		}
	}
}
