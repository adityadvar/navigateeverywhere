package modes

import (
	"image"

	domainHint "github.com/y3owk1n/neru/internal/domain/hint"
	"github.com/y3owk1n/neru/internal/ports"
)

// drawHints is the hint manager's update callback. It runs on activation, on
// each narrowing keystroke and on reset. The first draw of an activation shows
// the overlay, later ones redraw it. Caller must hold h.mu (the manager calls
// it synchronously from SetHints, Reset, HandleInput and HandleBackspace).
func (h *handlerState) drawHints(filteredHints []*domainHint.Interface) {
	if h.overlayPort == nil {
		return
	}

	if h.config != nil && h.config.Hints.SpatialLabels && len(filteredHints) > 0 {
		prefix := h.hints.Context.Manager().CurrentInput()
		if prefix == "" {
			filteredHints = overviewHints(filteredHints, h.config.Hints.UI.FontSize)
		} else {
			filteredHints = domainHint.RemainingLabels(filteredHints, prefix)
		}
	}

	frame := ports.HintsFrame{
		Screen: h.screenBounds,
		Hints:  filteredHints,
	}

	if h.hintsFrameOnScreen {
		h.redrawFrame(frame, "update hints overlay")

		return
	}

	h.showFrame(frame, "show hints overlay")

	// Shown even if the backend had no surface, so the next draw is a redraw.
	h.hintsFrameOnScreen = true
}

// overviewHints reserves approximate badge footprints in the overview only.
// Keep the first badge of every region visible, even at a region boundary.
func overviewHints(hints []*domainHint.Interface, fontSize int) []*domainHint.Interface {
	unit := max(1, fontSize/2)
	occupied := make(map[image.Point]bool)
	var seen [256]bool
	visible := make([]*domainHint.Interface, 0, len(hints))
	for _, h := range hints {
		center := h.Position().Div(unit)
		radius := len(h.Label()) + 1
		bounds := image.Rect(center.X-radius, center.Y-1, center.X+radius, center.Y+2)
		region := h.Label()[0]
		if seen[region] && overlapsBadge(occupied, bounds) {
			continue
		}
		visible = append(visible, h)
		seen[region] = true
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				occupied[image.Pt(x, y)] = true
			}
		}
	}
	return visible
}

func overlapsBadge(occupied map[image.Point]bool, bounds image.Rectangle) bool {
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if occupied[image.Pt(x, y)] {
				return true
			}
		}
	}
	return false
}
