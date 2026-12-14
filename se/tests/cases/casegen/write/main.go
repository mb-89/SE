// Command write writes the generated case tables (AT1.2) in se/tests/cases/i2 from the story usage blocks and
// ch6/i2/integration.yaml. Run it in se/: go run ./tests/cases/casegen/write. It keeps each written case whose line
// is the same, puts a changed line back to pending, and removes the cases and tables whose line is gone.
package main

import (
	"fmt"
	"os"
	"strings"

	"se/internal/io/files"
	"se/tests/cases/casegen"
)

func main() {
	disk := files.Real{Root: ".."} // the repository, from se/
	tables, gone, rep, err := casegen.Tables(disk)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	for p, b := range tables {
		if err := disk.Write(p, b, ""); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	for _, p := range gone {
		if err := disk.Remove(p, ""); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	fmt.Printf("%d tables: %d cases written and kept, %d pending\n", len(tables), len(rep.Kept), len(rep.Pending))
	for _, x := range []struct {
		what string
		ids  []string
	}{{"back to pending (the line changed)", rep.Reset}, {"removed (the line is gone)", rep.Removed}, {"tables removed", gone}} {
		if len(x.ids) > 0 {
			fmt.Printf("%s: %s\n", x.what, strings.Join(x.ids, " "))
		}
	}
}
