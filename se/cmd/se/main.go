// Command se is SE's one binary. Chapter 7: a stand-in. Every command answers "not implemented" with exit
// code 3, so every test is red for the right reason before the build (7.4). Chapter 8 replaces it, element by element.
package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	fmt.Fprintln(os.Stderr, "se: not implemented:", strings.Join(os.Args[1:], " "))
	os.Exit(3)
}
