// Package spelling finds the names that are nearest to one that nobody knows.
package spelling

// Closest gives the names nearest to name: those at the smallest edit distance (Distance, RG1.4), where
// swapping two neighbour letters counts as one edit. An unknown name is refused with these (C28, C43).
func Closest(name string, names []string) []string {
	best, out := -1, []string(nil)
	for _, n := range names {
		d := Distance(name, n)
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
	if len(near) == 0 || Distance(name, near[0]) > max(1, len([]rune(name))/4) {
		return nil
	}
	return near
}

// Distance is the optimal string alignment distance of a and b: the edits that turn a into b, where one edit adds,
// removes or changes a letter, or swaps two neighbour letters.
func Distance(a, b string) int {
	x, y := []rune(a), []rune(b)
	d := make([][]int, len(x)+1)
	for i := range d {
		d[i] = make([]int, len(y)+1)
		d[i][0] = i
	}
	for j := range d[0] {
		d[0][j] = j
	}
	for i := 1; i <= len(x); i++ {
		for j := 1; j <= len(y); j++ {
			cost := 1
			if x[i-1] == y[j-1] {
				cost = 0
			}
			d[i][j] = min(d[i-1][j]+1, d[i][j-1]+1, d[i-1][j-1]+cost)
			if i > 1 && j > 1 && x[i-1] == y[j-2] && x[i-2] == y[j-1] {
				d[i][j] = min(d[i][j], d[i-2][j-2]+1)
			}
		}
	}
	return d[len(x)][len(y)]
}
