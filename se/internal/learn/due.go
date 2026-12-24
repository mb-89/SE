package learn

import (
	"cmp"
	"errors"
	"fmt"
	"iter"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"

	sio "se/internal/io"
)

const (
	// RetrosDir keeps the retros, each in a folder retro-<n>. It is local: a retro never goes into version control.
	RetrosDir  = ".se/retros"
	RecordFile = "retro.yaml" // the document of one retro: its mark, and the decisions with their answers
)

// Mark is what the next retro needs to know of a retro: the head of its document.
type Mark struct {
	Format   string    `yaml:"format"`
	Retro    int       `yaml:"retro"`
	At       time.Time `yaml:"at"`
	Overhaul bool      `yaml:"overhaul"`
}

func (m Mark) mark() Mark { return m }

// Marked is the document of a retro, or as much of it as the caller reads: a struct that holds the Mark inline.
type Marked interface{ mark() Mark }

// Kept is the document of the retro N, or why it cannot be read.
type Kept[D Marked] struct {
	N   int
	Doc D
	Err error
}

// Retros gives the retros of the store, the newest first. Each document is read when its turn comes.
func Retros[D Marked](f sio.Files) (iter.Seq[Kept[D]], error) {
	names, err := f.List(RetrosDir)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return nil, fmt.Errorf("%s cannot be listed: %w", RetrosDir, err)
	}
	var ns []int
	for _, name := range names {
		if m := retroName.FindStringSubmatch(strings.TrimSuffix(path.Base(name), "/")); m != nil {
			n, _ := strconv.Atoi(m[1])
			ns = append(ns, n)
		}
	}
	slices.SortFunc(ns, func(a, b int) int { return cmp.Compare(b, a) })
	return func(yield func(Kept[D]) bool) {
		for _, n := range slices.Compact(ns) { // unbatched: a small file of this machine for each retro
			k := Kept[D]{N: n}
			var b []byte
			if b, k.Err = f.Read(FolderOf(n) + "/" + RecordFile); k.Err == nil {
				k.Err = yaml.Unmarshal(b, &k.Doc)
			}
			if k.Err == nil && k.Doc.mark().At.IsZero() {
				k.Err = errors.New("it has no time")
			}
			if !yield(k) {
				return
			}
		}
	}, nil
}

var retroName = regexp.MustCompile(`^retro-([0-9]+)$`)

// FolderOf gives the folder of the retro n.
func FolderOf(n int) string { return fmt.Sprintf("%s/retro-%d", RetrosDir, n) }

// Last gives the mark of the newest retro, and how many retros ran since the last overhaul. It reads the documents from the
// newest back to the last overhaul only. One that it cannot read is named in bad, and its number is taken.
func Last[D Marked](f sio.Files) (last Mark, since int, bad []string, err error) {
	all, err := Retros[D](f)
	if err != nil {
		return Mark{}, 0, nil, err
	}
	top := 0
	for k := range all {
		top = max(top, k.N)
		if k.Err != nil {
			bad = append(bad, FolderOf(k.N)+"/"+RecordFile)
			continue
		}
		if last.At.IsZero() {
			last = k.Doc.mark()
		}
		if k.Doc.mark().Overhaul {
			break
		}
		since++
	}
	last.Retro = top
	return last, since, bad, nil
}

// Pushes keeps the pushes to dev after the last retro, for who asks often whether a retro is due: Git is asked only
// after a new commit or a new retro.
type Pushes struct {
	head string
	last time.Time
	of   int // how many are enough: no more are read
	n    int
}

// RetroDue says whether a retro is due (F22, E9 b6): `every` pushes to dev or more came after the last retro. Git
// searches these pushes, the commits with an `SE-Push-Dev:` trailer (C18), and the newest ones tell.
func (p *Pushes) RetroDue(x sio.IO, every int) (bool, error) {
	if every <= 0 {
		return false, nil
	}
	last, _, _, err := Last[Mark](x.Files)
	if err != nil {
		return false, err
	}
	c, err := x.VCS.Head("HEAD")
	if errors.Is(err, sio.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if c.ID != p.head || !last.At.Equal(p.last) || every != p.of {
		log, err := sio.WithTrailer(x.VCS, c.ID, "SE-Push-Dev", every)
		if err != nil {
			return false, err
		}
		*p = Pushes{c.ID, last.At, every, 0}
		for _, c := range log {
			if c.Trailers.Get("SE-Push-Dev") != "" && c.Date.After(last.At) {
				p.n++
			}
		}
	}
	return p.n >= every, nil
}

// IsFile says whether p is a report of a retro, which no commit adds (F57.h): a file in docs/retros/ or docs/retro/, or one
// named retro.md or retro-<n>.md in any folder. The reports that SE keeps in .se/ are none: Git ignores them.
func IsFile(p string) bool {
	p = strings.ToLower(path.Clean(strings.ReplaceAll(p, "\\", "/")))
	return !strings.HasPrefix(p, ".se/") && (strings.HasPrefix(p, "docs/retros/") || strings.HasPrefix(p, "docs/retro/") || reportName.MatchString(path.Base(p)))
}

var reportName = regexp.MustCompile(`^retro(-\d+)?\.md$`)
