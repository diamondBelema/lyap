package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/diamondBelema/lyap/internal/index"
)

type view int

const (
	viewList view = iota
	viewRecall
	viewEditor
)

type Model struct {
	cfg     index.Config
	idx     *index.Index
	watcher *index.Watcher

	view       view
	list       listModel
	recall     recallModel
	editor     editorModel
	err        error
}

type listModel struct {
	notes   []noteItem
	cursor  int
	selected int
}

type noteItem struct {
	id   string
	title string
	tags  []string
}

type recallModel struct {
	query      textinput.Model
	results    []recallResult
	beta       float64
	cursor     int
}

type recallResult struct {
	id    string
	score float64
	title string
}

type editorModel struct {
	content textinput.Model
	cursor  int
	title   string
}

// recallQueryMsg is sent when the recall query changes.
type recallQueryMsg struct {
	query string
}

// recallResultsMsg holds recall results.
type recallResultsMsg struct {
	results []recallResult
}

// noteSavedMsg is sent after a note is saved.
type noteSavedMsg struct{}

// New creates a new TUI model.
func New(cfg index.Config, idx *index.Index, watcher *index.Watcher) Model {
	ti := textinput.New()
	ti.Placeholder = "recall notes..."
	ti.Focus()

	eti := textinput.New()
	eti.Placeholder = "note content..."

	return Model{
		cfg:     cfg,
		idx:     idx,
		watcher: watcher,
		view:    viewList,
		recall: recallModel{
			query: ti,
			beta:  cfg.BetaDefault,
		},
		editor: editorModel{
			content: eti,
		},
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "/":
			m.view = viewRecall
			m.recall.query.Focus()
			return m, textinput.Blink
		case "n":
			m.view = viewEditor
			m.editor.content.Focus()
			return m, textinput.Blink
		case "esc":
			m.view = viewList
			return m, nil
		case "enter":
			if m.view == viewList && len(m.list.notes) > 0 {
				// Select note — open in editor
				note := m.list.notes[m.list.cursor]
				m.view = viewEditor
				m.editor.content.SetValue(note.title)
				m.editor.content.Focus()
				return m, textinput.Blink
			}
			if m.view == viewEditor {
				// Save note
				content := m.editor.content.Value()
				if content == "" {
					return m, nil
				}
				cmd := m.saveNote(content)
				return m, cmd
			}
		case "up", "k":
			if m.view == viewList && m.list.cursor > 0 {
				m.list.cursor--
			}
			if m.view == viewRecall && m.recall.cursor > 0 {
				m.recall.cursor--
			}
		case "down", "j":
			if m.view == viewList && m.list.cursor < len(m.list.notes)-1 {
				m.list.cursor++
			}
			if m.view == viewRecall && m.recall.cursor < len(m.recall.results)-1 {
				m.recall.cursor++
			}
		case "left":
			if m.view == viewRecall && m.recall.beta > 0.1 {
				m.recall.beta -= 0.1
				if m.recall.beta < 0.1 {
					m.recall.beta = 0.1
				}
			}
		case "right":
			if m.view == viewRecall && m.recall.beta < 10.0 {
				m.recall.beta += 0.1
			}
		case "d":
			if m.view == viewList && len(m.list.notes) > 0 {
				// Delete note
				note := m.list.notes[m.list.cursor]
				cmd := m.deleteNote(note.id)
				return m, cmd
			}
		case "tab":
			if m.view == viewRecall && len(m.recall.results) > 0 {
				// Open selected recall result
				result := m.recall.results[m.recall.cursor]
				m.view = viewEditor
				m.editor.content.SetValue(result.title)
				m.editor.content.Focus()
				return m, textinput.Blink
			}
		}
	case tea.WindowSizeMsg:
		return m, nil
	case recallQueryMsg:
		// Run recall
		results := m.runRecall(msg.query)
		m.recall.results = results
		m.recall.cursor = 0
		return m, nil
	case noteSavedMsg:
		// Reload notes and switch to list
		m.loadNotes()
		m.view = viewList
		return m, nil
	}

	// Update current view
	switch m.view {
	case viewRecall:
		var cmd tea.Cmd
		old := m.recall.query.Value()
		m.recall.query, cmd = m.recall.query.Update(msg)
		new := m.recall.query.Value()
		if old != new {
			return m, tea.Batch(cmd, func() tea.Msg {
				return recallQueryMsg{query: new}
			})
		}
		return m, cmd
	case viewEditor:
		var cmd tea.Cmd
		m.editor.content, cmd = m.editor.content.Update(msg)
		return m, cmd
	}

	return m, nil
}

func (m Model) View() string {
	var sb strings.Builder

	// Header
	sb.WriteString("  lyap\n\n")

	switch m.view {
	case viewList:
		sb.WriteString(m.viewList())
	case viewRecall:
		sb.WriteString(m.viewRecall())
	case viewEditor:
		sb.WriteString(m.viewEditor())
	}

	// Footer
	sb.WriteString("\n  /: recall  n: new  esc: back  q: quit\n")

	return sb.String()
}

func (m Model) viewList() string {
	var sb strings.Builder

	if len(m.list.notes) == 0 {
		sb.WriteString("  no notes yet — press 'n' to create one\n")
		return sb.String()
	}

	for i, note := range m.list.notes {
		cursor := "  "
		if i == m.list.cursor {
			cursor = "→ "
		}

		title := note.title
		if title == "" {
			title = "(untitled)"
		}

		tags := ""
		if len(note.tags) > 0 {
			tags = " [" + strings.Join(note.tags, ", ") + "]"
		}

		sb.WriteString(fmt.Sprintf("%s%s%s\n", cursor, title, tags))
	}

	return sb.String()
}

func (m Model) viewRecall() string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("  recall (β=%.1f  ←/→ to adjust)\n\n", m.recall.beta))
	sb.WriteString("  ")
	sb.WriteString(m.recall.query.View())
	sb.WriteString("\n\n")

	if len(m.recall.results) > 0 {
		for i, r := range m.recall.results {
			cursor := "  "
			if i == m.recall.cursor {
				cursor = "→ "
			}
			sb.WriteString(fmt.Sprintf("%s%.3f  %s\n", cursor, r.score, r.title))
		}
		sb.WriteString("\n  tab: open  ↑/↓: navigate\n")
	} else if m.recall.query.Value() != "" {
		sb.WriteString("  no results\n")
	}

	return sb.String()
}

func (m Model) viewEditor() string {
	var sb strings.Builder

	sb.WriteString("  new note\n\n")
	sb.WriteString("  ")
	sb.WriteString(m.editor.content.View())
	sb.WriteString("\n\n  enter: save  esc: cancel\n")

	return sb.String()
}

// runRecall performs the recall operation.
func (m Model) runRecall(query string) []recallResult {
	if query == "" {
		return nil
	}

	scored, err := m.idx.RecallByName(query, m.recall.beta)
	if err != nil {
		return nil
	}

	results := make([]recallResult, len(scored))
	for i, r := range scored {
		results[i] = recallResult{
			id:    r.ID,
			score: r.Score,
			title: r.ID, // Use ID as title for now
		}
	}
	return results
}

// saveNote saves a new note.
func (m Model) saveNote(content string) tea.Cmd {
	return func() tea.Msg {
		// Create note with content as title for now
		_, err := m.idx.WriteNote(content, index.SourceTUI)
		if err != nil {
			return err
		}
		return noteSavedMsg{}
	}
}

// deleteNote deletes a note by ID.
func (m Model) deleteNote(noteID string) tea.Cmd {
	return func() tea.Msg {
		// TODO: implement note deletion in store
		return nil
	}
}

// loadNotes reloads the note list from the index.
func (m *Model) loadNotes() {
	notes, err := m.idx.ListNotes()
	if err != nil {
		m.err = err
		return
	}

	m.list.notes = make([]noteItem, len(notes))
	for i, n := range notes {
		m.list.notes[i] = noteItem{
			id:    n.ID,
			title: n.Title,
			tags:  n.Tags,
		}
	}
}
