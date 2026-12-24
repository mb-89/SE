package learn

import (
	"cmp"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	sio "se/internal/io"
	"se/internal/keep"
)

const (
	raidFolder = "raid" // the RAID register (C09): each entry is a file, from the template se-std/item/raid
	// raidTable is the register of an older SE, a table with the format raidFormat. SE reads it no more, and says so.
	raidTable, raidFormat = "docs/raid.md", "format: raid/1"
	// highImpact: a risk of this impact or more needs a tripwire (C09 error 1) and is a high risk for a release.
	highImpact = 4
)

// entry is one entry of the register. Closed: it cannot come true any more.
type entry struct {
	ID, Type, Probability, Impact, Tripwire, Check, State string

	Text   string `yaml:"-"`
	Closed bool   `yaml:"-"`
}

// entryName is the name of a file that is an entry: R1, DEC14.
var entryName = regexp.MustCompile(`^[A-Z]+-?[0-9]+$`)

// loadRaid reads the register from f; no folder: no entries. A file with another name, such as README.md, is none.
func loadRaid(f sio.Files) ([]entry, error) {
	if b, err := f.Read(raidTable); err == nil && strings.Contains(string(b), raidFormat) { // no risk is left out in silence
		return nil, errors.New(raidTable + " is the table of an older SE, which is read no more: write each open entry into a file of its own, such as " +
			raidFolder + "/R1.md, by the template se-std/item/raid, and delete the table")
	}
	names, err := f.List(raidFolder)
	if errors.Is(err, sio.ErrNotFound) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	var out []entry
	for _, name := range names {
		id, ok := strings.CutSuffix(name, ".md")
		if !ok {
			continue
		}
		p := raidFolder + "/" + name
		b, err := f.Read(p)
		if err != nil {
			return nil, err
		}
		c, ok := keep.Cut(b)
		if !ok {
			if entryName.MatchString(id) { // it would count as no risk
				return nil, errors.New(p + " has no front matter; write its type and its state there, as the template se-std/item/raid has them")
			}
			continue
		}
		var e entry
		if err := yaml.Unmarshal([]byte(c.Head), &e); err != nil {
			return nil, fmt.Errorf("%s: %w", p, err)
		}
		e.ID = cmp.Or(e.ID, id)
		text, _, _ := strings.Cut(strings.TrimSpace(keep.LF(c.Body)), "\n\n")
		e.Text = strings.Join(strings.Fields(text), " ")
		e.Closed = e.State != "" && e.State != "open" && e.State != "accepted"
		out = append(out, e)
	}
	return out, nil
}

// HighRisks gives the open high risks of the RAID register (C09) for the release report (E8): each risk with
// impact 4 or more that is not closed, as "R3 <entry> (P2 I4; tripwire: <sign>)". No register: none.
func HighRisks(f sio.Files) ([]string, error) {
	entries, err := loadRaid(f)
	if err != nil {
		return nil, err
	}
	var high []string
	for _, e := range entries {
		if n, _ := strconv.Atoi(e.Impact); e.Type == "risk" && n >= highImpact && !e.Closed {
			high = append(high, fmt.Sprintf("%s %s (P%s I%s; tripwire: %s)", e.ID, e.Text, e.Probability, e.Impact, e.Tripwire))
		}
	}
	return high, nil
}

// cameTrue runs the check of each open entry of the register through sh (C09 use 1): exit 0 means the condition
// came true, "R1 <entry>" (F22). A check that cannot run is an error that names the entry.
func cameTrue(x sio.IO, entries []entry) (out []string, err error) {
	for _, e := range entries {
		if e.Check == "" || e.Closed {
			continue
		}
		res, no := x.Programs.Run("sh", []string{"-c", e.Check}, "")
		if no != nil {
			err = errors.Join(err, fmt.Errorf("%s: %w", e.ID, no))
		} else if res.Exit == 0 {
			out = append(out, e.ID+" "+e.Text)
		}
	}
	return out, err
}
