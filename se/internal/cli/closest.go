package cli

import "se/internal/registry"

// Closest gives the names nearest to name: those at the smallest edit distance, where swapping two neighbour
// letters counts as one edit. An unknown name is refused with these (C28, C43).
func Closest(name string, names []string) []string {
	best, out := -1, []string(nil)
	for _, n := range names {
		d := distance(name, n)
		switch {
		case best < 0 || d < best:
			best, out = d, []string{n}
		case d == best:
			out = append(out, n)
		}
	}
	return out
}

// Near gives the closest names (Closest) only when they are close: at most a quarter of the letters of name
// differ, and at least one may. Else none: a far name is no help to the user.
func Near(name string, names []string) []string {
	near := Closest(name, names)
	if len(near) == 0 || distance(name, near[0]) > max(1, len([]rune(name))/4) {
		return nil
	}
	return near
}

// distance is the edit distance of registry.Distance (RG1.4 moved it there).
func distance(a, b string) int { return registry.Distance(a, b) }
