package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/httprate"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	"github.com/kori/flash-sale/internal/app"
	"github.com/kori/flash-sale/internal/httpx"
	"github.com/kori/flash-sale/internal/jwtx"
	"github.com/kori/flash-sale/internal/metrics"
)

func main() {
	ctx := context.Background()
	runtime, err := app.NewRuntime(ctx, "gateway", false, false)
	if err != nil {
		log.Fatal(err)
	}
	defer runtime.Close(context.Background())

	router := chi.NewRouter()
	router.Use(metrics.Middleware("gateway"))
	router.Use(corsMiddleware)
	router.Use(httprate.LimitByRealIP(runtime.Config.RateLimitRPS, time.Second))

	router.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		httpx.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	router.Handle("/metrics", metrics.Handler())

	router.Post("/api/v1/auth/sms/send", func(w http.ResponseWriter, r *http.Request) {
		httpx.Forward(w, r, runtime.Config.AuthServiceURL+"/sms/send", nil)
	})
	router.Post("/api/v1/auth/login", func(w http.ResponseWriter, r *http.Request) {
		httpx.Forward(w, r, runtime.Config.AuthServiceURL+"/login", nil)
	})
	router.Get("/api/v1/products", func(w http.ResponseWriter, r *http.Request) {
		httpx.Forward(w, r, runtime.Config.CatalogServiceURL+"/products", nil)
	})
	router.Get("/api/v1/products/{productID}", func(w http.ResponseWriter, r *http.Request) {
		httpx.Forward(w, r, runtime.Config.CatalogServiceURL+"/products/"+chi.URLParam(r, "productID"), nil)
	})

	router.Group(func(protected chi.Router) {
		protected.Use(authMiddleware(runtime.Config.JWTSecret))
		protected.Post("/api/v1/seckill/attempts", func(w http.ResponseWriter, r *http.Request) {
			claims := r.Context().Value(claimsKey{}).(*jwtx.Claims)
			httpx.Forward(w, r, runtime.Config.SeckillServiceURL+"/attempts", internalHeaders(claims))
		})
		protected.Get("/api/v1/seckill/attempts/{attemptID}", func(w http.ResponseWriter, r *http.Request) {
			claims := r.Context().Value(claimsKey{}).(*jwtx.Claims)
			httpx.Forward(w, r, runtime.Config.SeckillServiceURL+"/attempts/"+chi.URLParam(r, "attemptID"), internalHeaders(claims))
		})
		protected.Get("/api/v1/orders", func(w http.ResponseWriter, r *http.Request) {
			claims := r.Context().Value(claimsKey{}).(*jwtx.Claims)
			httpx.Forward(w, r, runtime.Config.OrderServiceURL+"/orders", internalHeaders(claims))
		})
		protected.Get("/api/v1/orders/{orderID}", func(w http.ResponseWriter, r *http.Request) {
			claims := r.Context().Value(claimsKey{}).(*jwtx.Claims)
			httpx.Forward(w, r, runtime.Config.OrderServiceURL+"/orders/"+chi.URLParam(r, "orderID"), internalHeaders(claims))
		})
		protected.Post("/api/v1/payments", func(w http.ResponseWriter, r *http.Request) {
			claims := r.Context().Value(claimsKey{}).(*jwtx.Claims)
			httpx.Forward(w, r, runtime.Config.PaymentServiceURL+"/payments", internalHeaders(claims))
		})
		protected.Post("/api/v1/payments/{paymentID}/mock-success", func(w http.ResponseWriter, r *http.Request) {
			claims := r.Context().Value(claimsKey{}).(*jwtx.Claims)
			httpx.Forward(w, r, runtime.Config.PaymentServiceURL+"/payments/"+chi.URLParam(r, "paymentID")+"/mock-success", internalHeaders(claims))
		})
		protected.Post("/api/v1/payments/{paymentID}/mock-fail", func(w http.ResponseWriter, r *http.Request) {
			claims := r.Context().Value(claimsKey{}).(*jwtx.Claims)
			httpx.Forward(w, r, runtime.Config.PaymentServiceURL+"/payments/"+chi.URLParam(r, "paymentID")+"/mock-fail", internalHeaders(claims))
		})
	})

	server := &http.Server{
		Addr:              runtime.Config.HTTPAddr,
		Handler:           otelhttp.NewHandler(router, "gateway"),
		ReadHeaderTimeout: 5 * time.Second,
	}
	runtime.Logger.Info("gateway listening", "addr", runtime.Config.HTTPAddr)
	log.Fatal(server.ListenAndServe())
}

type claimsKey struct{}

func authMiddleware(secret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := httpx.BearerToken(r)
			if token == "" {
				httpx.Error(w, http.StatusUnauthorized, "missing bearer token")
				return
			}
			claims, err := jwtx.Parse(secret, token)
			if err != nil {
				httpx.Error(w, http.StatusUnauthorized, "invalid bearer token")
				return
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), claimsKey{}, claims)))
		})
	}
}

func internalHeaders(claims *jwtx.Claims) map[string]string {
	return map[string]string{
		"X-User-ID":    claims.UserID,
		"X-User-Phone": claims.Phone,
	}
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
