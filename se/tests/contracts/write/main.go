// Command write writes the page of the contracts, ch6/i2/contracts.md, and the table of the contract test cases (AT1.4),
// se/tests/contracts/cases.yaml, from the contracts that SE runs. Run it in se/: go run ./tests/contracts/write. It keeps
// each written case whose text is the same, puts a changed case back to pending, and removes the cases that are gone
// (AT1.2's rules). It ends with 1 on a new error of the contracts. With -view it writes only the concrete view of the
// contracts, to standard output.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/tests/contracts"
)

func main() {
	view := flag.Bool("view", false, "write the concrete view of the contracts as JSON to standard output, and no file")
	flag.Parse()
	disk := files.Real{Root: ".."} // the repository, from se/
	if err := run(disk, *view); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(disk files.Real, view bool) error {
	s, err := contracts.Load(disk)
	if err != nil {
		return err
	}
	if view {
		b, err := contracts.View(s)
		if err == nil {
			_, err = os.Stdout.Write(b)
		}
		return err
	}
	read := func(p string) ([]byte, error) {
		b, err := disk.Read(p)
		if errors.Is(err, sio.ErrNotFound) {
			return nil, nil
		}
		return b, err
	}
	old, err := read(contracts.TablePath)
	if err != nil {
		return err
	}
	list, err := read(contracts.KnownPath)
	if err != nil {
		return err
	}
	cs := contracts.Generate(s)
	table, err := contracts.Table(cs, old)
	if err != nil && len(old) > 0 { // a join of two branches keeps the lines of both, and no table reads that
		fmt.Printf("%s: written from nothing, for it cannot be read: %v\n", contracts.TablePath, err)
		table, err = contracts.Table(cs, nil)
	}
	if err != nil {
		return err
	}
	faults, known := contracts.Check(s), contracts.Known(list)
	fresh, gone := contracts.Sort(faults, known)
	if len(gone) > 0 {
		var left strings.Builder
		for l := range strings.Lines(string(list)) {
			if !slices.Contains(gone, strings.TrimSpace(l)) {
				left.WriteString(l)
			}
		}
		if err := disk.Write(contracts.KnownPath, []byte(left.String()), ""); err != nil {
			return err
		}
		fmt.Printf("%s: %d errors are gone and left the list\n", contracts.KnownPath, len(gone))
	}
	if err := disk.Write(contracts.TablePath, table, ""); err != nil {
		return err
	}
	if err := disk.Write(contracts.ContractsMD, []byte(contracts.Page(s, cs, faults, known)), ""); err != nil {
		return err
	}
	n := 0
	for _, c := range cs {
		if !c.Always {
			n++
		}
	}
	fmt.Printf("%s and %s: %d contract cases\n", contracts.ContractsMD, contracts.TablePath, n)
	told, broken, err := released(vcs.At(disk.Root), s)
	if err != nil {
		return err
	}
	fmt.Println("the released contracts: " + told)
	if fresh = append(fresh, broken...); len(fresh) > 0 {
		return fmt.Errorf("%d new errors in the contracts:\n- %s", len(fresh), strings.Join(fresh, "\n- "))
	}
	return nil
}

// released compares s with the contracts of the newest tag contracts/v*.
func released(git *vcs.Real, s contracts.Source) (told string, broken []string, err error) {
	defer git.Close()
	tags, err := git.Tags()
	if err != nil {
		return "", nil, err
	}
	newest := ""
	for _, t := range tags {
		if strings.HasPrefix(t.Name, "contracts/v") && (newest == "" || slices.Compare(numbers(t.Name), numbers(newest)) > 0) {
			newest = t.Name
		}
	}
	if newest == "" {
		return "there are none", nil, nil
	}
	paths, err := git.Files(newest)
	if err != nil {
		return "", nil, err
	}
	old, err := contracts.Load(at{git, newest, paths})
	if err != nil {
		return "", nil, fmt.Errorf("the contracts of %s: %w", newest, err)
	}
	broken, err = contracts.Keeps(old, s)
	return "compared with " + newest, broken, err
}

// numbers gives the numbers of a version: contracts/v1.10 is newer than contracts/v1.9.
func numbers(tag string) (out []int) {
	for _, f := range strings.FieldsFunc(tag, func(r rune) bool { return r < '0' || r > '9' }) {
		n := 0
		for _, r := range f {
			n = n*10 + int(r-'0')
		}
		out = append(out, n)
	}
	return out
}

// at reads the files of one revision.
type at struct {
	git   *vcs.Real
	ref   string
	paths []string
}

func (a at) Read(p string) ([]byte, error) { return a.git.Show(a.ref, p) }

func (a at) List(dir string) ([]string, error) {
	var out []string
	for _, p := range a.paths {
		if rest, ok := strings.CutPrefix(p, dir+"/"); ok {
			name, _, _ := strings.Cut(rest, "/")
			if !slices.Contains(out, name) {
				out = append(out, name)
			}
		}
	}
	return out, nil
}
