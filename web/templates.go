package web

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
.btn-primary {
  background: var(--text);
  color: var(--bg);
  border-color: var(--text);
}
.btn-primary:hover { transform: translateY(-1px); }
.btn-ghost {
  background: transparent;
  color: var(--text);
}
.btn-ghost:hover { border-color: var(--cool); }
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
}
.nav-link:hover { color: var(--cool); text-decoration: none; }
.nav-link.active { color: var(--text); }

/* --- LAYOUT --- */
.wrap {
  max-width: 720px;
  margin: 0 auto;
  padding: 0 var(--space-5);
}
.wrap-wide {
  max-width: 920px;
  margin: 0 auto;
  padding: 0 var(--space-5);
}
.page {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
}
.page-content {
  flex: 1;
  padding: var(--space-8) 0 var(--space-11);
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
}
.note-item:hover { background: var(--surface); }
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
  .wrap, .wrap-wide { padding: 0 var(--space-4); }
  .page-content { padding: var(--space-7) 0 var(--space-9); }
  .nav { padding: var(--space-3) var(--space-4); }
  .result-item { grid-template-columns: 1fr; }
  .note-item { flex-direction: column; gap: var(--space-2); }
  .note-right { width: 100%; justify-content: space-between; }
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
    </div>
  </nav>
  <main class="page-content">
    <div class="wrap">`

const layoutClose = `
    </div>
  </main>
  <footer class="status-bar">
    <span>lyap</span>
  </footer>
</body>
</html>`

const indexHTML = layoutOpen + `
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

const recallHTML = layoutOpen + `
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
` + layoutClose

const editorHTML = layoutOpen + `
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
