package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"
)

const defaultListenAddr = "127.0.0.1:18080"

func main() {
	logger := log.New(os.Stderr, "mock-notes-service ", log.LstdFlags)
	addr := os.Getenv("MOCK_NOTES_LISTEN_ADDR")
	if strings.TrimSpace(addr) == "" {
		addr = defaultListenAddr
	}

	service := newNoteService()
	server := &http.Server{
		Addr:              addr,
		Handler:           service.routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		logger.Printf("listening on %s", addr)
		errCh <- server.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			logger.Printf("shutdown error: %v", err)
		}
		if err := <-errCh; err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Fatal(err)
		}
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Fatal(err)
		}
	}
}

type noteService struct {
	mu      sync.Mutex
	nextID  int
	nextGID int
	notes   map[string]noteResponse
}

func newNoteService() *noteService {
	return &noteService{
		nextID:  1,
		nextGID: 1,
		notes:   make(map[string]noteResponse),
	}
}

func (s *noteService) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.handleHealth)
	mux.HandleFunc("POST /notes", s.handleCreateNote)
	mux.HandleFunc("GET /notes/{noteID}", s.handleGetNote)
	return mux
}

func (s *noteService) handleHealth(w http.ResponseWriter, r *http.Request) {
	setTrackingID(w, r)
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *noteService) handleCreateNote(w http.ResponseWriter, r *http.Request) {
	setTrackingID(w, r)
	if !hasAuth(r) {
		writeError(w, http.StatusUnauthorized)
		return
	}
	if !hasEntitlement(r, "notes:write") {
		writeError(w, http.StatusForbidden)
		return
	}

	var payload struct {
		Content string `json:"content"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil || strings.TrimSpace(payload.Content) == "" {
		writeError(w, http.StatusBadRequest)
		return
	}

	note := s.createNote(payload.Content)
	w.Header().Set("Location", "/notes/"+note.NoteID)
	writeJSON(w, http.StatusCreated, note.body())
}

func (s *noteService) handleGetNote(w http.ResponseWriter, r *http.Request) {
	setTrackingID(w, r)
	if !hasAuth(r) {
		writeError(w, http.StatusUnauthorized)
		return
	}
	if !hasEntitlement(r, "notes:read") {
		writeError(w, http.StatusForbidden)
		return
	}

	noteID := r.PathValue("noteID")
	s.mu.Lock()
	note, ok := s.notes[noteID]
	s.mu.Unlock()
	if !ok {
		writeError(w, http.StatusNotFound)
		return
	}

	writeJSON(w, http.StatusOK, note.body())
}

func (s *noteService) createNote(content string) noteResponse {
	s.mu.Lock()
	defer s.mu.Unlock()

	noteID := makeUUID(0x11111111, s.nextID)
	groupID := makeUUID(0x22222222, s.nextGID)
	s.nextID++
	s.nextGID++

	now := time.Now().UTC()
	note := noteResponse{
		NoteID:      noteID,
		NoteGroupID: groupID,
		Content:     content,
		CreatedBy:   "test-standard-user-1",
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	s.notes[noteID] = note
	return note
}

type noteResponse struct {
	NoteID      string
	NoteGroupID string
	Content     string
	CreatedBy   string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (n noteResponse) body() map[string]any {
	return map[string]any{
		"noteId":       n.NoteID,
		"noteGroupId":  n.NoteGroupID,
		"parentNoteId": nil,
		"depth":        0,
		"content":      n.Content,
		"status":       "ACTIVE",
		"tags": []map[string]string{{
			"tagKey":   "category",
			"tagValue": "qa-test",
		}},
		"createdBy":  n.CreatedBy,
		"createdAt":  n.CreatedAt.Format(time.RFC3339),
		"updatedAt":  n.UpdatedAt.Format(time.RFC3339),
		"replyCount": 0,
	}
}

func hasAuth(r *http.Request) bool {
	return strings.TrimSpace(r.Header.Get("Authorization")) != ""
}

func hasEntitlement(r *http.Request, entitlement string) bool {
	for _, value := range strings.Fields(r.Header.Get("x-cat-entitlements")) {
		if value == entitlement {
			return true
		}
	}
	return false
}

func writeError(w http.ResponseWriter, status int) {
	writeJSON(w, status, map[string]string{
		"errorCode":   strings.ToUpper(strings.ReplaceAll(http.StatusText(status), " ", "_")),
		"description": http.StatusText(status),
	})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func setTrackingID(w http.ResponseWriter, r *http.Request) {
	if trackingID := strings.TrimSpace(r.Header.Get("X-Cat-API-Tracking-Id")); trackingID != "" {
		w.Header().Set("X-Cat-API-Tracking-Id", trackingID)
	}
}

func makeUUID(prefix uint32, counter int) string {
	return fmt.Sprintf("%08x-0000-0000-0000-%012d", prefix, counter)
}
