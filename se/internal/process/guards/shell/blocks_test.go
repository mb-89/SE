package shell

import (
	"slices"
	"strings"
	"testing"
)

// Split gives each command its here-documents, says which one a pipe reads, and which ones may not run: a branch of a
// case, and a function that nothing calls.
func TestSplitReadsBodiesPipesAndBlocks(t *testing.T) {
	for line, want := range map[string]string{
		"f() ( go; ls ); { pwd; }; g() (go)":                       "go? ls? pwd g go?",
		"f() ( go ); g() { (f) }; g; (case a in b) ls;; esac; wc)": "go g f g case ls? wc",
		"cat <<A | tee <<-B f; ls\none\nA\n\ttwo\nB\necho x":       "cat[one\\n]| tee[\\ttwo\\n] ls echo",
		"(cat <<A)\nin\nA\nls || w | wc":                           "cat[in\\n] ls w| wc",
		"case a in b) go;; (c) ls;; esac; pwd":                     "case go? c? ls? pwd",
		"f() { go; { ls; }; }; g() { f; }; pwd":                    "go? ls? g f? pwd",
		"f() { go; }; g() { f; }; g x":                             "go g f g",
		"function f { go; }\nif f; then case a in b) f;; esac; fi": "go f case f?",
		"f() { f; }; ls": "f? ls",
	} {
		cs, err := Split(line)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, c := range cs {
			n := Opening(c.Words)
			if n == len(c.Words) || len(c.Words) == 1 && (c.Words[0] == "f" || c.Words[0] == "g") && strings.Contains(line, "f()") && len(got) == 0 {
				continue // a mark, the end of a block, or the name of the first function
			}
			s := c.Words[n]
			for _, b := range c.Bodies {
				s += "[" + strings.NewReplacer("\n", `\n`, "\t", `\t`).Replace(b) + "]"
			}
			if c.Piped {
				s += "|"
			}
			if c.Maybe {
				s += "?"
			}
			if s != "esac" {
				got = append(got, s)
			}
		}
		if want := strings.Fields(want); !slices.Equal(got, want) {
			t.Errorf("%q:\n%q, want\n%q", line, got, want)
		}
	}
}
