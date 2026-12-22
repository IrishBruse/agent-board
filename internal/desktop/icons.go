package desktop

import "github.com/egoist/mygo/ui"

func strokeIcon(shapes string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">` + shapes + `</svg>`))
}

var (
	boardIcon = strokeIcon(`<rect x="3" y="3" width="7" height="7" rx="1.5"/><rect x="14" y="3" width="7" height="7" rx="1.5"/><rect x="3" y="14" width="7" height="7" rx="1.5"/><rect x="14" y="14" width="7" height="7" rx="1.5"/>`)
	kanbanIcon = strokeIcon(`<rect x="3" y="3" width="5" height="18" rx="1"/><rect x="10" y="3" width="5" height="12" rx="1"/><rect x="17" y="3" width="5" height="15" rx="1"/>`)
	searchIcon = strokeIcon(`<circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/>`)
	filterIcon = strokeIcon(`<path d="M3 6h18M7 12h10M10 18h4"/>`)
	plusIcon   = strokeIcon(`<path d="M12 5v14M5 12h14"/>`)
	dotsIcon   = strokeIcon(`<circle cx="5" cy="12" r="1"/><circle cx="12" cy="12" r="1"/><circle cx="19" cy="12" r="1"/>`)

	todoIcon       = strokeIcon(`<circle cx="12" cy="12" r="9"/>`)
	inProgressIcon = strokeIcon(`<circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/>`)
	inReviewIcon   = strokeIcon(`<path d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7-10-7-10-7z"/><circle cx="12" cy="12" r="3"/>`)
	doneIcon       = strokeIcon(`<circle cx="12" cy="12" r="9"/><path d="m8.5 12.5 2.5 2.5 5-5.5"/>`)

	checklistIcon = strokeIcon(`<path d="M9 6h11M9 12h11M9 18h11"/><path d="M5 6h.01M5 12h.01M5 18h.01"/>`)
	tagDotIcon    = strokeIcon(`<circle cx="12" cy="12" r="4" fill="currentColor" stroke="none"/>`)
	folderIcon    = strokeIcon(`<path d="M4 20h16a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-7.93a2 2 0 0 1-1.66-.9l-.82-1.2A2 2 0 0 0 7.93 3H4a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2Z"/>`)
)