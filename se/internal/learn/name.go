package learn

import (
	"strconv"
)

// ModuleName is the module's own name, the element of its module.yaml (MOD1.8). Its packages open their hub port by it
// and write as it; no other package names it.
const ModuleName = "learn"

// Count gives a number with its word: "1 tool", "3 tools".
func Count(n int, one, more string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + more
}
