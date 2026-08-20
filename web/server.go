package web

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/diamondBelema/lyap/internal/index"
	"github.com/diamondBelema/lyap/internal/settings"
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
	s.mux.HandleFunc("/note", s.handleNoteDetail)
	s.mux.HandleFunc("/edit", s.handleEdit)
	s.mux.HandleFunc("/tags", s.handleTags)
	s.mux.HandleFunc("/tasks", s.handleTasks)
	s.mux.HandleFunc("/clusters", s.handleClusters)
	s.mux.HandleFunc("/settings", s.handleSettings)
	s.mux.HandleFunc("/api/recall", s.handleAPIRecall)
	s.mux.HandleFunc("/api/notes", s.handleAPINotes)
	s.mux.HandleFunc("/api/notes/count", s.handleAPINoteCount)
	s.mux.HandleFunc("/api/note", s.handleAPINote)
	s.mux.HandleFunc("/api/task/toggle", s.handleAPITaskToggle)
	s.mux.HandleFunc("/api/settings", s.handleAPISettings)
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

	for _, scored := range results {
		title := scored.ID
		note, _ := s.idx.Store().GetNote(scored.ID)
		if note != nil {
			t := note.Path
			if idx := strings.LastIndex(t, "/"); idx >= 0 {
				t = t[idx+1:]
			}
			if idx := strings.LastIndex(t, "."); idx >= 0 {
				t = t[:idx]
			}
			if t != "" {
				title = t
			}
		}
		fmt.Fprintf(w, `<div class="result-item"><a href="/note?id=%s"><span class="result-title">%s</span></a><span class="result-score">%.3f</span></div>`, escapeHTML(scored.ID), escapeHTML(title), scored.Score)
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
		fmt.Fprintf(w, `<div class="note-item" onclick="window.location.href='/note?id=%s'"><span class="note-title">%s</span>`, escapeHTML(n.ID), escapeHTML(title))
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

func (s *Server) handleNoteDetail(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}

	detail, err := s.idx.GetNoteDetail(id)
	if err != nil {
		http.Error(w, "note not found", http.StatusNotFound)
		return
	}

	title := detail.Title
	if title == "" {
		title = "(untitled)"
	}

	content := renderMarkdown(detail.Content)
	createdAt := detail.CreatedAt.Format("Jan 2, 2006")

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(detailHTML(title, content, detail.ID, createdAt, detail.Tags)))
}

func (s *Server) handleEdit(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}

	detail, err := s.idx.GetNoteDetail(id)
	if err != nil {
		http.Error(w, "note not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(editHTML(detail.ID, detail.Content)))
}

func (s *Server) handleAPINoteCount(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	count, err := s.idx.Store().CountNotes()
	if err != nil {
		w.Write([]byte("0 notes"))
		return
	}
	if count == 1 {
		w.Write([]byte("1 note"))
	} else {
		fmt.Fprintf(w, "%d notes", count)
	}
}

func (s *Server) handleAPINote(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		s.handleAPINoteCreate(w, r)
	case http.MethodPut:
		s.handleAPINoteUpdate(w, r)
	case http.MethodDelete:
		s.handleAPINoteDelete(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleAPINoteCreate(w http.ResponseWriter, r *http.Request) {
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

func (s *Server) handleAPINoteUpdate(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	id := r.FormValue("id")
	content := r.FormValue("content")
	if id == "" || content == "" {
		http.Error(w, "id and content are required", http.StatusBadRequest)
		return
	}

	if err := s.idx.UpdateNoteContent(id, content); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (s *Server) handleAPINoteDelete(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "id is required", http.StatusBadRequest)
		return
	}

	if err := s.idx.DeleteNoteFile(id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (s *Server) handleTags(w http.ResponseWriter, r *http.Request) {
	tagMap, err := s.idx.Store().AllTags()
	if err != nil {
		tagMap = map[string]int{}
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(tagsHTML(tagMap)))
}

func (s *Server) handleTasks(w http.ResponseWriter, r *http.Request) {
	project := r.URL.Query().Get("project")
	assignee := r.URL.Query().Get("assignee")
	doneStr := r.URL.Query().Get("done")
	showDone := doneStr == "1"

	var doneFilter *bool
	if !showDone {
		d := false
		doneFilter = &d
	}

	tasks, _ := s.idx.Store().GetTasks(project, assignee, doneFilter)

	allTags, _ := s.idx.Store().AllTags()
	projectSet := map[string]bool{}
	assigneeSet := map[string]bool{}
	for _, t := range tasks {
		if t.Project != "" {
			projectSet[t.Project] = true
		}
		if t.Assignee != "" {
			assigneeSet[t.Assignee] = true
		}
	}
	_ = allTags

	var projects []string
	for p := range projectSet {
		projects = append(projects, p)
	}
	var assignees []string
	for a := range assigneeSet {
		assignees = append(assignees, a)
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(tasksHTML(tasks, projects, assignees, project, assignee, showDone)))
}

func (s *Server) handleClusters(w http.ResponseWriter, r *http.Request) {
	clusters, _ := s.idx.Store().GetAllClusters()

	var views []clusterView
	for _, c := range clusters {
		noteIDs, _ := s.idx.Store().ClusterNotes(c.ID)
		var notes []clusterNote
		for _, id := range noteIDs {
			n, _ := s.idx.Store().GetNote(id)
			title := id
			if n != nil {
				t := n.Path
				if idx := strings.LastIndex(t, "/"); idx >= 0 {
					t = t[idx+1:]
				}
				if idx := strings.LastIndex(t, "."); idx >= 0 {
					t = t[:idx]
				}
				if t != "" {
					title = t
				}
			}
			notes = append(notes, clusterNote{ID: id, Title: title})
		}
		views = append(views, clusterView{Label: c.Label, Notes: notes})
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(clustersHTML(views)))
}

func (s *Server) handleSettings(w http.ResponseWriter, r *http.Request) {
	vaultPath := s.cfg.VaultPath
	st := settings.Load(vaultPath)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(settingsHTML(st)))
}

func (s *Server) handleAPITaskToggle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	noteID := r.URL.Query().Get("note_id")
	lineNoStr := r.URL.Query().Get("line_no")
	if noteID == "" || lineNoStr == "" {
		http.Error(w, "note_id and line_no are required", http.StatusBadRequest)
		return
	}

	lineNo, err := strconv.Atoi(lineNoStr)
	if err != nil {
		http.Error(w, "invalid line_no", http.StatusBadRequest)
		return
	}

	if err := s.idx.ToggleTask(noteID, lineNo); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (s *Server) handleAPISettings(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	vaultPath := s.cfg.VaultPath
	st := settings.Load(vaultPath)

	provider := r.FormValue("provider")
	baseURL := r.FormValue("base_url")
	apiKey := r.FormValue("api_key")
	model := r.FormValue("model")
	beta, _ := strconv.ParseFloat(r.FormValue("beta_default"), 64)
	halflife, _ := strconv.ParseFloat(r.FormValue("halflife_days"), 64)

	st.UpdateFromForm(provider, baseURL, apiKey, model, beta, halflife)
	if err := st.Save(vaultPath); err != nil {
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

func renderMarkdown(md string) string {
	lines := strings.Split(md, "\n")
	var out []string
	inCode := false
	inList := false

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		if strings.HasPrefix(trimmed, "```") {
			if inCode {
				out = append(out, "</code></pre>")
				inCode = false
			} else {
				out = append(out, "<pre><code>")
				inCode = true
			}
			continue
		}

		if inCode {
			out = append(out, escapeHTML(line))
			continue
		}

		if inList && !strings.HasPrefix(trimmed, "- ") && !strings.HasPrefix(trimmed, "* ") && trimmed != "" {
			out = append(out, "</ul>")
			inList = false
		}

		if strings.HasPrefix(trimmed, "# ") {
			out = append(out, "<h1>"+escapeHTML(trimmed[2:])+"</h1>")
		} else if strings.HasPrefix(trimmed, "## ") {
			out = append(out, "<h2>"+escapeHTML(trimmed[3:])+"</h2>")
		} else if strings.HasPrefix(trimmed, "### ") {
			out = append(out, "<h3>"+escapeHTML(trimmed[4:])+"</h3>")
		} else if strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* ") {
			if !inList {
				out = append(out, "<ul>")
				inList = true
			}
			out = append(out, "<li>"+escapeHTML(trimmed[2:])+"</li>")
		} else if strings.HasPrefix(trimmed, "> ") {
			out = append(out, "<blockquote>"+escapeHTML(trimmed[2:])+"</blockquote>")
		} else if trimmed == "" {
			out = append(out, "")
		} else {
			out = append(out, "<p>"+escapeHTML(trimmed)+"</p>")
		}
	}

	if inList {
		out = append(out, "</ul>")
	}
	if inCode {
		out = append(out, "</code></pre>")
	}

	return strings.Join(out, "\n")
}
