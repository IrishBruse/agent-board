package syncboard

import "testing"

func TestDiffMarksCreateIrreversible(t *testing.T) {
	up := Snapshot{Cards: []Card{{Key: "SCRUM-1", Title: "A", Status: "To Do"}}}
	work := Snapshot{Cards: []Card{
		{Key: "SCRUM-1", Title: "A", Status: "Done"},
		{Key: "local/ab", Title: "New", Status: "To Do", Local: true},
	}}
	changes := Diff(up, work)
	if len(changes) != 2 {
		t.Fatalf("got %d changes", len(changes))
	}
	if changes[0].Action != "transition" || changes[0].Irreversible {
		t.Fatalf("transition: %+v", changes[0])
	}
	if changes[1].Action != "create" || !changes[1].Irreversible {
		t.Fatalf("create: %+v", changes[1])
	}
}

