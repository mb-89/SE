// Package raid reads the register of risks of a project (C09), for the retro and for a release.
package raid

import (
	"cmp"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/programs/quote"
	"se/internal/keep"
)

const (
	Folder = "raid" // the RAID register (C09): each entry is a file, from the template se-std/item/raid
	// table is the register of an older SE, a table with the format tableFormat. SE reads it no more, and says so.
	table, tableFormat = "docs/raid.md", "format: raid/1"
	// highImpact: a risk of this impact or more needs a tripwire (C09 error 1) and is a high risk for a release.
	highImpact = 4
)

// entry is one entry of the register. Closed: it cannot come true any more.
type entry struct {
	ID, Type, Probability, Impact, Tripwire, Check, State, Template string

	Path   string `yaml:"-"`
	Text   string `yaml:"-"`
	Closed bool   `yaml:"-"`
}

// unclear says what of e SE cannot read as the template se-std/item/raid has it, so that it could miss a high risk; "" for nothing.
func (e entry) unclear() string {
	kinds := []string{"risk", "assumption", "issue", "dependency", "decision", "debt"}
	if !slices.Contains(kinds, e.Type) {
		return fmt.Sprintf("the type is %q; it is one of %s", e.Type, strings.Join(kinds, ", "))
	}
	if n, err := strconv.Atoi(e.Impact); e.Type == "risk" && (err != nil || n < 1 || n > 5) {
		return fmt.Sprintf("the impact of the risk is %q; it is a number from 1 to 5", e.Impact)
	}
	return ""
}

// unread is a register that SE cannot read whole: a risk could be left out in silence.
type unread struct{ cause, remedy string }

func (u *unread) Error() string { return u.cause + "; " + u.remedy }

// Refusal gives what a release says of it (api.AsRefusal).
func (u *unread) Refusal() (errid.ID, string, string) {
	return errid.LearnRaidUnread, u.cause, u.remedy + ", then se release"
}

func wrongRegister(cause, remedy string) error { return &unread{cause, remedy} }

// entryName is the name of a file that is an entry: R1, DEC14.
var entryName = regexp.MustCompile(`^[A-Z]+-?[0-9]+$`)

// oldTable refuses the table of an older SE: no risk is left out in silence, and no number is given twice.
func oldTable(f sio.Files) error {
	if b, err := f.Read(table); err == nil && strings.Contains(string(b), tableFormat) {
		return wrongRegister(table+" is the table of an older SE, which is read no more", "write each open entry into a file of its own, such as "+
			Folder+"/R1.md, by the template se-std/item/raid, and delete the table")
	}
	return nil
}

// load reads the register from f; no folder: no entries. A file with another name, such as README.md, is none.
func load(f sio.Files) ([]entry, error) {
	if err := oldTable(f); err != nil {
		return nil, err
	}
	names, err := f.List(Folder)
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
		p := Folder + "/" + name
		b, err := f.Read(p)
		if err != nil {
			return nil, err
		}
		c, ok := keep.Cut(b)
		if !ok {
			if entryName.MatchString(id) { // it would count as no risk
				return nil, wrongRegister(p+" has no front matter", "write its type and its state there, as the template se-std/item/raid has them")
			}
			continue
		}
		var e entry
		if err := yaml.Unmarshal([]byte(c.Head), &e); err != nil {
			return nil, wrongRegister(p+": "+err.Error(), "correct the front matter of "+p)
		}
		e.ID, e.Path = cmp.Or(e.ID, id), p
		text, _, _ := strings.Cut(strings.TrimSpace(keep.LF(c.Body)), "\n\n")
		e.Text = strings.Join(strings.Fields(text), " ")
		e.Closed = e.State != "" && e.State != "open" && e.State != "accepted"
		if no := e.unclear(); !e.Closed && no != "" && (entryName.MatchString(id) || strings.Contains(e.Template, "raid")) { // it would count as no risk
			return nil, wrongRegister(p+": "+no, "correct it in "+p+", as se check "+quote.PathWord(p)+" says")
		}
		out = append(out, e)
	}
	return out, nil
}

// HighRisks gives the open high risks of the RAID register (C09) for the release report (E8): each risk with
// impact 4 or more that is not closed, as "R3 <entry> (P2 I4; tripwire: <sign>)". No register: none.
func HighRisks(f sio.Files) ([]string, error) {
	entries, err := load(f)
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

// CameTrue runs the check of each open entry of the register through sh (C09 use 1): exit 0 means the condition
// came true, "R1 <entry>" (F22). any says whether the register has an entry. A check that cannot run is an error that names the entry.
func CameTrue(x sio.IO) (out []string, any bool, err error) {
	entries, err := load(x.Files)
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
	return out, len(entries) > 0, err
}
