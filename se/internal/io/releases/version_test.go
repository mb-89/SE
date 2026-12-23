package releases

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// F4.d: the number of this SE stands in the file VERSION and in no other file of se/, so a new version changes one file. A
// test that needs the number takes This, and a table of cases {version}.
func TestTheVersionStandsOnce(t *testing.T) {
	b, err := os.ReadFile("VERSION")
	if err != nil || strings.TrimSpace(string(b)) != This() || !regexp.MustCompile(`^\d+\.\d+\.\d+$`).MatchString(This()) {
		t.Fatalf("VERSION holds %q, This is %q: %v", b, This(), err)
	}
	number := regexp.MustCompile(`(^|[^\w.])` + regexp.QuoteMeta(This()) + `($|[^\w.-]|\.\D|\.$)`)
	if !number.MatchString("SE "+This()+".") || number.MatchString("v"+This()) || number.MatchString("1"+This()) || number.MatchString(This()+"-dev") {
		t.Fatal("the look for the number is wrong")
	}
	top := filepath.Join("..", "..", "..")
	err = filepath.WalkDir(top, func(p string, d fs.DirEntry, err error) error {
		rel, _ := filepath.Rel(top, p)
		rel = filepath.ToSlash(rel)
		switch {
		case err != nil:
			return err
		case d.IsDir():
			if strings.HasPrefix(d.Name(), ".") && rel != "." || d.Name() == "node_modules" {
				return fs.SkipDir
			}
			return nil
		// The versions of others: Go's modules, and PowerShell
		case slices.Contains([]string{"go.mod", "go.sum", "internal/io/releases/VERSION", "internal/msg/kit/fixtures/item/an-update-is-out.yaml"}, rel),
			strings.HasPrefix(rel, "internal/process/guards/shell/"), !d.Type().IsRegular():
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil || bytes.IndexByte(b, 0) >= 0 { // a program or a picture
			return err
		}
		if at := number.FindIndex(b); at != nil {
			t.Errorf("se/%s:%d repeats the number of SE, %s: take releases.This(), {version} in a table of cases, or a made-up number",
				rel, 1+bytes.Count(b[:at[0]], []byte("\n")), This())
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
