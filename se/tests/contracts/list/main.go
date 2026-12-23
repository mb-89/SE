// Command list prints the contract test cases of each instance (AT1.4), from the contracts of the modules. Run it in se/:
// go run ./tests/contracts/list. ch6/i2/verify65.py reads it.
package main

import (
	"fmt"
	"os"

	"se/internal/io/files"
	"se/tests/contracts"
)

func main() {
	s, err := contracts.Load(files.Real{Root: ".."}) // the repository, from se/
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(contracts.Markdown(s, contracts.Generate(s)))
}
