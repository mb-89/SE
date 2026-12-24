// Command fake is the harness stand-in (7.2). Copied as `claude` or `copilot` onto PATH, it records each call
// (arguments and standard input) in .fake/<name>.log in the working directory and exits 0. It answers `--version`
// without a record: with a file <name>.version next to it, with that text (the setup step {"fake": {"name",
// "version"}}). With a file <name>.target next to it, the copy stands in for a real program: it runs the program that
// the file names, with its own arguments, streams and environment, and ends with its exit code. A link would do the
// same, and a normal user on Windows cannot make one (test.link).
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	if b, ok := beside(".target"); ok { // first: also a version question is the real program's
		os.Exit(run(strings.TrimSpace(string(b))))
	}
	name := filepath.Base(os.Args[0])
	if len(os.Args) == 2 && os.Args[1] == "--version" {
		if b, ok := beside(".version"); ok {
			fmt.Println(strings.TrimSpace(string(b)))
		}
		return
	}
	in := ""
	if st, err := os.Stdin.Stat(); err == nil && st.Mode()&os.ModeCharDevice == 0 {
		b, _ := io.ReadAll(os.Stdin)
		in = string(b)
	}
	_ = os.MkdirAll(".fake", 0o755)
	f, err := os.OpenFile(filepath.Join(".fake", strings.TrimSuffix(name, ".exe")+".log"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		os.Exit(1)
	}
	defer f.Close()
	fmt.Fprintf(f, "%s\t%s\n", strings.Join(os.Args[1:], " "), strings.ReplaceAll(in, "\n", "\\n"))
}

// beside reads the file <name><ending> next to this program; false for none.
func beside(ending string) ([]byte, bool) {
	exe, err := os.Executable()
	if err != nil {
		return nil, false
	}
	b, err := os.ReadFile(strings.TrimSuffix(exe, ".exe") + ending)
	return b, err == nil
}

// run runs the program p in place of this one, and gives its exit code.
func run(p string) int {
	c := exec.Command(p, os.Args[1:]...)
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	err := c.Run()
	var x *exec.ExitError
	switch {
	case errors.As(err, &x):
		return x.ExitCode()
	case err != nil:
		fmt.Fprintln(os.Stderr, "stand-in for "+p+":", err)
		return 1
	}
	return 0
}
