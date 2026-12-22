package desktop

import (
	"testing"

	"github.com/IrishBruse/agent-board/internal/board"
)

func TestItemsEqualDetectsCLIEdits(t *testing.T) {
	a := []board.Item{{Key: "AGENT-3", Title: "Route", Status: board.ToDo, Labels: []string{"plan"}}}
	b := []board.Item{{Key: "AGENT-3", Title: "Route", Status: board.InReview, Labels: []string{"plan"}}}
	if !itemsEqual(a, a) {
		t.Fatal("identical items should match")
	}
	if itemsEqual(a, b) {
		t.Fatal("status change should not match")
	}
}
