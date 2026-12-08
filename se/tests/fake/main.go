// Command fake is the harness stand-in (7.2). Copied as `claude` or `copilot` onto PATH, it records each call
// (arguments and standard input) in .fake/<name>.log in the working directory and exits 0.
package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	name := filepath.Base(os.Args[0])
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
