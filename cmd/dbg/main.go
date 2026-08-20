package main

import (
	"fmt"
	"os"
	"github.com/diamondBelema/lyap/internal/tasks"
)

func main() {
	doc, _ := os.ReadFile("/tmp/lyap-test/go-concurrency.md")
	detail := tasks.ParseNote("go-concurrency", string(doc))
	if len(detail) == 0 {
		fmt.Println("NO TASKS FOUND")
	}
	for _, t := range detail {
		fmt.Printf("line %d done=%v text=%q project=%q assignee=%q due=%q\n", t.LineNo, t.Done, t.Text, t.Project, t.Assignee, t.DueDate)
	}
	fmt.Println("last 400 chars:", string(doc[len(doc)-400:]))
}
