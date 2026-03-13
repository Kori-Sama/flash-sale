package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	"github.com/kori/flash-sale/internal/app"
	"github.com/kori/flash-sale/internal/httpx"
	"github.com/kori/flash-sale/internal/jwtx"
	"github.com/kori/flash-sale/internal/metrics"
	"github.com/kori/flash-sale/internal/model"
	"github.com/kori/flash-sale/internal/store"
)

func main() {
	ctx := context.Background()
	runtime, err := app.NewRuntime(ctx, "auth-service", true, true)
	if err != nil {
		log.Fatal(err)
	}
	defer runtime.Close(context.Background())
	repo := store.New(runtime.DB)

	router := chi.NewRouter()
	router.Use(metrics.Middleware("auth-service"))
	router.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		httpx.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	router.Handle("/metrics", metrics.Handler())
	router.Post("/sms/send", func(w http.ResponseWriter, r *http.Request) {
		var req model.SMSRequest
		if err := httpx.Decode(r, &req); err != nil {
			httpx.Error(w, http.StatusBadRequest, "invalid body")
			return
		}
		if strings.TrimSpace(req.Phone) == "" {
			httpx.Error(w, http.StatusBadRequest, "phone is required")
			return
		}
		code := runtime.Config.MockSMSCode
		key := smsKey(req.Phone)
		if err := runtime.Redis.Set(r.Context(), key, code, runtime.Config.SMSCodeTTL).Err(); err != nil {
			httpx.Error(w, http.StatusInternalServerError, "failed to store sms code")
			return
		}
		httpx.JSON(w, http.StatusOK, model.SMSResponse{Phone: req.Phone, Code: code, ExpiresIn: int64(runtime.Config.SMSCodeTTL / time.Second)})
	})
	router.Post("/login", func(w http.ResponseWriter, r *http.Request) {
		var req model.LoginRequest
		if err := httpx.Decode(r, &req); err != nil {
			httpx.Error(w, http.StatusBadRequest, "invalid body")
			return
		}
		stored, err := runtime.Redis.Get(r.Context(), smsKey(req.Phone)).Result()
		if err != nil || stored != req.Code {
			httpx.Error(w, http.StatusUnauthorized, "invalid verification code")
			return
		}
		user, err := repo.EnsureUserByPhone(r.Context(), req.Phone)
		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, "failed to upsert user")
			return
		}
		token, err := jwtx.Sign(runtime.Config.JWTSecret, user.ID, user.Phone, time.Now().UTC())
		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, "failed to sign token")
			return
		}
		_ = runtime.Redis.Del(r.Context(), smsKey(req.Phone)).Err()
		httpx.JSON(w, http.StatusOK, model.LoginResponse{Token: token, User: user})
	})

	server := &http.Server{Addr: runtime.Config.HTTPAddr, Handler: otelhttp.NewHandler(router, "auth-service"), ReadHeaderTimeout: 5 * time.Second}
	runtime.Logger.Info("auth-service listening", "addr", runtime.Config.HTTPAddr)
	log.Fatal(server.ListenAndServe())
}

func smsKey(phone string) string {
	return fmt.Sprintf("sms:%s", phone)
}
