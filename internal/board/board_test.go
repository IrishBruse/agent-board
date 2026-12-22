package board

import "testing"

func TestMemoryStoreCreate(t *testing.T) {
	s := NewMemoryStore()
	item, err := s.Create("New card", ToDo)
	if err != nil {
		t.Fatal(err)
	}
	if item.Key != "LOCAL-1" {
		t.Fatalf("key %q want LOCAL-1", item.Key)
	}
	list := s.List()
	if len(list) != len(sampleItems())+1 {
		t.Fatalf("list len %d", len(list))
	}
}

func TestMemoryStoreArchive(t *testing.T) {
	s := NewMemoryStore()
	if err := s.SetArchived("SCRUM-37", true); err != nil {
		t.Fatal(err)
	}
	got := ColumnItems(s.List(), "", nil, Done)
	for _, item := range got {
		if item.Key == "SCRUM-37" {
			t.Fatal("archived item should not appear on the board")
		}
	}
	if err := s.SetArchived("SCRUM-37", false); err != nil {
		t.Fatal(err)
	}
}

func TestMemoryStoreDelete(t *testing.T) {
	s := NewMemoryStore()
	before := len(s.List())
	if err := s.Delete("SCRUM-37"); err != nil {
		t.Fatal(err)
	}
	if len(s.List()) != before-1 {
		t.Fatalf("list len %d want %d", len(s.List()), before-1)
	}
	if _, err := s.Get("SCRUM-37"); err == nil {
		t.Fatal("Get should fail after delete")
	}
}
