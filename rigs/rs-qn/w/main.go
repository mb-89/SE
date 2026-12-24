package main

import (
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"strings"
	"unicode"
)

func Word(s string) string {
	usual := func(r rune) bool {
		return unicode.IsLetter(r) || unicode.IsDigit(r) || strings.ContainsRune("-_./:=+@", r)
	}
	if s != "" && s[0] != '@' && s[0] != '=' && !strings.ContainsFunc(s, func(r rune) bool { return !usual(r) }) {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func PathWord(p string) string {
	if strings.HasPrefix(p, "-") {
		p = "./" + p
	}
	return Word(p)
}

// makes a script of printf lines and compares what bash gives
func main() {
	a := []rune(" '\"$`;\n\t~-*?[]{}()<>|&!#%@=:+,./\\^aé単²٣\u0301’“\r\x01")
	var sh, want strings.Builder
	n := 0
	for i := 0; i < 40000; i++ {
		s := ""
		for j := rand.Intn(7); j > 0; j-- {
			s += string(a[rand.Intn(len(a))])
		}
		p := s
		if strings.HasPrefix(p, "-") {
			p = "./" + p
		}
		sh.WriteString("printf '%s\\0' x " + Word(s) + " y " + PathWord(s) + "\n")
		want.WriteString("x\x00" + s + "\x00y\x00" + p + "\x00")
		n++
	}
	_ = os.WriteFile("names.sh", []byte(sh.String()), 0o600)
	d, _ := os.MkdirTemp(".", "e")
	for _, f := range []string{"a", "aa", "é"} {
		_ = os.WriteFile(d+"/"+f, nil, 0o600)
	}
	c := exec.Command("bash", "../names.sh")
	c.Dir = d
	out, err := c.Output()
	_ = os.RemoveAll(d)
	_ = os.Remove("names.sh")
	fmt.Println("names", n, "same", string(out) == want.String(), err)
}
