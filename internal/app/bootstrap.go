package app

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/kori/flash-sale/internal/config"
	"github.com/kori/flash-sale/internal/logx"
	"github.com/kori/flash-sale/internal/tracex"
)

type Runtime struct {
	Config   config.Config
	Logger   *slog.Logger
	DB       *pgxpool.Pool
	Redis    *redis.Client
	Shutdown func(context.Context) error
}

func NewRuntime(ctx context.Context, serviceName string, withDB, withRedis bool) (*Runtime, error) {
	cfg := config.Load(serviceName)
	logger := logx.New(serviceName)
	shutdownTracing, err := tracex.Setup(ctx, serviceName, cfg.OTLPEndpoint, cfg.TraceSample)
	if err != nil {
		return nil, err
	}
	runtime := &Runtime{Config: cfg, Logger: logger, Shutdown: shutdownTracing}
	if withDB {
		db, err := pgxpool.New(ctx, cfg.PostgresDSN)
		if err != nil {
			return nil, err
		}
		ctxPing, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		if err := db.Ping(ctxPing); err != nil {
			return nil, err
		}
		runtime.DB = db
	}
	if withRedis {
		client := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr, Password: cfg.RedisPassword, DB: cfg.RedisDB})
		ctxPing, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		if err := client.Ping(ctxPing).Err(); err != nil {
			return nil, err
		}
		runtime.Redis = client
	}
	return runtime, nil
}

func (r *Runtime) Close(ctx context.Context) {
	if r.DB != nil {
		r.DB.Close()
	}
	if r.Redis != nil {
		_ = r.Redis.Close()
	}
	if r.Shutdown != nil {
		_ = r.Shutdown(ctx)
	}
}
