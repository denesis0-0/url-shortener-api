package httpapi

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/denesis0-0/url-shortener-api/internal/cache"
	"github.com/denesis0-0/url-shortener-api/internal/storage"
)

type Handler struct {
	db    *storage.Postgres
	redis *cache.Redis
}

func NewHandler(db *storage.Postgres, redis *cache.Redis) *Handler {
	return &Handler{
		db:    db,
		redis: redis,
	}
}

func (h *Handler) Routes() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", h.healthHandler)

	return mux
}

type HealthResponse struct {
	Status   string `json:"status"`
	App      string `json:"app"`
	Database string `json:"database"`
	Redis    string `json:"redis"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func (h *Handler) healthHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	databaseStatus := "ok"
	redisStatus := "ok"
	statusCode := http.StatusOK

	dbCtx, dbCancel := contextWithTimeout(ctx, 2*time.Second)
	defer dbCancel()

	if err := h.db.Ping(dbCtx); err != nil {
		databaseStatus = "error"
		statusCode = http.StatusServiceUnavailable
	}

	redisCtx, redisCancel := contextWithTimeout(ctx, 2*time.Second)
	defer redisCancel()

	if err := h.redis.Ping(redisCtx); err != nil {
		redisStatus = "error"
		statusCode = http.StatusServiceUnavailable
	}

	response := HealthResponse{
		Status:   "ok",
		App:      "url-shortener-api",
		Database: databaseStatus,
		Redis:    redisStatus,
	}

	writeJSON(w, statusCode, response)
}

func writeJSON(w http.ResponseWriter, statusCode int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("failed to encode json response: %v", err)
	}
}

func writeError(w http.ResponseWriter, statusCode int, message string) {
	writeJSON(w, statusCode, ErrorResponse{
		Error: message,
	})
}

func contextWithTimeout(ctx context.Context, timeout time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, timeout)
}
