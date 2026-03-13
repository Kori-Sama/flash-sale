package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	"github.com/kori/flash-sale/internal/app"
	"github.com/kori/flash-sale/internal/httpx"
	"github.com/kori/flash-sale/internal/metrics"
	"github.com/kori/flash-sale/internal/store"
)

func main() {
	ctx := context.Background()
	runtime, err := app.NewRuntime(ctx, "catalog-service", true, false)
	if err != nil {
		log.Fatal(err)
	}
	defer runtime.Close(context.Background())
	repo := store.New(runtime.DB)

	router := chi.NewRouter()
	router.Use(metrics.Middleware("catalog-service"))
	router.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		httpx.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	router.Handle("/metrics", metrics.Handler())
	router.Get("/products", func(w http.ResponseWriter, r *http.Request) {
		products, err := repo.GetProducts(r.Context())
		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, "failed to load products")
			return
		}
		httpx.JSON(w, http.StatusOK, products)
	})
	router.Get("/products/{productID}", func(w http.ResponseWriter, r *http.Request) {
		product, err := repo.GetProduct(r.Context(), chi.URLParam(r, "productID"))
		if err == store.ErrNotFound {
			httpx.Error(w, http.StatusNotFound, "product not found")
			return
		}
		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, "failed to load product")
			return
		}
		httpx.JSON(w, http.StatusOK, product)
	})

	server := &http.Server{Addr: runtime.Config.HTTPAddr, Handler: otelhttp.NewHandler(router, "catalog-service"), ReadHeaderTimeout: 5 * time.Second}
	runtime.Logger.Info("catalog-service listening", "addr", runtime.Config.HTTPAddr)
	log.Fatal(server.ListenAndServe())
}
