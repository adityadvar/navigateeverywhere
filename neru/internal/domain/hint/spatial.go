package hint

import (
	"image"
	"slices"
	"strings"
)

const regions = "QWEASDZXC"

// SpatialLabels assigns labels once, after clipping and deduplicating targets.
// The display origin can be negative on a secondary monitor.
func SpatialLabels(hints []*Interface, screen image.Rectangle, characters string) ([]*Interface, error) {
	g, err := NewAlphabetGenerator(characters, LabelDirectionNormal)
	if err != nil {
		return nil, err
	}
	var groups [len(regions)][]int
	for i, h := range hints {
		center := h.Element().Center()
		if !center.In(screen) {
			continue
		}
		p := center.Sub(screen.Min)
		region := 3*(3*p.Y/screen.Dy()) + 3*p.X/screen.Dx()
		groups[region] = append(groups[region], i)
	}
	out := make([]*Interface, len(hints))
	for region, indices := range groups {
		suffixes := g.generateLabels(len(indices))
		for j, i := range indices {
			label := regions[region:region+1] + suffixes[j]
			h := *hints[i]
			h.label, h.labelUpper = label, label
			out[i] = &h
		}
	}
	return slices.DeleteFunc(out, func(h *Interface) bool { return h == nil }), nil
}

// RemainingLabels makes display copies. The matching trie keeps the full labels.
func RemainingLabels(hints []*Interface, prefix string) []*Interface {
	if prefix == "" {
		return hints
	}
	out := make([]*Interface, 0, len(hints))
	for _, h := range hints {
		suffix, ok := strings.CutPrefix(h.labelUpper, prefix)
		if !ok || suffix == "" {
			continue
		}
		copyHint := *h
		copyHint.label, copyHint.labelUpper, copyHint.matchedPrefix = suffix, suffix, ""
		out = append(out, &copyHint)
	}
	return out
}

// ExpandRegion preserves the original trie paths. Use spare single keys first,
// then a digit branch when every letter already begins an existing label.
func ExpandRegion(base *Collection, candidates []*Interface, screen image.Rectangle, prefix, alphabet string) *Collection {
	g, err := NewAlphabetGenerator(alphabet, LabelDirectionNormal)
	if err != nil || len(prefix) != 1 || screen.Empty() {
		return nil
	}
	seen := make(map[image.Point]bool)
	for _, h := range base.All() {
		seen[h.Element().Center()] = true
	}
	var extra []*Interface
	for _, h := range candidates {
		center := h.Element().Center()
		if seen[center] || !center.In(screen) {
			continue
		}
		p := center.Sub(screen.Min)
		if regions[3*(3*p.Y/screen.Dy())+3*p.X/screen.Dx()] != prefix[0] {
			continue
		}
		seen[center] = true
		extra = append(extra, h)
	}
	if len(extra) == 0 {
		return nil
	}
	var labels []string
	for _, key := range strings.ToUpper(alphabet) {
		label := prefix + string(key)
		if len(base.FilterByPrefix(label)) == 0 {
			labels = append(labels, label)
		}
		if len(labels) == len(extra) {
			break
		}
	}
	if len(labels) < len(extra) {
		branch := ""
		for _, digit := range "1234567890" {
			if !strings.ContainsRune(alphabet, digit) {
				branch = prefix + string(digit)
				break
			}
		}
		if branch == "" {
			extra = extra[:len(labels)]
		} else {
			for _, suffix := range g.generateLabels(len(extra) - len(labels)) {
				labels = append(labels, branch+suffix)
			}
		}
	}
	merged := slices.Clone(base.All())
	for i, h := range extra {
		item := *h
		item.label, item.labelUpper = labels[i], labels[i]
		merged = append(merged, &item)
	}
	return NewCollection(merged)
}
