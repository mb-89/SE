// se:template se/go-package 1.0.0

package main

import (
	"strings"
	"testing"
	"time"

	workqueue "se/components/work-queue"
)

// The person's page is one note: its title, then the template work-queue filled with the head
// first, the queue below and the read last, without the fill's own front matter.
func TestThePagesNoteHoldsTheHeadFirst(t *testing.T) {
	q := workqueue.Queue{Since: time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC), Complete: true, Repositories: []string{"alice/app"},
		Entries: []workqueue.Item{
			{Role: "person", Place: "Needs you", Repo: "alice/app", Number: 12, Title: "decide the layout", Step: "decide it with SE", Why: "asked"},
			{Role: "person", Place: "Owner steps", Repo: "alice/app", Number: 14, Title: "rotate the token"}}}
	note, err := pageManifest(q, "person", seRoot)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(note, "---\ntitle: \"Work queue\"\n---\n") || strings.Contains(note, "derived_from") {
		t.Fatalf("the note opens %q", note[:60])
	}
	at := func(s string) int { return strings.Index(note, s) }
	if !(at("## Next") < at("decide the layout") && at("decide the layout") < at("## The queue") &&
		at("## The queue") < at("rotate the token") && at("rotate the token") < at("## Read")) || at("## Read") < 0 {
		t.Fatalf("the note's order:\n%s", note)
	}
}
