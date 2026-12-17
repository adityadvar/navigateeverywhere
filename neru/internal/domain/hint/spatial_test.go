package hint

import (
	"image"
	"strings"
	"testing"

	"github.com/y3owk1n/neru/internal/domain/element"
)

func spatialTarget(t *testing.T, x, y int) *Interface {
	t.Helper()
	e, err := element.NewElement("target", image.Rect(x-1, y-1, x+1, y+1), element.RoleButton)
	if err != nil {
		t.Fatal(err)
	}
	h, err := NewHint("OLD", e, e.Center())
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func TestSpatialLabels(t *testing.T) {
	screen := image.Rect(-900, -300, 0, 300)
	var input []*Interface
	for _, y := range []int{-300, -100, 100} {
		for _, x := range []int{-900, -600, -300} {
			input = append(input, spatialTarget(t, x, y))
		}
	}
	input = append(input, spatialTarget(t, 0, 0))
	got, err := SpatialLabels(input, screen, "as")
	if err != nil || len(got) != 9 {
		t.Fatalf("count %d error %v", len(got), err)
	}
	for i, h := range got {
		if h.Label() != string("QWEASDZXC"[i])+"A" || input[i].Label() != "OLD" || h.Element() != input[i].Element() {
			t.Fatalf("region %d got %s", i, h.Label())
		}
	}
}

func TestSpatialLabels_Dense(t *testing.T) {
	var input []*Interface
	for i := range 250 {
		input = append(input, spatialTarget(t, i, 1))
	}
	got, err := SpatialLabels(input, image.Rect(0, 0, 900, 600), "asdfjklghrueiwoqtyvpbnmczx")
	if err != nil || len(got) != len(input) {
		t.Fatalf("count %d error %v", len(got), err)
	}
	for i, h := range got {
		if !strings.HasPrefix(h.Label(), "Q") {
			t.Fatal(h.Label())
		}
		for j, other := range got {
			if i != j && strings.HasPrefix(other.Label(), h.Label()) {
				t.Fatalf("ambiguous labels %s and %s", h.Label(), other.Label())
			}
		}
	}
}

func TestSpatialExpansionDenseAndStale(t *testing.T) {
	screen := image.Rect(0, 0, 900, 600)
	original, _ := SpatialLabels([]*Interface{spatialTarget(t, 30, 30), spatialTarget(t, 60, 60)}, screen, "as")
	base := NewCollection(original)
	fresh := spatialTarget(t, 90, 90)
	expanded := ExpandRegion(base, []*Interface{original[0], fresh, fresh, spatialTarget(t, 500, 90)}, screen, "Q", "as")
	if expanded == nil || len(expanded.All()) != 3 || expanded.FindByLabel("QA") != original[0] || expanded.FindByLabel("QS") != original[1] || expanded.FindByLabel("Q1A") == nil {
		t.Fatal("incorrect expansion")
	}
	m := NewManager(nil, nil)
	_ = m.SetHints(base)
	_, _, _, _ = m.HandleInput("q")
	rev := m.revision
	_ = m.HandleBackspace()
	_, _, _, _ = m.HandleInput("q")
	_ = m.ApplyRegion("Q", rev, expanded)
	if len(m.FilteredHints()) != 2 {
		t.Fatal("stale results applied")
	}
	_ = m.ApplyRegion("Q", m.revision, expanded)
	_, _, _, _ = m.HandleInput("1")
	got, exact, _, _ := m.HandleInput("a")
	if !exact || got.Element() != fresh.Element() {
		t.Fatal("overflow label did not match")
	}
}

func TestSpatialEmptyRegionRetry(t *testing.T) {
	m := NewManager(nil, nil)
	_ = m.SetHints(NewCollection(nil))
	m.SetExitOnUnmatched(true)
	var scanned string
	m.OnRegion = func(prefix string, _ *Collection, _ uint64) bool { scanned += prefix; return true }
	for _, key := range "QWEASDZXC" {
		_, _, unmatched, err := m.HandleInput(strings.ToLower(string(key)))
		if err != nil || unmatched || m.CurrentInput() != string(key) {
			t.Fatalf("region %c rejected", key)
		}
		_ = m.ApplyRegion(string(key), m.revision, nil)
		if m.CurrentInput() != "" {
			t.Fatal("empty scan left prefix active")
		}
	}
	if scanned != "QWEASDZXC" {
		t.Fatal(scanned)
	}
	_, _, unmatched, _ := m.HandleInput("b")
	if !unmatched {
		t.Fatal("non-region key intercepted")
	}
}
