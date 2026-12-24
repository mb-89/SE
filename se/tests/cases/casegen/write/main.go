// Command write writes the generated case tables (AT1.2) in se/tests/cases/i2 from the story usage blocks and
// ch6/i2/integration.yaml. Run it in se/: go run ./tests/cases/casegen/write. It keeps each written case whose line
// is the same, and removes the cases whose line changed or is gone. With the id of a pending case it prints that case.
package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"go.yaml.in/yaml/v3"

	sio "se/internal/io"
	"se/internal/io/files/ondisk"
	"se/tests/cases/casegen"
)

func main() {
	disk := ondisk.Real{Root: ".."} // the repository, from se/
	tables, gone, rep, err := casegen.Tables(disk)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if len(os.Args) > 1 {
		os.Exit(show(tables, os.Args[1]))
	}
	all := len(tables)
	if tables, gone, err = casegen.OnDisk(tables, gone); err != nil {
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
		if err := disk.Remove(p, ""); err != nil && !errors.Is(err, sio.ErrNotFound) {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	fmt.Printf("%d tables: %d cases written and kept, %d pending\n", all, len(rep.Kept), len(rep.Pending))
	for _, x := range []struct {
		what string
		ids  []string
	}{{"back to pending (the line changed)", rep.Reset}, {"removed (the line is gone)", rep.Removed}, {"tables removed", gone}} {
		if len(x.ids) > 0 {
			fmt.Printf("%s: %s\n", x.what, strings.Join(x.ids, " "))
		}
	}
}

// show prints the case id of the tables, and gives the exit code.
func show(tables map[string][]byte, id string) int {
	for p, b := range tables {
		var cs []yaml.Node
		if err := yaml.Unmarshal(b, &cs); err != nil {
			fmt.Fprintln(os.Stderr, p, err)
			return 1
		}
		for i := range cs {
			var c struct{ ID string }
			if cs[i].Decode(&c) == nil && c.ID == id {
				out, _ := yaml.Marshal([]*yaml.Node{&cs[i]}) // a node that was read always has a YAML
				fmt.Printf("# %s\n%s", p, out)
				return 0
			}
		}
	}
	fmt.Fprintln(os.Stderr, "no case", id)
	return 1
}
