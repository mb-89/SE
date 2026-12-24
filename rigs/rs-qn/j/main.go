package main

import (
	"fmt"
	"strings"
	"unicode"
)

func Join(words []string) string {
	out := make([]string, len(words))
	for i, w := range words {
		out[i] = w
		if w == "" || strings.ContainsAny(w, "\"'") || strings.ContainsFunc(w, unicode.IsSpace) {
			out[i] = `"` + strings.ReplaceAll(w, `"`, `"'"'"`) + `"`
		}
	}
	return strings.Join(out, " ")
}

func main() {
	for _, w := range []string{"$T", "$(cat want.txt)", "$HOME/x", "TestA|TestB", "-count=$N", "~/cpu.out"} {
		fmt.Println("base: se test a -- " + Join([]string{"-run", w}))
	}
}
