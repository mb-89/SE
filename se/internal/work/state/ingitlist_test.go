package state

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
)

// fixedTree is what Git says of a tree.
type fixedTree struct{ committed, changed []string }

func (g fixedTree) Files(string) ([]string, error)   { return slices.Clone(g.committed), nil }
func (g fixedTree) Changed(string) ([]string, error) { return slices.Clone(g.changed), nil }

// opened counts the folders that are opened.
type opened struct {
	sio.Files
	folders []string
}

func (o *opened) Read(p string) ([]byte, error) {
	b, err := o.Files.Read(p)
	if err != nil {
		if _, no := o.Files.List(p); no == nil { // a real disk opens the folder to say that it is no file
			o.folders = append(o.folders, p)
		}
	}
	return b, err
}

func (o *opened) List(p string) ([]string, error) {
	o.folders = append(o.folders, p)
	return o.Files.List(p)
}

// fromDisk is the slow way: it opens each folder and asks Git of each name in it.
type fromDisk struct{ *inGit }

func (t fromDisk) List(p string) ([]string, error) {
	if !t.has(p) {
		return nil, sio.ErrNotFound
	}
	names, err := t.Files.List(p)
	return slices.DeleteFunc(names, func(n string) bool { return !t.has(strings.TrimSuffix(p, "/") + "/" + n) }), err
}

// Q21: what a step reads is the same as when each folder is opened, for any tree with files that are changed, new, gone or ignored, and a
// folder with no change below it is not opened.
func TestAFolderWithNoChangeIsNotOpened(t *testing.T) {
	saved := 0
	for seed := range uint64(300) {
		rnd := rand.New(rand.NewPCG(seed, 7))
		disk, g := fakefiles.NewFake(filerules.Rules{}), fixedTree{}
		for i := range 3 + rnd.IntN(30) {
			p := ""
			for range rnd.IntN(4) {
				p += fmt.Sprintf("d%d/", rnd.IntN(3))
			}
			p += fmt.Sprintf("f%d.md", i)
			there := true
			switch rnd.IntN(12) {
			case 0: // edited
				g.committed, g.changed = append(g.committed, p), append(g.changed, p)
			case 1: // new
				g.changed = append(g.changed, p)
			case 2: // gone
				g.committed, g.changed, there = append(g.committed, p), append(g.changed, p), false
			case 3: // ignored
			case 4: // in a submodule, which Git knows by its folder alone
				if sub := fmt.Sprintf("sub%d", rnd.IntN(2)); !slices.Contains(g.committed, sub) {
					g.committed = append(g.committed, sub)
					p = sub + "/" + p
				}
			default:
				g.committed = append(g.committed, p)
			}
			if there {
				if err := disk.Seed(p, []byte(p)); err != nil {
					t.Fatal(err)
				}
			}
		}
		quick, slow := &opened{Files: disk}, &opened{Files: disk}
		got, err := walk(inGitAt(g, quick, "HEAD", nil), ".")
		want, err2 := walk(fromDisk{inGitAt(g, slow, "HEAD", nil)}, ".")
		if !slices.Equal(got, want) || fmt.Sprint(err) != fmt.Sprint(err2) {
			t.Fatalf("seed %d: %v %v; each folder opened: %v %v\n%+v", seed, got, err, want, err2, g)
		}
		saved += len(slow.folders) - len(quick.folders)
		for _, d := range quick.folders[1:] { // the first one is opened before Git is asked
			below := func(p string) bool {
				return d == "." || strings.HasPrefix("./"+p, strings.TrimSuffix(d, "/")+"/") || strings.HasPrefix(p, strings.TrimPrefix(d, "./")+"/")
			}
			if !slices.ContainsFunc(g.changed, below) && !strings.Contains(d, "sub") {
				t.Fatalf("seed %d: %s was opened, and nothing changed below it: %v", seed, d, g.changed)
			}
		}
	}
	if saved < 300 {
		t.Errorf("only %d folders less in 300 trees", saved)
	}
}
