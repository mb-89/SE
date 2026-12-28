package msg

import "strings"

// WayLines gives how a step is done, one line for each row of its step model, in the order of the board (PS1.3 C3): what
// goes in, the work, what comes out, and why. Every place that tells an agent the way of a step takes them from here.
func WayLines(model map[string][]string) []string {
	var out []string
	for _, row := range []string{"suppliers", "inputs", "process", "outputs", "customers", "enablers", "why", "skip"} {
		if ls := model[row]; len(ls) > 0 {
			out = append(out, row+": "+strings.Join(ls, "; "))
		}
	}
	return out
}
