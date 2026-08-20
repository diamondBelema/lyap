package tasks

import (
	"regexp"
	"strings"

	"github.com/diamondBelema/lyap/internal/store"
)

// checkbox re matches a markdown task list item.
// e.g. "- [ ] fix auth bug #auxxy @opencode !due:2026-08-20"
var checkbox = regexp.MustCompile(`^\s*[-*+] \[([ xX])\]\s+(.*)$`)

// annotation patterns (plain-text conventions, no new syntax)
var (
	reProject  = regexp.MustCompile(`\s#(\w+)\s*$`)
	reAssignee = regexp.MustCompile(`\s@(\w+)\s*$`)
	reDueDate  = regexp.MustCompile(`\s!due:(\S+)\s*$`)
)

// ParseNote walks a note's markdown lines and returns extracted tasks.
// Line numbers are 1-indexed.
func ParseNote(noteID, content string) []store.Task {
	lines := strings.Split(content, "\n")
	var out []store.Task

	for i, raw := range lines {
		m := checkbox.FindStringSubmatch(raw)
		if m == nil {
			continue
		}

		done := strings.ToLower(m[1]) == "x"
		t := store.Task{
			NoteID: noteID,
			LineNo: i + 1,
			Done:   done,
		}
		t.Text, t.Project, t.Assignee, t.DueDate = parseAnnotations(m[2])
		out = append(out, t)
	}

	return out
}

// parseAnnotations extracts trailing #project @assignee !due:date markers from
// the task text and returns (text, project, assignee, dueDate).
func parseAnnotations(raw string) (text, project, assignee, dueDate string) {
	text = raw

	// Pop annotations from the end so the remaining text is the description.
	if m := reDueDate.FindStringSubmatch(text); m != nil {
		dueDate = m[1]
		text = strings.TrimSpace(reDueDate.ReplaceAllString(text, ""))
	}
	if m := reAssignee.FindStringSubmatch(text); m != nil {
		assignee = m[1]
		text = strings.TrimSpace(reAssignee.ReplaceAllString(text, ""))
	}
	if m := reProject.FindStringSubmatch(text); m != nil {
		project = m[1]
		text = strings.TrimSpace(reProject.ReplaceAllString(text, ""))
	}

	return strings.TrimSpace(text), project, assignee, dueDate
}
