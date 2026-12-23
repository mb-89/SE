package runner

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"se/internal/io/releases"
)

// Reader reads the case tables; files.Real fits it (AT1.1 A6).
type Reader interface {
	List(dir string) ([]string, error)
	Read(path string) ([]byte, error)
}

// Filled gives the text of a table with the number of this SE for each {version}: no table repeats the number.
func Filled(table []byte) []byte {
	return bytes.ReplaceAll(table, []byte("{version}"), []byte(releases.This()))
}

// Load reads the cases of the tables (*.json) in dir that the mode runs, sorted by id: status ready or judged.
// Any other status is an error (R2: no case needs a person), as is a table that does not read.
func Load(r Reader, dir string, m Mode) ([]Case, []error) {
	names, err := r.List(dir)
	if err != nil {
		return nil, []error{err}
	}
	var all []Case
	var errs []error
	for _, n := range names {
		if !strings.HasSuffix(n, ".json") || (len(m.Cases) > 0 && !m.Cases[strings.TrimSuffix(n, ".json")]) {
			continue
		}
		b, err := r.Read(dir + "/" + n)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		var cs []Case
		if err := json.Unmarshal(Filled(b), &cs); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", n, err))
			continue
		}
		for _, c := range cs {
			if c.Status != "ready" && c.Status != "judged" {
				errs = append(errs, fmt.Errorf("%s: status %q: a case is ready or judged", c.ID, c.Status))
				continue
			}
			if m.Wave >= 0 && (c.Wave == nil || *c.Wave > m.Wave) {
				continue
			}
			all = append(all, c)
		}
	}
	sort.Slice(all, func(i, j int) bool { return all[i].ID < all[j].ID })
	return all, errs
}
