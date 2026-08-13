package web

import (
	"encoding/json"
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

	var sb strings.Builder
	for _, r := range results {
		sb.WriteString(`<div class="result-item">`)
		sb.WriteString(fmt.Sprintf(`<span class="result-title">%s</span>`, escapeHTML(r.ID)))
		sb.WriteString(fmt.Sprintf(`<span class="result-score">%.3f</span>`, r.Score))
		sb.WriteString(`</div>`)
	}

	w.Write([]byte(sb.String()))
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

	var sb strings.Builder
	for _, n := range notes {
		title := n.ID
		if title == "" {
			title = "(untitled)"
		}
		sb.WriteString(`<div class="note-item">`)
		sb.WriteString(fmt.Sprintf(`<span class="note-title">%s</span>`, escapeHTML(title)))
		sb.WriteString(`<div class="note-right">`)
		if len(n.Tags) > 0 {
			sb.WriteString(`<div class="note-tags">`)
			for _, tag := range n.Tags {
				sb.WriteString(fmt.Sprintf(`<span class="note-tag">%s</span>`, escapeHTML(tag)))
			}
			sb.WriteString(`</div>`)
		}
		sb.WriteString(fmt.Sprintf(`<span class="note-date">%s</span>`, n.CreatedAt.Format("Jan 2")))
		sb.WriteString(`</div></div>`)
	}

	w.Write([]byte(sb.String()))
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

func escapeHTML(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, `"`, "&quot;")
	return s
}
