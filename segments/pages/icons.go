package pages

import (
	h "morning30/internal/htmlx"
)

// icon draws a small outline icon (24×24 grid, current text colour) so
// buttons never rely on text symbols or emoji that render differently on
// every phone. filled paints the shape (used for a selected star).
func icon(name string, filled bool) h.Node {
	class := "ic ic-" + name // the name lets right-to-left layouts mirror arrows
	if filled {
		class += " fill"
	}
	var shapes string
	switch name {
	case "back":
		shapes = `<path d="M5 12h14"></path><path d="M5 12l6 6"></path><path d="M5 12l6-6"></path>`
	case "prev":
		shapes = `<path d="M15 6l-6 6 6 6"></path>`
	case "expand":
		shapes = `<path d="M6 9l6 6 6-6"></path>`
	case "next":
		shapes = `<path d="M9 6l6 6-6 6"></path>`
	case "to":
		shapes = `<path d="M5 12h14"></path><path d="M13 6l6 6-6 6"></path>`
	case "check":
		shapes = `<path d="M5 12l5 5L20 7"></path>`
	case "up":
		shapes = `<path d="M12 19V5"></path><path d="M6 11l6-6 6 6"></path>`
	case "down":
		shapes = `<path d="M12 5v14"></path><path d="M6 13l6 6 6-6"></path>`
	case "close":
		shapes = `<path d="M18 6L6 18"></path><path d="M6 6l12 12"></path>`
	case "plus":
		shapes = `<path d="M12 5v14"></path><path d="M5 12h14"></path>`
	case "minus":
		shapes = `<path d="M5 12h14"></path>`
	case "edit":
		shapes = `<path d="M4 20h4L18.5 9.5a2.83 2.83 0 0 0-4-4L4 16v4"></path><path d="M13.5 6.5l4 4"></path>`
	case "star":
		shapes = `<path d="M12 17.75l-6.17 3.25 1.18-6.88-5-4.87 6.9-1L12 2l3.09 6.25 6.9 1-5 4.87 1.18 6.88z"></path>`
	case "info":
		shapes = `<circle cx="12" cy="12" r="9"></circle><path d="M12 8h.01"></path><path d="M11 12h1v4h1"></path>`
	case "replace":
		shapes = `<path d="M7 10h14l-4-4"></path><path d="M17 14H3l4 4"></path>`
	case "sparkles":
		shapes = `<path d="M16 18a2 2 0 0 1 2 2a2 2 0 0 1 2-2a2 2 0 0 1-2-2a2 2 0 0 1-2 2"></path><path d="M16 6a2 2 0 0 1 2 2a2 2 0 0 1 2-2a2 2 0 0 1-2-2a2 2 0 0 1-2 2"></path><path d="M9 18a6 6 0 0 1 6-6a6 6 0 0 1-6-6a6 6 0 0 1-6 6a6 6 0 0 1 6 6"></path>`
	case "settings":
		shapes = `<path d="M4 6h8"></path><path d="M16 6h4"></path><circle cx="14" cy="6" r="2"></circle><path d="M4 12h2"></path><path d="M10 12h10"></path><circle cx="8" cy="12" r="2"></circle><path d="M4 18h11"></path><path d="M19 18h1"></path><circle cx="17" cy="18" r="2"></circle>`
	}
	return h.Svg(
		h.Class(class),
		h.Attr("viewBox", "0 0 24 24"),
		h.Attr("fill", "none"),
		h.Attr("stroke", "currentColor"),
		h.Attr("stroke-width", "2"),
		h.Attr("stroke-linecap", "round"),
		h.Attr("stroke-linejoin", "round"),
		h.AriaHidden("true"),
		h.Attr("focusable", "false"),
		h.Raw(shapes),
	)
}
