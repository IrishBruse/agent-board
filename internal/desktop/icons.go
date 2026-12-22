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
	settingsIcon        = openboardFillIcon(`M128,80a48,48,0,1,0,48,48A48.05,48.05,0,0,0,128,80Zm0,80a32,32,0,1,1,32-32A32,32,0,0,1,128,160ZM176,72H152.75L144.64,43.21a8,8,0,0,0-9.68-5.56L99,46.63a8,8,0,0,0-5.57,9.67L101.75,88H80a8,8,0,0,0,0,16H105.1l10.37,46.64L96.15,160H80a8,8,0,0,0,0,16H96.9l8.11,28.79a8,8,0,0,0,9.68,5.56l36-8.42a8,8,0,0,0,5.57-9.67L145.25,176H176a8,8,0,0,0,0-16H148.9l-10.37-46.64,19.32-9.36H176a8,8,0,0,0,0-16Zm-41.85,52.43L124,128.54,111.85,124.43,102.1,80h51.8Z`)
)
