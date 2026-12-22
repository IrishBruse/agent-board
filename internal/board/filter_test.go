package board

import "testing"

func TestMatchItemsSearchAndLabels(t *testing.T) {
	items := []Item{
		{Key: "A-1", Title: "Alpha", Labels: []string{"MVP"}, Status: ToDo},
		{Key: "B-2", Title: "Beta", Labels: []string{"UX"}, Status: ToDo},
	}
	got := MatchItems(items, "alpha", nil)
	if len(got) != 1 || got[0].Key != "A-1" {
		t.Fatalf("search: got %+v", got)
	}
	got = MatchItems(items, "", []string{"UX"})
	if len(got) != 1 || got[0].Key != "B-2" {
		t.Fatalf("label: got %+v", got)
	}
}

func TestColumnItemsHidesArchivedUnlessSearching(t *testing.T) {
	items := []Item{
		{Key: "A-1", Title: "Done thing", Status: Done, Archived: true},
		{Key: "B-2", Title: "Active", Status: Done},
	}
	got := ColumnItems(items, "", nil, Done)
	if len(got) != 1 || got[0].Key != "B-2" {
		t.Fatalf("without search: %+v", got)
	}
	got = ColumnItems(items, "done thing", nil, Done)
	if len(got) != 1 || got[0].Key != "A-1" {
		t.Fatalf("with search: %+v", got)
	}
}
