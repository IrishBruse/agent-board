package desktop

import (
	"strings"

	"github.com/IrishBruse/agent-board/internal/board"
	"github.com/egoist/mygo/ui"
)

// Task kinds follow OpenBoard's TaskKind icons (openboard linux/src/ui.rs, Glyph::Kind).
type taskKind int

const (
	taskKindTask taskKind = iota
	taskKindFeature
	taskKindImprovement
	taskKindBug
)

func itemTaskKind(item board.Item) taskKind {
	for _, label := range item.Labels {
		switch strings.ToLower(strings.TrimSpace(label)) {
		case "bug":
			return taskKindBug
		case "feature":
			return taskKindFeature
		case "improvement":
			return taskKindImprovement
		case "task":
			return taskKindTask
		}
	}
	lower := strings.ToLower(item.Title)
	if strings.Contains(lower, "bug") || strings.HasPrefix(lower, "fix ") {
		return taskKindBug
	}
	return taskKindTask
}

func taskKindIcon(item board.Item) *ui.SVG {
	switch itemTaskKind(item) {
	case taskKindFeature:
		return kindFeatureIcon
	case taskKindImprovement:
		return kindImprovementIcon
	case taskKindBug:
		return kindBugIcon
	default:
		return kindTaskIcon
	}
}
