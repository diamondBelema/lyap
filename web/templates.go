package web

import (
	"fmt"
	"strings"

	"github.com/diamondBelema/lyap/internal/settings"
	"github.com/diamondBelema/lyap/internal/store"
)

const css = `
:root {
  --bg: #14161c;
  --surface: #1c1f28;
  --surface-2: #232732;
  --text: #ece8de;
  --text-dim: #9a9caa;
  --line: #2c3040;
  --hot: #e38b4a;
  --cool: #4fc7b0;
  --font-sans: 'IBM Plex Sans', sans-serif;
  --font-mono: 'IBM Plex Mono', monospace;
  --radius-sm: 3px;
  --radius-md: 4px;
  --space-1: 8px;
  --space-2: 12px;
  --space-3: 16px;
  --space-4: 20px;
  --space-5: 24px;
  --space-6: 28px;
  --space-7: 40px;
  --space-8: 48px;
  --space-9: 56px;
  --space-10: 64px;
  --space-11: 96px;
}

*, *::before, *::after { box-sizing: border-box; margin: 0; padding: 0; }

body {
  font-family: var(--font-sans);
  font-size: 17px;
  line-height: 1.6;
  color: var(--text);
  background: var(--bg);
  -webkit-font-smoothing: antialiased;
}

::selection { background: var(--cool); color: var(--bg); }

a { color: var(--cool); text-decoration: none; }
a:hover { text-decoration: underline; }

:focus-visible {
  outline: 2px solid var(--cool);
  outline-offset: 3px;
}

/* --- EYEBROW --- */
.eyebrow {
  font-family: var(--font-mono);
  font-size: 12px;
  letter-spacing: 0.14em;
  text-transform: uppercase;
  color: var(--text-dim);
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: var(--space-4);
}
.eyebrow::before {
  content: '';
  width: 18px;
  height: 1px;
  background: linear-gradient(90deg, var(--hot), var(--cool));
}

/* --- BUTTONS --- */
.btn {
  font-family: var(--font-mono);
  font-size: 14px;
  font-weight: 600;
  padding: 13px 22px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--line);
  cursor: pointer;
  transition: border-color 150ms ease, transform 150ms ease;
  text-decoration: none;
  display: inline-flex;
  align-items: center;
  gap: var(--space-2);
}
.btn:hover { text-decoration: none; }
.btn:active { transform: translateY(0); }
.btn-primary {
  background: var(--text);
  color: var(--bg);
  border-color: var(--text);
}
.btn-primary:hover { transform: translateY(-1px); }
.btn-primary:active { transform: translateY(0); opacity: 0.9; }
.btn-ghost {
  background: transparent;
  color: var(--text);
}
.btn-ghost:hover { border-color: var(--cool); }
.btn-ghost:active { background: var(--surface); }
.btn-sm {
  font-size: 12px;
  padding: 7px 14px;
}

/* --- INPUTS --- */
.input {
  font-family: var(--font-mono);
  font-size: 14px;
  padding: var(--space-2) var(--space-3);
  background: var(--surface);
  border: 1px solid var(--line);
  border-radius: var(--radius-sm);
  color: var(--text);
  width: 100%;
  transition: border-color 150ms ease;
}
.input:focus {
  outline: none;
  border-color: var(--cool);
}
.input:active {
  border-color: var(--cool);
}
.input::placeholder {
  color: var(--text-dim);
}

/* --- NAV --- */
.nav {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: var(--space-3) var(--space-5);
  border-bottom: 1px solid var(--line);
}
.nav-brand {
  font-family: var(--font-mono);
  font-weight: 700;
  font-size: 15px;
  color: var(--text);
  letter-spacing: -0.01em;
}
.nav-links {
  display: flex;
  gap: var(--space-4);
}
.nav-link {
  font-family: var(--font-mono);
  font-size: 13px;
  color: var(--text-dim);
  transition: color 150ms ease;
  white-space: nowrap;
}
.nav-link:hover { color: var(--cool); text-decoration: none; }
.nav-link.active { color: var(--text); }

/* --- LAYOUT --- */
.wrap {
  max-width: 720px;
  margin: 0 auto;
}
.wrap-wide {
  max-width: 920px;
  margin: 0 auto;
}
.page {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
}
.page-content {
  flex: 1;
  padding: var(--space-8) var(--space-5) var(--space-11);
}

/* --- RECALL --- */
.recall-input-wrap {
  margin-bottom: var(--space-7);
}
.recall-input {
  font-size: 17px;
  padding: var(--space-3) var(--space-4);
}
.recall-beta {
  display: flex;
  align-items: center;
  gap: var(--space-3);
  margin-top: var(--space-3);
}
.recall-beta label {
  font-family: var(--font-mono);
  font-size: 12px;
  color: var(--text-dim);
  letter-spacing: 0.06em;
  text-transform: uppercase;
}
.recall-beta .val {
  color: var(--cool);
  font-weight: 600;
}
.recall-beta input[type="range"] {
  flex: 1;
  -webkit-appearance: none;
  height: 3px;
  background: linear-gradient(90deg, var(--hot), var(--cool));
  border-radius: 2px;
  outline: none;
}
.recall-beta input[type="range"]::-webkit-slider-thumb {
  -webkit-appearance: none;
  width: 15px;
  height: 15px;
  border-radius: 50%;
  background: var(--text);
  border: 2px solid var(--bg);
  cursor: pointer;
}
.recall-beta input[type="range"]::-moz-range-thumb {
  width: 15px;
  height: 15px;
  border-radius: 50%;
  background: var(--text);
  border: 2px solid var(--bg);
  cursor: pointer;
}

/* --- RESULTS --- */
.results-list {
  display: flex;
  flex-direction: column;
}
.result-item {
  display: grid;
  grid-template-columns: 1fr auto;
  gap: var(--space-3);
  padding: var(--space-3) 0;
  border-bottom: 1px solid var(--line);
  align-items: baseline;
  cursor: pointer;
  transition: background 150ms ease;
}
.result-item a {
  color: inherit;
  text-decoration: none;
}
.result-item:hover {
  background: var(--surface);
  margin: 0 calc(-1 * var(--space-5));
  padding-left: var(--space-5);
  padding-right: var(--space-5);
}
.result-score {
  font-family: var(--font-mono);
  font-size: 12px;
  color: var(--text-dim);
}
.result-title {
  font-family: var(--font-mono);
  font-size: 15px;
  font-weight: 500;
}
.result-meta {
  font-family: var(--font-mono);
  font-size: 12px;
  color: var(--text-dim);
}
.result-tags {
  display: flex;
  gap: var(--space-1);
  margin-top: var(--space-1);
}
.result-tag {
  font-family: var(--font-mono);
  font-size: 11px;
  color: var(--text-dim);
  padding: 2px 6px;
  border: 1px solid var(--line);
  border-radius: var(--radius-sm);
}

/* --- NOTE LIST --- */
.note-list {
  display: flex;
  flex-direction: column;
}
.note-item {
  display: flex;
  justify-content: space-between;
  align-items: baseline;
  padding: var(--space-3) 0;
  border-bottom: 1px solid var(--line);
  gap: var(--space-4);
  cursor: pointer;
  transition: background 150ms ease;
}
.note-item:hover {
  background: var(--surface);
  margin: 0 calc(-1 * var(--space-5));
  padding-left: var(--space-5);
  padding-right: var(--space-5);
}
.note-title {
  font-family: var(--font-mono);
  font-size: 15px;
  font-weight: 500;
  color: var(--text);
  flex: 1;
  min-width: 0;
}
.note-title.untitled {
  color: var(--text-dim);
  font-style: italic;
}
.note-right {
  display: flex;
  align-items: center;
  gap: var(--space-3);
  flex-shrink: 0;
}
.note-tags {
  display: flex;
  gap: var(--space-1);
}
.note-tag {
  font-family: var(--font-mono);
  font-size: 11px;
  color: var(--text-dim);
  padding: 2px 6px;
  border: 1px solid var(--line);
  border-radius: var(--radius-sm);
}
.note-date {
  font-family: var(--font-mono);
  font-size: 12px;
  color: var(--text-dim);
}

/* --- EDITOR --- */
.editor-wrap {
  display: flex;
  flex-direction: column;
  gap: var(--space-4);
}
.editor-textarea {
  font-family: var(--font-mono);
  font-size: 14px;
  line-height: 1.6;
  padding: var(--space-4);
  background: var(--surface);
  border: 1px solid var(--line);
  border-radius: var(--radius-md);
  color: var(--text);
  min-height: 400px;
  resize: vertical;
  width: 100%;
  tab-size: 2;
}
.editor-textarea:focus {
  outline: none;
  border-color: var(--cool);
}
.editor-textarea::placeholder {
  color: var(--text-dim);
}
.editor-actions {
  display: flex;
  gap: var(--space-3);
}

/* --- NOTE DETAIL --- */
.note-detail-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: var(--space-6);
  gap: var(--space-4);
}
.note-detail-title {
  font-family: var(--font-mono);
  font-size: 22px;
  font-weight: 700;
  color: var(--text);
  flex: 1;
  min-width: 0;
}
.note-detail-meta {
  font-family: var(--font-mono);
  font-size: 12px;
  color: var(--text-dim);
  display: flex;
  gap: var(--space-3);
  align-items: center;
  flex-shrink: 0;
}
.note-detail-tags {
  display: flex;
  gap: var(--space-1);
}
.note-detail-content {
  font-family: var(--font-sans);
  font-size: 17px;
  line-height: 1.7;
  color: var(--text);
  max-width: 65ch;
}
.note-detail-content h1,
.note-detail-content h2,
.note-detail-content h3 {
  font-family: var(--font-mono);
  color: var(--text);
  margin: var(--space-6) 0 var(--space-3);
}
.note-detail-content h1 { font-size: 22px; }
.note-detail-content h2 { font-size: 19px; }
.note-detail-content h3 { font-size: 17px; }
.note-detail-content p {
  margin-bottom: var(--space-4);
  color: var(--text-dim);
}
.note-detail-content code {
  font-family: var(--font-mono);
  font-size: 14px;
  background: var(--surface);
  padding: 2px 6px;
  border-radius: var(--radius-sm);
}
.note-detail-content pre {
  background: var(--surface);
  border: 1px solid var(--line);
  border-radius: var(--radius-md);
  padding: var(--space-4);
  overflow-x: auto;
  margin-bottom: var(--space-4);
}
.note-detail-content pre code {
  background: none;
  padding: 0;
}
.note-detail-content ul,
.note-detail-content ol {
  margin-bottom: var(--space-4);
  padding-left: var(--space-5);
}
.note-detail-content li {
  margin-bottom: var(--space-1);
  color: var(--text-dim);
}
.note-detail-content blockquote {
  border-left: 2px solid var(--cool);
  padding-left: var(--space-4);
  margin: var(--space-4) 0;
  color: var(--text-dim);
  font-style: italic;
}
.note-detail-actions {
  display: flex;
  gap: var(--space-3);
  margin-top: var(--space-6);
  padding-top: var(--space-5);
  border-top: 1px solid var(--line);
}
.btn-danger {
  color: #e38b4a;
  border-color: #e38b4a;
}
.btn-danger:hover {
  background: #e38b4a;
  color: var(--bg);
  border-color: #e38b4a;
}

/* --- EMPTY STATE --- */
.empty {
  padding: var(--space-9) 0;
  text-align: center;
}
.empty p {
  color: var(--text-dim);
  font-size: 15px;
  margin-bottom: var(--space-4);
}

/* --- TAGS --- */
.tag-grid {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-2);
}
.tag-card {
  display: inline-flex;
  align-items: center;
  gap: var(--space-2);
  padding: var(--space-2) var(--space-3);
  background: var(--surface);
  border: 1px solid var(--line);
  border-radius: var(--radius-sm);
  font-family: var(--font-mono);
  font-size: 13px;
  color: var(--text);
  cursor: pointer;
  transition: border-color 150ms ease, background 150ms ease;
  text-decoration: none;
}
.tag-card:hover {
  border-color: var(--cool);
  background: var(--surface-2);
  text-decoration: none;
}
.tag-card.active {
  border-color: var(--cool);
  background: var(--surface-2);
}
.tag-count {
  font-size: 11px;
  color: var(--text-dim);
}

/* --- TASKS --- */
.task-filters {
  display: flex;
  gap: var(--space-3);
  margin-bottom: var(--space-5);
  flex-wrap: wrap;
}
.task-item {
  display: flex;
  align-items: flex-start;
  gap: var(--space-3);
  padding: var(--space-3) 0;
  border-bottom: 1px solid var(--line);
}
.task-check {
  width: 16px;
  height: 16px;
  margin-top: 3px;
  accent-color: var(--cool);
  cursor: pointer;
  flex-shrink: 0;
}
.task-text {
  font-family: var(--font-sans);
  font-size: 15px;
  color: var(--text);
  flex: 1;
}
.task-text.done {
  color: var(--text-dim);
  text-decoration: line-through;
}
.task-meta {
  font-family: var(--font-mono);
  font-size: 11px;
  color: var(--text-dim);
  display: flex;
  gap: var(--space-2);
  margin-top: var(--space-1);
}
.task-project {
  color: var(--cool);
}
.task-assignee {
  color: var(--hot);
}
.task-due {
  color: var(--text-dim);
}

/* --- CLUSTERS --- */
.cluster-card {
  background: var(--surface);
  border: 1px solid var(--line);
  border-radius: var(--radius-md);
  padding: var(--space-4);
  margin-bottom: var(--space-3);
}
.cluster-label {
  font-family: var(--font-mono);
  font-size: 14px;
  font-weight: 600;
  color: var(--cool);
  margin-bottom: var(--space-2);
}
.cluster-count {
  font-family: var(--font-mono);
  font-size: 12px;
  color: var(--text-dim);
  margin-bottom: var(--space-3);
}
.cluster-notes {
  display: flex;
  flex-direction: column;
  gap: var(--space-1);
}
.cluster-note {
  font-family: var(--font-mono);
  font-size: 13px;
  color: var(--text-dim);
  padding: var(--space-1) 0;
}
.cluster-note a {
  color: var(--text);
}
.cluster-note a:hover {
  color: var(--cool);
}

/* --- SETTINGS --- */
.settings-form {
  display: flex;
  flex-direction: column;
  gap: var(--space-5);
}
.settings-group {
  display: flex;
  flex-direction: column;
  gap: var(--space-3);
}
.settings-group-title {
  font-family: var(--font-mono);
  font-size: 13px;
  font-weight: 600;
  color: var(--text);
  letter-spacing: 0.04em;
  text-transform: uppercase;
  padding-bottom: var(--space-2);
  border-bottom: 1px solid var(--line);
}
.settings-row {
  display: grid;
  grid-template-columns: 140px 1fr;
  gap: var(--space-3);
  align-items: center;
}
.settings-label {
  font-family: var(--font-mono);
  font-size: 13px;
  color: var(--text-dim);
}
.settings-input {
  font-family: var(--font-mono);
  font-size: 14px;
  padding: var(--space-2) var(--space-3);
  background: var(--surface);
  border: 1px solid var(--line);
  border-radius: var(--radius-sm);
  color: var(--text);
  width: 100%;
  transition: border-color 150ms ease;
}
.settings-input:focus {
  outline: none;
  border-color: var(--cool);
}
.settings-select {
  font-family: var(--font-mono);
  font-size: 14px;
  padding: var(--space-2) var(--space-3);
  background: var(--surface);
  border: 1px solid var(--line);
  border-radius: var(--radius-sm);
  color: var(--text);
  width: 100%;
}
.settings-select:focus {
  outline: none;
  border-color: var(--cool);
}
@media (max-width: 640px) {
  .settings-row { grid-template-columns: 1fr; }
  .task-filters { flex-direction: column; }
}

/* --- STATUS --- */
.status-bar {
  font-family: var(--font-mono);
  font-size: 12px;
  color: var(--text-dim);
  padding: var(--space-2) var(--space-5);
  border-top: 1px solid var(--line);
  display: flex;
  justify-content: space-between;
}

/* --- RESPONSIVE --- */
@media (max-width: 640px) {
  .page-content { padding: var(--space-7) var(--space-4) var(--space-9); }
  .nav { padding: var(--space-3) var(--space-4); flex-wrap: wrap; gap: var(--space-2); }
  .nav-links { gap: var(--space-3); flex-wrap: wrap; }
  .nav-link { font-size: 12px; }
  .result-item { grid-template-columns: 1fr; }
  .note-item { flex-direction: column; gap: var(--space-2); }
  .note-right { width: 100%; justify-content: space-between; flex-wrap: wrap; gap: var(--space-2) var(--space-3); }
  .note-tags { flex-wrap: wrap; }
}

@media (prefers-reduced-motion: reduce) {
  * { animation: none !important; transition: none !important; }
}
`

const layoutOpen = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>lyap</title>
  <link rel="preconnect" href="https://fonts.googleapis.com">
  <link href="https://fonts.googleapis.com/css2?family=IBM+Plex+Mono:wght@400;500;600;700&family=IBM+Plex+Sans:wght@400;500;600&display=swap" rel="stylesheet">
  <style>` + css + `</style>
  <script src="https://unpkg.com/htmx.org@2.0.4"></script>
</head>
<body class="page">
  <nav class="nav">
    <a href="/" class="nav-brand">lyap</a>
    <div class="nav-links">
      <a href="/" class="nav-link">notes</a>
      <a href="/recall" class="nav-link">recall</a>
      <a href="/tags" class="nav-link">tags</a>
      <a href="/tasks" class="nav-link">tasks</a>
      <a href="/clusters" class="nav-link">clusters</a>
      <a href="/settings" class="nav-link">settings</a>
    </div>
  </nav>
  <main class="page-content">
    <div class="wrap">`

const layoutClose = `
    </div>
  </main>
  <footer class="status-bar">
    <span>lyap</span>
    <span id="note-count"></span>
  </footer>
  <script>
    fetch('/api/notes/count').then(r=>r.text()).then(t=>{
      document.getElementById('note-count').textContent=t;
    });
  </script>
</body>
</html>`

func layoutWithNav(active string) string {
	s := layoutOpen
	navItems := []string{"notes", "recall", "tags", "tasks", "clusters", "settings"}
	for _, item := range navItems {
		if item == active {
			s = strings.Replace(s, `<a href="/`+item+`" class="nav-link"`, `<a href="/`+item+`" class="nav-link active"`, 1)
		}
	}
	return s
}

const betaJS = `<script>
document.addEventListener('DOMContentLoaded', function() {
  var slider = document.querySelector('input[name="beta"]');
  var val = document.querySelector('.recall-beta .val');
  if (slider && val) {
    slider.addEventListener('input', function() {
      val.textContent = parseFloat(this.value).toFixed(1);
    });
  }
});
</script>`

var indexHTML = layoutWithNav("notes") + `
      <div class="eyebrow">notes</div>
      <div id="notes" hx-get="/api/notes" hx-trigger="load" hx-swap="innerHTML">
        <div class="empty">
          <p>loading...</p>
        </div>
      </div>
      <div style="margin-top: var(--space-5)">
        <a href="/new" class="btn btn-primary btn-sm">new note</a>
      </div>
` + layoutClose

var recallHTML = layoutWithNav("recall") + `
      <div class="eyebrow">recall</div>
      <div class="recall-input-wrap">
        <input type="text"
               class="input recall-input"
               name="q"
               placeholder="recall notes..."
               hx-get="/api/recall"
               hx-trigger="input changed delay:300ms"
               hx-include="[name='beta']"
               hx-target="#results"
               hx-swap="innerHTML">
        <div class="recall-beta">
          <label>sharpness</label>
          <input type="range" min="0.5" max="8" step="0.1" name="beta" value="2.5"
                 hx-get="/api/recall"
                 hx-trigger="input changed delay:300ms"
                 hx-include="[name='q']"
                 hx-target="#results"
                 hx-swap="innerHTML">
          <span class="val">2.5</span>
        </div>
      </div>
      <div id="results" class="results-list"></div>
` + betaJS + layoutClose

var editorHTML = layoutWithNav("") + `
      <div class="eyebrow">new note</div>
      <form hx-post="/api/note"
            hx-swap="none"
            hx-on::after-request="window.location.href = '/'">
        <div class="editor-wrap">
          <textarea class="editor-textarea"
                    name="content"
                    placeholder="write your note here..."></textarea>
          <div class="editor-actions">
            <button type="submit" class="btn btn-primary btn-sm">save</button>
            <a href="/" class="btn btn-ghost btn-sm">cancel</a>
          </div>
        </div>
      </form>
` + layoutClose

func detailHTML(title, content, noteID, createdAt string, tags []string) string {
	tagHTML := ""
	for _, t := range tags {
		tagHTML += fmt.Sprintf(`<span class="note-tag">%s</span>`, escapeHTML(t))
	}
	tagsBlock := ""
	if tagHTML != "" {
		tagsBlock = fmt.Sprintf(`<div class="note-detail-tags">%s</div>`, tagHTML)
	}
	return layoutWithNav("notes") + `
      <div class="note-detail-header">
        <div class="note-detail-title">` + escapeHTML(title) + `</div>
        <div class="note-detail-meta">
          ` + tagsBlock + `
          <span>` + escapeHTML(createdAt) + `</span>
        </div>
      </div>
      <div class="note-detail-content">` + content + `</div>
      <div class="note-detail-actions">
        <a href="/edit?id=` + noteID + `" class="btn btn-ghost btn-sm">edit</a>
        <button class="btn btn-danger btn-sm" hx-delete="/api/note?id=` + noteID + `"
                hx-confirm="delete this note?"
                hx-swap="none"
                hx-on::after-request="window.location.href = '/'">delete</button>
        <a href="/" class="btn btn-ghost btn-sm">back</a>
      </div>
` + layoutClose
}

func editHTML(noteID, content string) string {
	return layoutWithNav("") + `
      <div class="eyebrow">edit note</div>
      <form hx-put="/api/note"
            hx-swap="none"
            hx-on::after-request="window.location.href = '/note?id=` + noteID + `'">
        <input type="hidden" name="id" value="` + noteID + `">
        <div class="editor-wrap">
          <textarea class="editor-textarea"
                    name="content"
                    placeholder="write your note here...">` + escapeHTML(content) + `</textarea>
          <div class="editor-actions">
            <button type="submit" class="btn btn-primary btn-sm">save</button>
            <a href="/note?id=` + noteID + `" class="btn btn-ghost btn-sm">cancel</a>
          </div>
        </div>
      </form>
` + layoutClose
}

func tagsHTML(tagMap map[string]int) string {
	var cards string
	for tag, count := range tagMap {
		cards += fmt.Sprintf(`<a href="/tags?tag=%s" class="tag-card">%s <span class="tag-count">%d</span></a>`, escapeHTML(tag), escapeHTML(tag), count)
	}
	if cards == "" {
		cards = `<div class="empty"><p>no tags yet</p><p>tags are extracted automatically when you create notes with a tagger enabled</p></div>`
	}
	return layoutWithNav("tags") + `
      <div class="eyebrow">tags</div>
      <div class="tag-grid">` + cards + `</div>
` + layoutClose
}

func tasksHTML(tasks []store.Task, projects, assignees []string, activeProject, activeAssignee string, showDone bool) string {
	projectOptions := `<option value="">all projects</option>`
	for _, p := range projects {
		sel := ""
		if p == activeProject {
			sel = ` selected`
		}
		projectOptions += fmt.Sprintf(`<option value="%s"%s>%s</option>`, escapeHTML(p), sel, escapeHTML(p))
	}
	assigneeOptions := `<option value="">all assignees</option>`
	for _, a := range assignees {
		sel := ""
		if a == activeAssignee {
			sel = ` selected`
		}
		assigneeOptions += fmt.Sprintf(`<option value="%s"%s>%s</option>`, escapeHTML(a), sel, escapeHTML(a))
	}

	pendingSel := ` selected`
	allSel := ``
	if showDone {
		pendingSel = ``
		allSel = ` selected`
	}

	var items string
	for _, t := range tasks {
		doneClass := ""
		checked := ""
		if t.Done {
			doneClass = " done"
			checked = " checked"
		}
		meta := ""
		if t.Project != "" {
			meta += fmt.Sprintf(`<span class="task-project">#%s</span>`, escapeHTML(t.Project))
		}
		if t.Assignee != "" {
			meta += fmt.Sprintf(`<span class="task-assignee">@%s</span>`, escapeHTML(t.Assignee))
		}
		if t.DueDate != "" {
			meta += fmt.Sprintf(`<span class="task-due">!due:%s</span>`, escapeHTML(t.DueDate))
		}
		items += fmt.Sprintf(`<div class="task-item">
  <input type="checkbox" class="task-check" %s
    hx-put="/api/task/toggle?note_id=%s&line_no=%d"
    hx-swap="none"
    hx-on::after-request="window.location.reload()">
  <div>
    <div class="task-text%s">%s</div>
    %s
  </div>
</div>`, checked, escapeHTML(t.NoteID), t.LineNo, doneClass, escapeHTML(t.Text), meta)
	}
	if items == "" {
		items = `<div class="empty"><p>no tasks found</p><p>tasks are extracted from checkbox items in your notes</p></div>`
	}

	return layoutWithNav("tasks") + `
      <div class="eyebrow">tasks</div>
      <div class="task-filters">
        <select class="settings-select" onchange="window.location.href='/tasks?project='+this.value+'&assignee='+document.querySelectorAll('.task-filters select')[1].value+'&done='+document.querySelectorAll('.task-filters select')[2].value">
          ` + projectOptions + `
        </select>
        <select class="settings-select" onchange="window.location.href='/tasks?project='+document.querySelectorAll('.task-filters select')[0].value+'&assignee='+this.value+'&done='+document.querySelectorAll('.task-filters select')[2].value">
          ` + assigneeOptions + `
        </select>
        <select class="settings-select" onchange="window.location.href='/tasks?project='+document.querySelectorAll('.task-filters select')[0].value+'&assignee='+document.querySelectorAll('.task-filters select')[1].value+'&done='+this.value">
          <option value="0"` + pendingSel + `>pending</option>
          <option value="1"` + allSel + `>all</option>
        </select>
      </div>
      <div id="task-list">` + items + `</div>
` + layoutClose
}

func clustersHTML(clusters []clusterView) string {
	var cards string
	for _, c := range clusters {
		notes := ""
		for _, n := range c.Notes {
			notes += fmt.Sprintf(`<div class="cluster-note"><a href="/note?id=%s">%s</a></div>`, escapeHTML(n.ID), escapeHTML(n.Title))
		}
		cards += fmt.Sprintf(`<div class="cluster-card">
  <div class="cluster-label">%s</div>
  <div class="cluster-count">%d notes</div>
  <div class="cluster-notes">%s</div>
</div>`, escapeHTML(c.Label), len(c.Notes), notes)
	}
	if cards == "" {
		cards = `<div class="empty"><p>no clusters yet</p><p>clusters form automatically when you have 5+ notes</p></div>`
	}
	return layoutWithNav("clusters") + `
      <div class="eyebrow">clusters</div>
      ` + cards + `
` + layoutClose
}

func settingsHTML(s *settings.Settings) string {
	providers := []string{"none", "groq", "openrouter", "openai", "ollama"}
	providerOptions := ""
	for _, p := range providers {
		sel := ""
		if p == s.Provider {
			sel = ` selected`
		}
		providerOptions += fmt.Sprintf(`<option value="%s"%s>%s</option>`, p, sel, p)
	}

	return layoutWithNav("settings") + `
      <div class="eyebrow">settings</div>
      <form hx-put="/api/settings"
            hx-swap="none"
            hx-on::after-request="window.location.reload()">
        <div class="settings-form">
          <div class="settings-group">
            <div class="settings-group-title">tagger</div>
            <div class="settings-row">
              <label class="settings-label">provider</label>
              <select name="provider" class="settings-select">` + providerOptions + `</select>
            </div>
            <div class="settings-row">
              <label class="settings-label">api key</label>
              <input type="password" name="api_key" class="settings-input" value="` + escapeHTML(s.APIKey) + `" placeholder="optional">
            </div>
            <div class="settings-row">
              <label class="settings-label">base url</label>
              <input type="text" name="base_url" class="settings-input" value="` + escapeHTML(s.BaseURL) + `" placeholder="provider default">
            </div>
            <div class="settings-row">
              <label class="settings-label">model</label>
              <input type="text" name="model" class="settings-input" value="` + escapeHTML(s.Model) + `" placeholder="provider default">
            </div>
          </div>
          <div class="settings-group">
            <div class="settings-group-title">recall</div>
            <div class="settings-row">
              <label class="settings-label">beta default</label>
              <input type="number" name="beta_default" class="settings-input" value="` + fmt.Sprintf("%.1f", s.BetaDefault) + `" step="0.1" min="0.5" max="8">
            </div>
          </div>
          <div class="settings-group">
            <div class="settings-group-title">decay</div>
            <div class="settings-row">
              <label class="settings-label">halflife (days)</label>
              <input type="number" name="halflife_days" class="settings-input" value="` + fmt.Sprintf("%.1f", s.HalflifeDays) + `" step="0.5" min="1">
            </div>
          </div>
          <div>
            <button type="submit" class="btn btn-primary btn-sm">save settings</button>
          </div>
        </div>
      </form>
` + layoutClose
}

type clusterView struct {
	Label string
	Notes []clusterNote
}

type clusterNote struct {
	ID    string
	Title string
}
