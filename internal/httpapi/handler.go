package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"log"
	"math/big"
	"net"
	"net/http"
	"net/url"
	"strings"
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

	mux.HandleFunc("POST /links", h.createLinkHandler)
	mux.HandleFunc("GET /links/{code}", h.getLinkHandler)
	mux.HandleFunc("GET /links/{code}/stats", h.getLinkStatsHandler)
	mux.HandleFunc("DELETE /links/{code}", h.deactivateLinkHandler)

	mux.HandleFunc("GET /{code}", h.redirectHandler)

	return mux
}

type HealthResponse struct {
	Status   string `json:"status"`
	App      string `json:"app"`
	Database string `json:"database"`
	Redis    string `json:"redis"`
}

type CreateLinkRequest struct {
	URL string `json:"url"`
}

type LinkResponse struct {
	ID          string    `json:"id"`
	Code        string    `json:"code"`
	OriginalURL string    `json:"original_url"`
	ShortURL    string    `json:"short_url"`
	IsActive    bool      `json:"is_active"`
	ClickCount  int64     `json:"click_count"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type LinkStatsResponse struct {
	Code       string    `json:"code"`
	IsActive   bool      `json:"is_active"`
	ClickCount int64     `json:"click_count"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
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

func (h *Handler) createLinkHandler(w http.ResponseWriter, r *http.Request) {
	if !h.allowCreateLinkRequest(w, r) {
		return
	}

	var request CreateLinkRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return
	}

	request.URL = strings.TrimSpace(request.URL)

	if request.URL == "" {
		writeError(w, http.StatusBadRequest, "url is required")
		return
	}

	if !isValidHTTPURL(request.URL) {
		writeError(w, http.StatusBadRequest, "url must be a valid http or https URL")
		return
	}

	var link storage.Link
	var err error

	for attempt := 0; attempt < 5; attempt++ {
		code, genErr := generateCode(6)
		if genErr != nil {
			log.Printf("failed to generate code: %v", genErr)
			writeError(w, http.StatusInternalServerError, "failed to generate short code")
			return
		}

		link, err = h.db.CreateLink(r.Context(), storage.CreateLinkParams{
			Code:        code,
			OriginalURL: request.URL,
		})

		if err == nil {
			response := linkToResponse(r, link)
			writeJSON(w, http.StatusCreated, response)
			return
		}

		if errors.Is(err, storage.ErrCodeAlreadyExists) {
			continue
		}

		log.Printf("failed to create link: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to create link")
		return
	}

	writeError(w, http.StatusInternalServerError, "failed to generate unique short code")
}

func (h *Handler) redirectHandler(w http.ResponseWriter, r *http.Request) {
	code := strings.TrimSpace(r.PathValue("code"))
	if code == "" {
		writeError(w, http.StatusBadRequest, "code is required")
		return
	}

	originalURL, err := h.redis.GetOriginalURL(r.Context(), code)
	if err == nil {
		if err := h.db.IncrementClickCount(r.Context(), code); err != nil {
			log.Printf("failed to increment click count from cache hit: %v", err)
		}

		http.Redirect(w, r, originalURL, http.StatusFound)
		return
	}

	if !errors.Is(err, cache.ErrCacheMiss) {
		log.Printf("failed to get link from redis: %v", err)
	}

	link, err := h.db.GetActiveLinkByCode(r.Context(), code)
	if err != nil {
		if errors.Is(err, storage.ErrLinkNotFound) {
			writeError(w, http.StatusNotFound, "link not found")
			return
		}

		log.Printf("failed to get link by code: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to get link")
		return
	}

	if err := h.redis.SetOriginalURL(r.Context(), code, link.OriginalURL, 24*time.Hour); err != nil {
		log.Printf("failed to cache original url: %v", err)
	}

	if err := h.db.IncrementClickCount(r.Context(), code); err != nil {
		log.Printf("failed to increment click count: %v", err)
	}

	http.Redirect(w, r, link.OriginalURL, http.StatusFound)
}

func (h *Handler) getLinkHandler(w http.ResponseWriter, r *http.Request) {
	code := strings.TrimSpace(r.PathValue("code"))
	if code == "" {
		writeError(w, http.StatusBadRequest, "code is required")
		return
	}

	link, err := h.db.GetLinkByCode(r.Context(), code)
	if err != nil {
		if errors.Is(err, storage.ErrLinkNotFound) {
			writeError(w, http.StatusNotFound, "link not found")
			return
		}

		log.Printf("failed to get link: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to get link")
		return
	}

	writeJSON(w, http.StatusOK, linkToResponse(r, link))
}

func (h *Handler) getLinkStatsHandler(w http.ResponseWriter, r *http.Request) {
	code := strings.TrimSpace(r.PathValue("code"))
	if code == "" {
		writeError(w, http.StatusBadRequest, "code is required")
		return
	}

	link, err := h.db.GetLinkByCode(r.Context(), code)
	if err != nil {
		if errors.Is(err, storage.ErrLinkNotFound) {
			writeError(w, http.StatusNotFound, "link not found")
			return
		}

		log.Printf("failed to get link stats: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to get link stats")
		return
	}

	response := LinkStatsResponse{
		Code:       link.Code,
		IsActive:   link.IsActive,
		ClickCount: link.ClickCount,
		CreatedAt:  link.CreatedAt,
		UpdatedAt:  link.UpdatedAt,
	}

	writeJSON(w, http.StatusOK, response)
}

func (h *Handler) deactivateLinkHandler(w http.ResponseWriter, r *http.Request) {
	code := strings.TrimSpace(r.PathValue("code"))
	if code == "" {
		writeError(w, http.StatusBadRequest, "code is required")
		return
	}

	link, err := h.db.DeactivateLink(r.Context(), code)
	if err != nil {
		if errors.Is(err, storage.ErrLinkNotFound) {
			writeError(w, http.StatusNotFound, "link not found")
			return
		}

		log.Printf("failed to deactivate link: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to deactivate link")
		return
	}

	if err := h.redis.DeleteOriginalURL(r.Context(), code); err != nil {
		log.Printf("failed to delete link from redis cache: %v", err)
	}

	writeJSON(w, http.StatusOK, linkToResponse(r, link))
}

func isValidHTTPURL(rawURL string) bool {
	parsedURL, err := url.ParseRequestURI(rawURL)
	if err != nil {
		return false
	}

	return parsedURL.Scheme == "http" || parsedURL.Scheme == "https"
}

func generateCode(length int) (string, error) {
	const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

	result := make([]byte, length)

	for i := 0; i < length; i++ {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
		if err != nil {
			return "", err
		}

		result[i] = alphabet[n.Int64()]
	}

	return string(result), nil
}

func linkToResponse(r *http.Request, link storage.Link) LinkResponse {
	return LinkResponse{
		ID:          link.ID,
		Code:        link.Code,
		OriginalURL: link.OriginalURL,
		ShortURL:    buildShortURL(r, link.Code),
		IsActive:    link.IsActive,
		ClickCount:  link.ClickCount,
		CreatedAt:   link.CreatedAt,
		UpdatedAt:   link.UpdatedAt,
	}
}

func buildShortURL(r *http.Request, code string) string {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}

	return scheme + "://" + r.Host + "/" + code
}

func (h *Handler) allowCreateLinkRequest(w http.ResponseWriter, r *http.Request) bool {
	const limit int64 = 10
	const window = time.Minute

	ip := clientIP(r)
	key := "create_link:" + ip

	allowed, _, err := h.redis.Allow(r.Context(), key, limit, window)
	if err != nil {
		log.Printf("failed to check rate limit: %v", err)
		return true
	}

	if !allowed {
		w.Header().Set("Retry-After", "60")
		writeError(w, http.StatusTooManyRequests, "rate limit exceeded")
		return false
	}

	return true
}

func clientIP(r *http.Request) string {
	if value := strings.TrimSpace(r.Header.Get("X-Real-IP")); value != "" {
		return value
	}

	if value := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); value != "" {
		parts := strings.Split(value, ",")
		return strings.TrimSpace(parts[0])
	}

	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}

	return host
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
