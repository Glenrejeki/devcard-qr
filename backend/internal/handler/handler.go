package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/Glenrejeki/devcard-qr/backend/internal/model"
	"github.com/Glenrejeki/devcard-qr/backend/internal/qr"
	"github.com/Glenrejeki/devcard-qr/backend/internal/realtime"
	"github.com/Glenrejeki/devcard-qr/backend/internal/store"
)

// Server wires HTTP routes to SQLite storage, SSE real-time hub, QR engine, and SPA files.
type Server struct {
	store     *store.CardStore
	hub       *realtime.Hub
	staticDir string
	version   string
	startedAt time.Time
}

// New creates a configured HTTP handler.
func New(cardStore *store.CardStore, hub *realtime.Hub, staticDir, version string) http.Handler {
	if version == "" {
		version = "1.0.0"
	}
	if hub == nil {
		hub = realtime.NewHub()
	}
	s := &Server{
		store:     cardStore,
		hub:       hub,
		staticDir: staticDir,
		version:   version,
		startedAt: time.Now(),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("GET /api/events", s.handleEvents)
	mux.HandleFunc("GET /api/cards", s.handleListCards)
	mux.HandleFunc("POST /api/cards", s.handleCreateCard)
	mux.HandleFunc("GET /api/cards/{id}", s.handleGetCard)
	mux.HandleFunc("PUT /api/cards/{id}", s.handleUpdateCard)
	mux.HandleFunc("POST /api/cards/{id}/view", s.handleViewCard)
	mux.HandleFunc("DELETE /api/cards/{id}", s.handleDeleteCard)
	mux.HandleFunc("GET /api/qr", s.handleGetQR)
	mux.HandleFunc("POST /api/qr", s.handlePostQR)
	mux.HandleFunc("POST /api/vcard", s.handleVCard)
	mux.HandleFunc("/", s.handleSPA)

	return withCORS(withLogging(mux))
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	resp := model.HealthResponse{
		Status:          "ok",
		Service:         "devcard-qr",
		Version:         s.version,
		GoVersion:       runtime.Version(),
		Database:        "sqlite",
		RealtimeClients: s.hub.ClientCount(),
		UptimeSec:       int64(time.Since(s.startedAt).Seconds()),
		Cards:           s.store.Count(),
		Timestamp:       time.Now().UTC().Format(time.RFC3339),
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "streaming unsupported")
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	events, unsubscribe := s.hub.Subscribe()
	defer unsubscribe()

	// Immediately notify client that real-time stream is ready
	_, _ = fmt.Fprintf(w, "event: connected\ndata: {\"status\":\"connected\",\"cards\":%d}\n\n", s.store.Count())
	flusher.Flush()

	heartbeat := time.NewTicker(25 * time.Second)
	defer heartbeat.Stop()

	ctx := r.Context()
	for {
		select {
		case <-ctx.Done():
			return
		case <-heartbeat.C:
			_, _ = fmt.Fprint(w, ": heartbeat\n\n")
			flusher.Flush()
		case evt, open := <-events:
			if !open {
				return
			}
			payload, err := json.Marshal(evt)
			if err != nil {
				continue
			}
			_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", evt.Type, payload)
			flusher.Flush()
		}
	}
}

func (s *Server) handleListCards(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	theme := r.URL.Query().Get("theme")
	cards, err := s.store.List(q, theme)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to query cards")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"cards": cards,
		"total": len(cards),
	})
}

func (s *Server) handleCreateCard(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var card model.DevCard
	if err := json.NewDecoder(r.Body).Decode(&card); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	card.Sanitize()
	if err := card.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	saved, err := s.store.Create(card)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save card")
		return
	}
	s.hub.Publish("card.created", &saved, saved.ID)
	writeJSON(w, http.StatusCreated, saved)
}

func (s *Server) handleGetCard(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	card, err := s.store.Get(id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "card not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to load card")
		return
	}
	writeJSON(w, http.StatusOK, card)
}

func (s *Server) handleUpdateCard(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var card model.DevCard
	if err := json.NewDecoder(r.Body).Decode(&card); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	card.Sanitize()
	if err := card.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	updated, err := s.store.Update(id, card)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "card not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to update card")
		return
	}
	s.hub.Publish("card.updated", &updated, updated.ID)
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) handleViewCard(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	updated, err := s.store.IncrementViews(id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "card not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to update view count")
		return
	}
	s.hub.Publish("card.viewed", &updated, updated.ID)
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) handleDeleteCard(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.store.Delete(id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "card not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to delete card")
		return
	}
	s.hub.Publish("card.deleted", nil, id)
	writeJSON(w, http.StatusOK, map[string]string{"deleted": id})
}

func (s *Server) handleGetQR(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	data := q.Get("data")
	size, _ := strconv.Atoi(q.Get("size"))
	fg := q.Get("fg")
	bg := q.Get("bg")
	format := strings.ToLower(q.Get("format"))
	if format == "" {
		format = "png"
	}

	s.respondQR(w, data, qr.Options{Size: size, FG: fg, BG: bg}, format, q.Get("download") == "1")
}

func (s *Server) handlePostQR(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var req model.QRRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	format := strings.ToLower(req.Format)
	if format == "" {
		format = "base64"
	}
	s.respondQR(w, req.Data, qr.Options{Size: req.Size, FG: req.FG, BG: req.BG}, format, false)
}

func (s *Server) respondQR(w http.ResponseWriter, data string, opts qr.Options, format string, download bool) {
	pngBytes, size, err := qr.GeneratePNG(data, opts)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if format == "base64" {
		writeJSON(w, http.StatusOK, model.QRResponse{
			DataURL: qr.EncodeDataURL(pngBytes),
			Size:    size,
			Bytes:   len(pngBytes),
		})
		return
	}

	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "public, max-age=300")
	if download {
		w.Header().Set("Content-Disposition", `attachment; filename="devcard-qr.png"`)
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(pngBytes)
}

func (s *Server) handleVCard(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var card model.DevCard
	if err := json.NewDecoder(r.Body).Decode(&card); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	card.Sanitize()
	if err := card.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	filename := strings.ToLower(strings.ReplaceAll(card.Name, " ", "-"))
	if filename == "" {
		filename = "devcard"
	}
	w.Header().Set("Content-Type", "text/vcard; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.vcf"`, filename))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(card.BuildVCard()))
}

func (s *Server) handleSPA(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		writeError(w, http.StatusNotFound, "API endpoint not found")
		return
	}

	if s.staticDir == "" {
		writeJSON(w, http.StatusOK, map[string]string{
			"service": "devcard-qr backend",
			"hint":    "Frontend is served separately in dev mode (http://localhost:5173) or bundled into STATIC_DIR in Docker.",
		})
		return
	}

	cleanPath := filepath.Clean(strings.TrimPrefix(r.URL.Path, "/"))
	target := filepath.Join(s.staticDir, cleanPath)
	if info, err := os.Stat(target); err == nil && !info.IsDir() {
		http.ServeFile(w, r, target)
		return
	}

	indexPath := filepath.Join(s.staticDir, "index.html")
	if _, err := os.Stat(indexPath); err != nil {
		writeError(w, http.StatusNotFound, "frontend bundle not found")
		return
	}
	http.ServeFile(w, r, indexPath)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/events" {
			next.ServeHTTP(w, r)
			return
		}
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s (%s)", r.Method, r.URL.Path, time.Since(start).Round(time.Microsecond))
	})
}
