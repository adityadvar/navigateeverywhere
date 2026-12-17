package app_test

import (
	"image"
	"slices"
	"testing"

	"github.com/y3owk1n/neru/internal/config"
	"github.com/y3owk1n/neru/internal/domain"
	"github.com/y3owk1n/neru/internal/domain/element"
)

func TestSimulation_SpatialHints(t *testing.T) {
	for _, mode := range []string{"direct", "refine", "backspace", "cancel"} {
		t.Run(mode, func(t *testing.T) {
			cfg := simConfig()
			cfg.Hints.SpatialLabels = true
			cfg.Hotkeys.Bindings[hintsHotkey] = []string{stepHintsClick}
			left := simElement(t, "left", image.Rect(10, 10, 50, 50), "Left")
			share := simElement(t, "share", image.Rect(1400, 10, 1500, 50), "Share")
			edit := simElement(t, "edit", image.Rect(1400, 100, 1500, 150), "Edit")
			sim := newSimHarness(t, cfg, []*element.Element{edit, left, share})
			initial := sim.openHints()
			if !slices.Equal(initial, []string{"QA", "EA", "ES"}) {
				t.Fatalf("initial labels %v", initial)
			}
			if mode == "direct" {
				sim.typeLabel("ES")
			} else {
				sim.typeLabel("E")
				if got := sim.overlay.lastHintLabels(); !slices.Equal(got, []string{"A", "S"}) {
					t.Fatalf("refined labels %v", got)
				}
				if mode == "cancel" {
					sim.press("Escape")
					sim.waitMode(domain.ModeIdle)
					if len(sim.ax.recordedClicks()) != 0 {
						t.Fatal("cancel clicked")
					}
					return
				}
				if mode == "backspace" {
					sim.press("Backspace")
					sim.waitFor("restored labels", func() bool { return slices.Equal(initial, sim.overlay.lastHintLabels()) })
					sim.typeLabel("E")
				}
				sim.typeLabel("S")
			}
			sim.waitMode(domain.ModeIdle)
			sim.waitFor("click", func() bool { return len(sim.ax.recordedClicks()) == 1 })
			if got := sim.ax.recordedClicks()[0].point; got != edit.Center() {
				t.Fatalf("clicked %v, want %v", got, edit.Center())
			}
		})
	}
}

func TestSimulation_SpatialReveal(t *testing.T) {
	cfg := simConfig()
	cfg.Hints.SpatialLabels = true
	cfg.Hotkeys.Bindings[hintsHotkey] = []string{stepHintsClick}
	first := simElement(t, "first", image.Rect(1400, 100, 1410, 110), "First")
	second := simElement(t, "second", image.Rect(1411, 100, 1421, 110), "Second")
	sim := newSimHarness(t, cfg, []*element.Element{first, second})
	if got := sim.openHints(); !slices.Equal(got, []string{"EA"}) {
		t.Fatalf("overview labels %v", got)
	}
	sim.typeLabel("E")
	if got := sim.overlay.lastHintLabels(); !slices.Equal(got, []string{"A", "S"}) {
		t.Fatalf("region labels %v", got)
	}
	sim.typeLabel("S")
	sim.waitFor("revealed click", func() bool { return len(sim.ax.recordedClicks()) == 1 })
	if got := sim.ax.recordedClicks()[0].point; got != second.Center() {
		t.Fatalf("clicked %v", got)
	}
}

func TestSimulation_SpatialScroll(t *testing.T) {
	for _, key := range []string{"j", "k"} {
		t.Run(key, func(t *testing.T) {
			cfg := simConfig()
			cfg.Hints.SpatialLabels = true
			cfg.Hints.HintCharacters = "asdflghrueiwotvpbnmcyzxq"
			cfg.Hotkeys.Bindings[hintsHotkey] = []string{stepHintsClick}
			cfg.Hints.Hotkeys["j"] = config.StringOrStringArray{"scroll", "action scroll_down"}
			cfg.Hints.Hotkeys["k"] = config.StringOrStringArray{"scroll", "action scroll_up"}
			button := simElement(t, "edit", image.Rect(100, 100, 150, 150), "Edit")
			sim := newSimHarness(t, cfg, []*element.Element{button})
			sim.openHints()
			sim.press(key)
			sim.waitMode(domain.ModeScroll)
			sim.waitFor("first scroll", func() bool { return len(sim.ax.recordedScrolls()) >= 1 })
			for i, k := range []string{"j", "k"} {
				sim.press(k)
				sim.waitFor("scroll "+k, func() bool { return len(sim.ax.recordedScrolls()) >= i+2 })
			}
			moves := sim.ax.recordedScrolls()
			if len(moves) != 3 || moves[0].Y == 0 || (moves[0].Y < 0) != (key == "j") || moves[1].Y >= 0 || moves[2].Y <= 0 || len(sim.ax.recordedClicks()) > 0 {
				t.Fatalf("unexpected scrolls or click: %v", moves)
			}
			sim.press("Escape")
			sim.waitMode(domain.ModeIdle)
		})
	}
}

func TestSimulation_SpatialDiscovery(t *testing.T) {
	for _, key := range []string{"A", "S"} {
		t.Run(key, func(t *testing.T) {
			cfg := simConfig()
			cfg.Hints.SpatialLabels = true
			cfg.Hotkeys.Bindings[hintsHotkey] = []string{stepHintsClick}
			old := simElement(t, "old", image.Rect(1400, 100, 1450, 140), "Original")
			added := simElement(t, "new", image.Rect(1500, 200, 1550, 240), "New")
			outside := simElement(t, "other", image.Rect(10, 10, 50, 50), "Outside")
			sim := newSimHarness(t, cfg, []*element.Element{old})
			initial := sim.openHints()
			sim.ax.setElements([]*element.Element{outside, added, old})
			for i := 0; i < 2; i++ {
				sim.typeLabel("E")
				sim.waitFor("discovery", func() bool { return slices.Equal(sim.overlay.lastHintLabels(), []string{"A", "S"}) })
				if i == 0 {
					sim.press("Backspace")
					sim.waitFor("original overview", func() bool { return slices.Equal(sim.overlay.lastHintLabels(), initial) })
				}
			}
			sim.typeLabel(key)
			sim.waitFor("click", func() bool { return len(sim.ax.recordedClicks()) == 1 })
			want := old.Center()
			if key == "S" {
				want = added.Center()
			}
			if got := sim.ax.recordedClicks()[0].point; got != want {
				t.Fatalf("clicked %v, want %v", got, want)
			}
		})
	}
}

func TestSimulation_SpatialEmptyRegion(t *testing.T) {
	cfg := simConfig()
	cfg.Hints.SpatialLabels = true
	cfg.Hotkeys.Bindings[hintsHotkey] = []string{stepHintsClick}
	old := simElement(t, "old", image.Rect(10, 10, 50, 50), "Original")
	added := simElement(t, "new", image.Rect(1500, 200, 1550, 240), "New")
	sim := newSimHarness(t, cfg, []*element.Element{old})
	initial := sim.openHints()
	if !slices.Equal(initial, []string{"QA"}) {
		t.Fatal(initial)
	}
	sim.ax.setElements([]*element.Element{old, added})
	sim.typeLabel("E")
	sim.waitFor("empty region discovered", func() bool { return slices.Equal(sim.overlay.lastHintLabels(), []string{"A"}) })
	sim.press("Backspace")
	sim.waitFor("overview restored", func() bool { return slices.Equal(sim.overlay.lastHintLabels(), initial) })
	sim.typeLabel("E")
	sim.waitFor("repeat discovery", func() bool { return slices.Equal(sim.overlay.lastHintLabels(), []string{"A"}) })
	sim.typeLabel("A")
	sim.waitFor("click", func() bool { return len(sim.ax.recordedClicks()) == 1 })
	if got := sim.ax.recordedClicks()[0].point; got != added.Center() {
		t.Fatalf("clicked %v", got)
	}
}
