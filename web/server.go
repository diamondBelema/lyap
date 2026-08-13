package web

import (
	"encoding/json"
	"net/http"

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
	s.mux.HandleFunc("/api/recall", s.handleAPIRecall)
	s.mux.HandleFunc("/api/notes", s.handleAPINotes)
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
	beta := 1.0
	if b := r.URL.Query().Get("beta"); b != "" {
		// Parse beta...
	}

	if query == "" {
		json.NewEncoder(w).Encode([]any{})
		return
	}

	// Vectorize query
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
	// TODO: return note list
	json.NewEncoder(w).Encode([]any{})
}
