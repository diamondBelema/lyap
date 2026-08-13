package web

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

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

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	if query == "" {
		w.Write([]byte(`<div class="empty"><p>type to recall notes...</p></div>`))
		return
	}

	results, err := s.idx.RecallByName(query, beta)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if len(results) == 0 {
		w.Write([]byte(`<div class="empty"><p>no results found</p></div>`))
		return
	}

	for _, r := range results {
		fmt.Fprintf(w, `<div class="result-item"><span class="result-title">%s</span><span class="result-score">%.3f</span></div>`, escapeHTML(r.ID), r.Score)
	}
}

func (s *Server) handleAPINotes(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	notes, err := s.idx.Store().ListNotes()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if len(notes) == 0 {
		w.Write([]byte(`<div class="empty"><p>no notes yet</p><a href="/new" class="btn btn-ghost btn-sm">create first note</a></div>`))
		return
	}

	for _, n := range notes {
		title := n.Path
		if idx := strings.LastIndex(title, "/"); idx >= 0 {
			title = title[idx+1:]
		}
		if idx := strings.LastIndex(title, "."); idx >= 0 {
			title = title[:idx]
		}
		if title == "" {
			title = "(untitled)"
		}
		fmt.Fprintf(w, `<div class="note-item"><span class="note-title">%s</span>`, escapeHTML(title))
		if len(n.Tags) > 0 {
			w.Write([]byte(`<div class="note-right"><div class="note-tags">`))
			for _, tag := range n.Tags {
				fmt.Fprintf(w, `<span class="note-tag">%s</span>`, escapeHTML(tag))
			}
			w.Write([]byte(`</div>`))
		}
		fmt.Fprintf(w, `<span class="note-date">%s</span></div></div>`, n.CreatedAt.Format("Jan 2"))
	}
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

	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	content := r.FormValue("content")
	if content == "" {
		http.Error(w, "content is required", http.StatusBadRequest)
		return
	}

	if _, err := s.idx.WriteNote(content, index.SourceWeb); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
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

func escapeHTML(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, `"`, "&quot;")
	return s
}
