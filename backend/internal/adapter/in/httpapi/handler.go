// Package httpapi is the inbound HTTP adapter. It translates HTTP requests
// into calls on in.NotificationUseCase and maps results back to JSON.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"notification-service/internal/core/domain"
	"notification-service/internal/core/port/in"
)

// HealthCheck reports whether a dependency is reachable.
type HealthCheck struct {
	Name  string
	Check func(ctx context.Context) error
}

type Handler struct {
	uc     in.NotificationUseCase
	log    *slog.Logger
	health []HealthCheck
}

func NewHandler(uc in.NotificationUseCase, log *slog.Logger, health ...HealthCheck) *Handler {
	return &Handler{uc: uc, log: log, health: health}
}

// Routes returns the HTTP handler with middleware. corsOrigin may be empty.
func (h *Handler) Routes(corsOrigin string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /notifications", h.create)
	mux.HandleFunc("GET /notifications", h.list)
	mux.HandleFunc("GET /notifications/{id}", h.get)
	mux.HandleFunc("GET /healthz", h.healthz)
	return h.logRequests(cors(corsOrigin, mux))
}

// ---- DTOs ----

type createRequest struct {
	Channel   string `json:"channel"`
	Recipient string `json:"recipient"`
	Subject   string `json:"subject"`
	Body      string `json:"body"`
}

type notificationResponse struct {
	ID        string     `json:"id"`
	Channel   string     `json:"channel"`
	Recipient string     `json:"recipient"`
	Subject   string     `json:"subject,omitempty"`
	Body      string     `json:"body"`
	Status    string     `json:"status"`
	Attempts  int        `json:"attempts"`
	LastError string     `json:"last_error,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	SentAt    *time.Time `json:"sent_at,omitempty"`
}

func toResponse(n *domain.Notification) notificationResponse {
	return notificationResponse{
		ID: n.ID, Channel: string(n.Channel), Recipient: n.Recipient, Subject: n.Subject,
		Body: n.Body, Status: string(n.Status), Attempts: n.Attempts, LastError: n.LastError,
		CreatedAt: n.CreatedAt, UpdatedAt: n.UpdatedAt, SentAt: n.SentAt,
	}
}

type errorResponse struct {
	Error string `json:"error"`
	Field string `json:"field,omitempty"`
	ID    string `json:"id,omitempty"`
}

// ---- handlers ----

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var req createRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid JSON: " + err.Error()})
		return
	}

	n, err := h.uc.Create(r.Context(), in.CreateNotificationCommand{
		Channel:   domain.Channel(req.Channel),
		Recipient: req.Recipient,
		Subject:   req.Subject,
		Body:      req.Body,
	})
	if errors.Is(err, domain.ErrQueueUnavailable) && n != nil {
		h.log.Error("notification stored but not queued", "id", n.ID, "error", err)
		writeJSON(w, http.StatusServiceUnavailable, errorResponse{
			Error: "notification saved but the queue is unavailable", ID: n.ID,
		})
		return
	}
	if err != nil {
		h.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, toResponse(n))
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	n, err := h.uc.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		h.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toResponse(n))
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))

	items, err := h.uc.List(r.Context(), domain.ListFilter{
		Status:  domain.Status(q.Get("status")),
		Channel: domain.Channel(q.Get("channel")),
		Limit:   limit,
		Offset:  offset,
	})
	if err != nil {
		h.writeError(w, err)
		return
	}

	resp := make([]notificationResponse, 0, len(items))
	for i := range items {
		resp = append(resp, toResponse(&items[i]))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": resp})
}

func (h *Handler) healthz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	status, code := map[string]string{}, http.StatusOK
	for _, hc := range h.health {
		if err := hc.Check(ctx); err != nil {
			status[hc.Name] = err.Error()
			code = http.StatusServiceUnavailable
		} else {
			status[hc.Name] = "ok"
		}
	}
	writeJSON(w, code, status)
}

// ---- helpers ----

func (h *Handler) writeError(w http.ResponseWriter, err error) {
	var ve *domain.ValidationError
	switch {
	case errors.As(err, &ve):
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: ve.Message, Field: ve.Field})
	case errors.Is(err, domain.ErrNotFound):
		writeJSON(w, http.StatusNotFound, errorResponse{Error: err.Error()})
	default:
		h.log.Error("request failed", "error", err)
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal error"})
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (h *Handler) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		h.log.Info("http", "method", r.Method, "path", r.URL.Path, "status", rec.status, "duration", time.Since(start))
	})
}

func cors(origin string, next http.Handler) http.Handler {
	if origin == "" {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
