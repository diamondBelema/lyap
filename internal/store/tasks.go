package store

import (
	"database/sql"
	"strings"
)

// Task represents a checkbox task extracted from a note's markdown.
type Task struct {
	NoteID  string
	LineNo  int
	Text    string
	Done    bool
	Project string
	Assignee string
	DueDate string
}

// ClearTasks removes all extracted tasks (the table is a disposable cache).
func (s *Store) ClearTasks() error {
	_, err := s.db.Exec(`DELETE FROM tasks`)
	return err
}

// ClearTasksForNote removes tasks for a single note (before re-saving them).
func (s *Store) ClearTasksForNote(noteID string) error {
	_, err := s.db.Exec(`DELETE FROM tasks WHERE note_id = ?`, noteID)
	return err
}

// SaveTask inserts or replaces a single extracted task.
func (s *Store) SaveTask(t Task) error {
	_, err := s.db.Exec(`
		INSERT INTO tasks (note_id, line_no, text, done, project, assignee, due_date)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(note_id, line_no) DO UPDATE SET
			text = excluded.text,
			done = excluded.done,
			project = excluded.project,
			assignee = excluded.assignee,
			due_date = excluded.due_date
	`, t.NoteID, t.LineNo, t.Text, t.Done, t.Project, t.Assignee, t.DueDate)
	return err
}

// GetTasks returns tasks filtered by the given criteria. Empty strings are ignored.
func (s *Store) GetTasks(project, assignee string, done *bool) ([]Task, error) {
	query := `SELECT note_id, line_no, text, done, project, assignee, due_date FROM tasks`
	args := []any{}

	conds := []string{}
	if project != "" {
		conds = append(conds, `project = ?`)
		args = append(args, project)
	}
	if assignee != "" {
		conds = append(conds, `assignee = ?`)
		args = append(args, assignee)
	}
	if done != nil {
		conds = append(conds, `done = ?`)
		args = append(args, *done)
	}

	if len(conds) > 0 {
		query += ` WHERE ` + strings.Join(conds, " AND ")
	}
	query += ` ORDER BY due_date ASC NULLS LAST, note_id, line_no`

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanTasks(rows)
}

// GetTaskByNoteLine fetches a single task by note ID and line number.
func (s *Store) GetTaskByNoteLine(noteID string, lineNo int) (*Task, error) {
	var t Task
	err := s.db.QueryRow(`
		SELECT note_id, line_no, text, done, project, assignee, due_date
		FROM tasks WHERE note_id = ? AND line_no = ?
	`, noteID, lineNo).Scan(&t.NoteID, &t.LineNo, &t.Text, &t.Done, &t.Project, &t.Assignee, &t.DueDate)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func scanTasks(rows *sql.Rows) ([]Task, error) {
	var tasks []Task
	for rows.Next() {
		t := Task{}
		if err := rows.Scan(&t.NoteID, &t.LineNo, &t.Text, &t.Done, &t.Project, &t.Assignee, &t.DueDate); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, nil
}
