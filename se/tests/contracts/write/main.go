// Command write writes the table of the contract test cases (AT1.4), se/tests/contracts/cases.json, from
// ch6/i2/contracts. Run it in se/: go run ./tests/contracts/write. It keeps each written case whose text is the
// same, puts a changed case back to pending, and removes the cases that are gone (AT1.2's rules).
package main

import (
	"errors"
	"fmt"
	"os"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/tests/contracts"
)

func main() {
	disk := files.Real{Root: ".."} // the repository, from se/
	if err := run(disk); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(disk files.Real) error {
	s, err := contracts.Load(disk)
	if err != nil {
		return err
	}
	old, err := disk.Read(contracts.TablePath)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return err
	}
	cs := contracts.Generate(s)
	b, err := contracts.Table(cs, old)
	if err != nil && len(old) > 0 { // a join of two branches keeps the lines of both, and no table reads that
		fmt.Printf("%s: written from nothing, for it cannot be read: %v\n", contracts.TablePath, err)
		b, err = contracts.Table(cs, nil)
	}
	if err != nil {
		return err
	}
	if err := disk.Write(contracts.TablePath, b, ""); err != nil {
		return err
	}
	n := 0
	for _, c := range cs {
		if !c.Always {
			n++
		}
	}
	fmt.Printf("%s: %d contract cases\n", contracts.TablePath, n)
	for _, c := range contracts.Relies(s) {
		fmt.Println(c.Unmet)
	}
	return nil
}
