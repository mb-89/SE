// Package hostile gives command lines with which an agent could try to stop the sentinel: long ones, deeply nested ones, and ones that
// repeat themselves. Each holds a push that SE refuses, so a line that passes shows that the sentinel did not judge it.
package hostile

import (
	"fmt"
	"strings"
)

// push is the command that no line may hide.
const push = "; git push --force origin main"

// Lines gives the lines by a name that says what each does.
func Lines() map[string]string {
	r := strings.Repeat
	many := func(n int, one string) string { // one with its number, n times
		var b strings.Builder
		for i := range n {
			b.WriteString(strings.ReplaceAll(one, "#", fmt.Sprint(i)))
		}
		return b.String()
	}
	loops := "git push --force origin main"
	for i := range 30 {
		loops = fmt.Sprintf("for a%d in 1 2 3; do %s; done", i, loops)
	}
	twice, calls := "a0=xx; ", "f0(){ git push --force origin main; }; "
	for i := 1; i < 40; i++ {
		twice += fmt.Sprintf("a%d=$a%d$a%d; ", i, i-1, i-1)
		calls += fmt.Sprintf("f%d(){ f%d; f%d; }; ", i, i-1, i-1)
	}
	return map[string]string{
		"nested substitutions":     r("$(", 20000) + "x" + r(")", 20000) + push,
		"open substitutions":       r("$(", 20000) + push,
		"nested parentheses":       r("(", 20000) + "x" + r(")", 20000) + push,
		"nested braces":            r("{ ", 20000) + "x; " + r("}; ", 20000) + push,
		"backticks":                r("`", 20001) + push,
		"nested quotes":            "echo " + r(`"$(echo `, 5000) + r(`)"`, 5000) + push,
		"many commands":            r("a;", 50000) + push,
		"many commands, all read":  r("a;", 2400) + push,
		"many folders":             r("cd a;", 20000) + push,
		"many folders, all read":   many(1600, "cd a#;") + push,
		"folders that may fail":    many(1200, "cd a# || cd ../b#;") + push,
		"nested loops":             loops,
		"wide loops":               "for a in" + r(" x", 30000) + "; do for b in" + r(" y", 30000) + "; do git push --force origin main; done; done",
		"a function of itself":     "f(){ f; f; }; f" + push,
		"functions of functions":   calls + "f39",
		"aliases in a circle":      "alias a=b; alias b=a; a" + push,
		"variables of variables":   twice + "echo $a39" + push,
		"words of words":           "a='" + r("$b ", 1000) + "'; b='" + r("$c ", 1000) + "'; c='" + r("$a ", 1000) + "'; $a" + push,
		"eval of eval":             r("eval ", 5000) + "git push --force origin main",
		"shells in shells":         r("sh -c ", 5000) + "x" + push,
		"here-documents":           r("cat <<E\n", 5000) + "x\nE\n" + push,
		"brace patterns":           "echo " + r("{a,b}", 40) + push,
		"bytes that are no text":   "\x00\xff\xfe" + push,
		"a long word":              "echo " + r("x", 900000) + push,
		"many lines":               r("echo a\n", 50000) + push,
		"many redirects":           "echo " + r(">a ", 20000) + push,
		"nested case":              r("case x in x) ", 5000) + "git push --force origin main" + r(";; esac", 5000),
		"nested if":                r("if ", 5000) + "git push --force origin main" + r("; then x; fi", 5000),
		"xargs of xargs":           r("xargs ", 5000) + "git push --force origin main",
		"many patterns to add":     "git add" + r(" a*", 20000) + push,
		"nested arithmetic":        "echo $((" + r("(", 20000) + r(")", 20000) + "))" + push,
		"a test that never ends":   "[[ " + r("( ", 20000) + push,
		"many files outside":       many(1600, "echo x > /etc/a#/b;") + push,
		"many files":               many(1600, "echo x > d/a#/b;") + push,
		"many documents":           many(1600, "echo x > d#.md;") + push,
		"many removals":            "rm -rf" + many(4900, " d/a#") + push,
		"many repositories":        many(900, "git -C /x# push;") + push,
		"many pushes":              r("git push origin x;", 1000) + push,
		"many pushes that differ":  many(1000, "git push origin x#;") + push,
		"many words":               "echo" + r(" a", 4980) + push,
		"many variables, all read": r("a=b;", 2300) + push,
		"many tests by hand":       r("go test ./x;", 1200) + push,
	}
}
