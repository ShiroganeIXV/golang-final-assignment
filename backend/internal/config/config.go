package config

import (
	"errors"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL string
	JWTSecret   string
	JWTTTL      time.Duration
	HTTPAddr    string
	GRPCAddr    string
	CORSOrigins []string
}

func Load() (Config, error) {
	_ = godotenv.Load()
	cfg := Config{
		DatabaseURL: os.Getenv("DATABASE_URL"),
		JWTSecret:   os.Getenv("JWT_SECRET"),
		JWTTTL:      72 * time.Hour,
		HTTPAddr:    valueOr("HTTP_ADDR", ":"+valueOr("PORT", "8080")),
		GRPCAddr:    valueOr("GRPC_ADDR", ":9090"),
		CORSOrigins: splitList(valueOr("CORS_ORIGINS", "http://localhost:5173,http://127.0.0.1:5173")),
	}
	if cfg.DatabaseURL == "" {
		return cfg, errors.New("thiếu biến môi trường DATABASE_URL")
	}
	if len(cfg.JWTSecret) < 16 {
		return cfg, errors.New("JWT_SECRET phải dài ít nhất 16 ký tự")
	}
	return cfg, nil
}

func valueOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func splitList(raw string) []string {
	var out []string
	for _, part := range strings.Split(raw, ",") {
		if p := strings.TrimSpace(part); p != "" {
			out = append(out, p)
		}
	}
	return out
}
