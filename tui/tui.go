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
}

// New creates a new TUI model.
func New(cfg index.Config, idx *index.Index, watcher *index.Watcher) Model {
	ti := textinput.New()
	ti.Placeholder = "recall notes..."
	ti.Focus()

	return Model{
		cfg:     cfg,
		idx:     idx,
		watcher: watcher,
		view:    viewList,
		recall: recallModel{
			query: ti,
			beta:  cfg.BetaDefault,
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
			return m, nil
		case "esc":
			m.view = viewList
			return m, nil
		case "enter":
			if m.view == viewList && len(m.list.notes) > 0 {
				// Select note
				return m, nil
			}
		case "up", "k":
			if m.view == viewList && m.list.cursor > 0 {
				m.list.cursor--
			}
		case "down", "j":
			if m.view == viewList && m.list.cursor < len(m.list.notes)-1 {
				m.list.cursor++
			}
		}
	case tea.WindowSizeMsg:
		return m, nil
	}

	// Update current view
	switch m.view {
	case viewRecall:
		var cmd tea.Cmd
		m.recall.query, cmd = m.recall.query.Update(msg)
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

	sb.WriteString("  recall (β=")
	sb.WriteString(fmt.Sprintf("%.1f", m.recall.beta))
	sb.WriteString(")\n\n")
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
	sb.WriteString("\n\n  press enter to save, esc to cancel\n")

	return sb.String()
}
