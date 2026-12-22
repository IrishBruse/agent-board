package desktop

import "github.com/egoist/mygo/ui"

// Line icons use a 16×16 grid, adapted from OpenBoard's draw_icon
// (https://github.com/igorsyrbu/openboard/blob/main/linux/src/ui.rs).
func openboardLineIcon(shapes string) *ui.SVG {
	return ui.MustParseSVG([]byte(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.35" stroke-linecap="round" stroke-linejoin="round">` +
			shapes +
			`</svg>`,
	))
}

// fillIcon uses Phosphor-style path data on a 256 grid, as in OpenBoard's icons.rs
// (Phosphor Icons, MIT — phosphoricons.com).
func openboardFillIcon(path string) *ui.SVG {
	return ui.MustParseSVG([]byte(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 256 256"><path d="` + path + `" fill="currentColor"/></svg>`,
	))
}

var (
	boardIcon  = openboardLineIcon(`<rect x="2.5" y="2.5" width="4.5" height="4.5" rx="1"/><rect x="9" y="2.5" width="4.5" height="4.5" rx="1"/><rect x="2.5" y="9" width="4.5" height="4.5" rx="1"/><rect x="9" y="9" width="4.5" height="4.5" rx="1"/>`)
	searchIcon = openboardLineIcon(`<circle cx="7" cy="7" r="4.2"/><path d="M10.2 10.2 13.5 13.5"/>`)
	filterIcon = openboardLineIcon(`<path d="M3 5h10M5 8h6M7 11h2"/>`)
	plusIcon   = openboardLineIcon(`<path d="M8 3v10M3 8h10"/>`)
	dotsIcon   = openboardLineIcon(`<circle cx="3.5" cy="8" r="0.75" fill="currentColor" stroke="none"/><circle cx="8" cy="8" r="0.75" fill="currentColor" stroke="none"/><circle cx="12.5" cy="8" r="0.75" fill="currentColor" stroke="none"/>`)

	// Column status glyphs match OpenBoard's TaskStatus icons (ui.rs).
	todoIcon       = openboardLineIcon(`<circle cx="8" cy="8" r="5.8"/>`)
	inProgressIcon = openboardLineIcon(`<circle cx="8" cy="8" r="5.8"/><path d="M8 4.8v3.2l2.2 1.4"/>`)
	inReviewIcon   = openboardLineIcon(`<circle cx="8" cy="8" r="5.8"/><path d="M8 5v3.6"/><circle cx="8" cy="10.8" r="0.45" fill="currentColor" stroke="none"/>`)
	doneIcon       = openboardLineIcon(`<circle cx="8" cy="8" r="5.8"/><path d="m5.2 8.2 2 2 5.6-4.2"/>`)

	checklistIcon = openboardLineIcon(
		`<circle cx="3" cy="4.5" r="0.45" fill="currentColor" stroke="none"/><path d="M6 4.5h7.5"/>` +
			`<circle cx="3" cy="8" r="0.45" fill="currentColor" stroke="none"/><path d="M6 8h7.5"/>` +
			`<circle cx="3" cy="11.5" r="0.45" fill="currentColor" stroke="none"/><path d="M6 11.5h7.5"/>`,
	)

	// Work-item kinds: OpenBoard Glyph::Kind shapes, monochrome like column status icons.
	kindTaskIcon = openboardLineIcon(`<rect x="4" y="4" width="8" height="8" rx="1.5"/><path d="M6 8.2 7.5 9.7 10 6.4"/>`)
	// Feature / idea cards use a lightbulb, as in OpenBoard's reference board UI.
	kindFeatureIcon = openboardLineIcon(
		`<path d="M8 2.2C6.1 2.2 4.6 3.6 4.6 5.4c0 1.2.7 2.2 1.7 2.7V10h3.4V8.1c1-.5 1.7-1.5 1.7-2.7 0-1.8-1.5-3.2-3.4-3.2Z"/>` +
			`<path d="M6.3 10.8h3.4v1.2H6.3z"/>`,
	)
	kindImprovementIcon = openboardLineIcon(`<rect x="4" y="4" width="8" height="8" rx="1.5"/><path d="M6.5 9.5 9.5 6.5"/><path d="M7.3 6.5H9.5V8.7"/>`)
	kindBugIcon         = openboardLineIcon(`<rect x="6" y="5.5" width="4" height="6.5" rx="2"/><path d="M3.8 6.8H6M10 6.8H12.2M3.8 8.8H6M10 8.8H12.2M3.8 10.8H6M10 10.8H12.2M6.8 5.3 6 3.8M9.2 5.3 10 3.8"/>`)
	tagDotIcon          = openboardLineIcon(`<circle cx="8" cy="8" r="3" fill="currentColor" stroke="none"/>`)
	folderIcon          = openboardFillIcon(`M216,72H131.31L104,44.69A15.88,15.88,0,0,0,92.69,40H40A16,16,0,0,0,24,56V200.62A15.41,15.41,0,0,0,39.39,216h177.5A15.13,15.13,0,0,0,232,200.89V88A16,16,0,0,0,216,72ZM40,56H92.69l16,16H40Z`)
	// Phosphor Gear fill (MIT, phosphoricons.com).
	settingsIcon = openboardFillIcon(`M216,130.16q.06-2.16,0-4.32l14.92-18.64a8,8,0,0,0,1.48-7.06,107.6,107.6,0,0,0-10.88-26.25,8,8,0,0,0-6-3.93l-23.72-2.64q-1.48-1.56-3-3L186,40.54a8,8,0,0,0-3.94-6,107.29,107.29,0,0,0-26.25-10.86,8,8,0,0,0-7.06,1.48L130.16,40Q128,40,125.84,40L107.2,25.11a8,8,0,0,0-7.06-1.48A107.6,107.6,0,0,0,73.89,34.51a8,8,0,0,0-3.93,6L67.32,64.27q-1.56,1.49-3,3L40.54,70a8,8,0,0,0-6,3.94,107.71,107.71,0,0,0-10.87,26.25,8,8,0,0,0,1.49,7.06L40,125.84Q40,128,40,130.16L25.11,148.8a8,8,0,0,0-1.48,7.06,107.6,107.6,0,0,0,10.88,26.25,8,8,0,0,0,6,3.93l23.72,2.64q1.49,1.56,3,3L70,215.46a8,8,0,0,0,3.94,6,107.71,107.71,0,0,0,26.25,10.87,8,8,0,0,0,7.06-1.49L125.84,216q2.16.06,4.32,0l18.64,14.92a8,8,0,0,0,7.06,1.48,107.21,107.21,0,0,0,26.25-10.88,8,8,0,0,0,3.93-6l2.64-23.72q1.56-1.48,3-3L215.46,186a8,8,0,0,0,6-3.94,107.71,107.71,0,0,0,10.87-26.25,8,8,0,0,0-1.49-7.06ZM128,168a40,40,0,1,1,40-40A40,40,0,0,1,128,168Z`)
)
