package web

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/diamondBelema/lyap/internal/index"
)

// Server is the web UI server.
type Server struct {
	cfg     index.Config
	idx     *index.Index
	watcher *index.Watcher
	mux     *http.ServeMux
}

// NewServer creates a new web server.
func NewServer(cfg index.Config, idx *index.Index, watcher *index.Watcher) *Server {
	s := &Server{
		cfg:     cfg,
		idx:     idx,
		watcher: watcher,
		mux:     http.NewServeMux(),
	}
	s.routes()
	return s
}

func (s *Server) routes() {
	s.mux.HandleFunc("/", s.handleIndex)
	s.mux.HandleFunc("/recall", s.handleRecall)
	s.mux.HandleFunc("/new", s.handleEditor)
	s.mux.HandleFunc("/api/recall", s.handleAPIRecall)
	s.mux.HandleFunc("/api/notes", s.handleAPINotes)
	s.mux.HandleFunc("/api/note", s.handleAPINote)
}

// ServeHTTP implements http.Handler.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(indexHTML))
}

func (s *Server) handleRecall(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(recallHTML))
}

func (s *Server) handleAPIRecall(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	beta := parseBeta(r)

	if query == "" {
		json.NewEncoder(w).Encode([]any{})
		return
	}

	vec, err := s.idx.RecallByName(query, beta)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(vec)
}

func (s *Server) handleAPINotes(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	notes, err := s.idx.Store().ListNotes()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(notes)
}

func (s *Server) handleEditor(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(editorHTML))
}

func (s *Server) handleAPINote(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Content string `json:"content"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	result, err := s.idx.WriteNote(req.Content, index.SourceWeb)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func parseBeta(r *http.Request) float64 {
	b := r.URL.Query().Get("beta")
	if b == "" {
		return 1.0
	}
	f, err := strconv.ParseFloat(b, 64)
	if err != nil {
		return 1.0
	}
	return f
}
