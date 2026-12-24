package land

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// The compiler keeps a function with no ender from ending the command. So a halt is always below answered, as long as answered alone makes an ender.
func TestOnlyAnsweredMakesAnEnder(t *testing.T) {
	made := regexp.MustCompile(`\bender\{|\bnew\(ender\)|\bpanic\(|\bvar .*\bender\b|^\s*\w*\s*\[?\]?\*?ender\b`)
	files, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if strings.HasSuffix(f.Name(), "_test.go") || !strings.HasSuffix(f.Name(), ".go") {
			continue
		}
		b, err := os.ReadFile(f.Name())
		if err != nil {
			t.Fatal(err)
		}
		for i, l := range strings.Split(string(b), "\n") {
			known := l == "type ender struct{}" || f.Name() == "halt.go" && (l == "	return do(ender{})" || strings.Contains(l, "panic("))
			if code, _, _ := strings.Cut(l, "//"); made.MatchString(code) && !known {
				t.Errorf("%s:%d makes an ender or a panic of its own: %s", f.Name(), i+1, l)
			}
		}
	}
}
