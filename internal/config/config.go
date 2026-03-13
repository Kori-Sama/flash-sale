package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	ServiceName string
	HTTPAddr    string

	PostgresDSN   string
	RedisAddr     string
	RedisPassword string
	RedisDB       int
	KafkaBrokers  []string
	JWTSecret     string

	AuthServiceURL    string
	CatalogServiceURL string
	SeckillServiceURL string
	OrderServiceURL   string
	PaymentServiceURL string

	OTLPEndpoint string
	TraceSample  float64

	SMSCodeTTL       time.Duration
	PaymentTTL       time.Duration
	ConsumerDisabled bool
	MockSMSCode      string
	RateLimitRPS     int
	AttemptTTL       time.Duration
	ScanInterval     time.Duration
}

func Load(serviceName string) Config {
	return Config{
		ServiceName:       serviceName,
		HTTPAddr:          getEnv("HTTP_ADDR", defaultHTTPAddr(serviceName)),
		PostgresDSN:       getEnv("POSTGRES_DSN", "postgres://flash:flash@localhost:5432/flashsale?sslmode=disable"),
		RedisAddr:         getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword:     getEnv("REDIS_PASSWORD", ""),
		RedisDB:           getEnvInt("REDIS_DB", 0),
		KafkaBrokers:      splitCSV(getEnv("KAFKA_BROKERS", "localhost:9092")),
		JWTSecret:         getEnv("JWT_SECRET", "flash-sale-secret"),
		AuthServiceURL:    getEnv("AUTH_SERVICE_URL", "http://localhost:8081"),
		CatalogServiceURL: getEnv("CATALOG_SERVICE_URL", "http://localhost:8082"),
		SeckillServiceURL: getEnv("SECKILL_SERVICE_URL", "http://localhost:8083"),
		OrderServiceURL:   getEnv("ORDER_SERVICE_URL", "http://localhost:8084"),
		PaymentServiceURL: getEnv("PAYMENT_SERVICE_URL", "http://localhost:8085"),
		OTLPEndpoint:      getEnv("OTEL_EXPORTER_OTLP_ENDPOINT", ""),
		TraceSample:       getEnvFloat("TRACE_SAMPLE_RATIO", 1),
		SMSCodeTTL:        getEnvDuration("SMS_CODE_TTL", 5*time.Minute),
		PaymentTTL:        getEnvDuration("PAYMENT_TTL", 15*time.Minute),
		ConsumerDisabled:  getEnvBool("CONSUMER_DISABLED", false),
		MockSMSCode:       getEnv("MOCK_SMS_CODE", "123456"),
		RateLimitRPS:      getEnvInt("RATE_LIMIT_RPS", 500),
		AttemptTTL:        getEnvDuration("ATTEMPT_TTL", 30*time.Minute),
		ScanInterval:      getEnvDuration("SCAN_INTERVAL", 10*time.Second),
	}
}

func defaultHTTPAddr(serviceName string) string {
	switch serviceName {
	case "gateway":
		return ":8080"
	case "auth-service":
		return ":8081"
	case "catalog-service":
		return ":8082"
	case "seckill-service":
		return ":8083"
	case "order-service":
		return ":8084"
	case "payment-service":
		return ":8085"
	default:
		return ":8080"
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	value := getEnv(key, "")
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func getEnvBool(key string, fallback bool) bool {
	value := strings.ToLower(getEnv(key, ""))
	if value == "" {
		return fallback
	}
	return value == "1" || value == "true" || value == "yes"
}

func getEnvFloat(key string, fallback float64) float64 {
	value := getEnv(key, "")
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return fallback
	}
	return parsed
}

func getEnvDuration(key string, fallback time.Duration) time.Duration {
	value := getEnv(key, "")
	if value == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func splitCSV(value string) []string {
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
