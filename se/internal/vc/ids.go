package vc

// The ID service (VC2.5, DEC-U85): unique IDs for a known prefix, atomic and offline. An ID is the prefix, a dash
// and a random body in Crockford base32. It is checked against every ID the machine knows: the working tree and
// all local branches. Two machines that never met can draw one ID; the check chk-025 finds it when they merge.

import (
	"crypto/rand"
	"errors"
	"io"
	"iter"
	"maps"
	"path"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"

	"go.yaml.in/yaml/v3"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
)

// crockford is the alphabet of an ID's body: no I, L, O or U.
const crockford = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

// MaxTake is the most IDs one take gives.
const MaxTake = 100

// Ledger is the file of the IDs that Take gave on this machine (VC2.6 I5): one ID per line, machine-local. The rule
// chk-026 finds an item ID of a known prefix that it does not hold.
const Ledger = ".se/ids.local"

// ledgerHead is the first line of the ledger.
const ledgerHead = "# The IDs that se id gave on this machine (VC2.6). Machine-local: never committed."

// settingsFile is the project's settings; its keys ids.prefixes.<P> hold the project's own prefixes (U6).
const settingsFile = "se.yaml"

// PrefixKeys starts the keys of the project's own prefixes in se.yaml: ids.prefixes.<P>.
const PrefixKeys = "ids.prefixes."

// Prefixes gives SE's own prefixes and what each names (U6). A project adds its own in se.yaml.
func Prefixes() map[string]string {
	return map[string]string{
		"REQ": "requirement", "DI": "design input", "DO": "design output", "RSK": "risk", "D": "decision",
		"CR": "change request", "N": "note",
	}
}

// IDs makes the takes that share it atomic: one take at a time, and no ID twice, also before the first taker wrote
// its ID to a file (U4). The process builds one and hands it to every workspace (no global state).
type IDs struct {
	mu    sync.Mutex
	given map[string]bool
}

// NewIDs gives the IDs of a process: none given yet.
func NewIDs() *IDs { return &IDs{given: map[string]bool{}} }

// Take gives n new IDs of the prefix, distinct among themselves and from every ID known on this machine (U1 to
// U8). It needs no hub and no network. An unknown prefix with a description is added to se.yaml in the working
// tree (written as w.By, not committed); with no description it is refused. A known prefix ignores the description.
// Takers that share w.IDs never get one ID.
func Take(w Workspace, prefix string, n int, description string) ([]string, error) {
	prefix = strings.ToUpper(strings.TrimSpace(prefix))
	description = strings.TrimSpace(description)
	if !prefixForm(prefix) {
		return nil, refuse(errid.VcIdPrefix, "the prefix "+strconv.Quote(prefix)+" has the wrong form",
			"a prefix is 1 to 4 letters", "use a prefix such as REQ or D")
	}
	if n < 1 || n > MaxTake {
		return nil, refuse(errid.VcIdCount, "a take of "+strconv.Itoa(n)+" IDs", "a take gives 1 to "+strconv.Itoa(MaxTake)+" IDs",
			"ask for 1 to "+strconv.Itoa(MaxTake)+" IDs")
	}
	t := w.IDs
	if t == nil {
		t = NewIDs() // no IDs handed in: this take alone is atomic
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	prefixes, err := projectPrefixes(w.Files)
	if err != nil {
		return nil, err
	}
	if _, ok := prefixes[prefix]; !ok {
		if description == "" {
			return nil, refuse(errid.VcIdNew, "the prefix "+prefix+" is not known", "a new prefix comes with a description",
				"give a description of what "+prefix+" names, or use one of "+strings.Join(slices.Sorted(maps.Keys(prefixes)), ", "))
		}
		if err := addPrefix(w, prefix, description); err != nil {
			return nil, err
		}
	}
	seen, git, err := known(w)
	if err != nil {
		return nil, err
	}
	if git && w.Used == nil {
		return nil, refuse(errid.VcIdIndex, "this take has no item index", "the item index says the IDs that the working tree uses",
			"take IDs with se id")
	}
	count := 0
	for id := range seen {
		if strings.HasPrefix(id, prefix+"-") {
			count++
		}
	}
	size := bodyLength(count + n)
	src := w.Rand
	if src == nil {
		src = rand.Reader
	}
	out := make([]string, 0, n)
	for len(out) < n {
		var draws []string
		for len(draws) < n-len(out) {
			body, err := draw(src, size)
			if err != nil {
				return nil, refuse(errid.VcIdRandom, "no random source: "+firstLine(err), "an ID is drawn at random", "check the system")
			}
			if id := prefix + "-" + body; !seen[id] && !t.given[id] && !slices.Contains(draws, id) {
				draws = append(draws, id)
			}
		}
		if git {
			used, all, err := w.Used(prefix, draws)
			if err != nil {
				return nil, err
			}
			if s := bodyLength(max(count, all) + n); s > size { // more IDs than thought: draw longer ones
				size = s
				continue
			}
			draws = slices.DeleteFunc(draws, func(id string) bool { return slices.Contains(used, id) })
		}
		out = append(out, draws...)
	}
	for _, id := range out {
		t.given[id] = true
	}
	_, err = w.Files.Head(Ledger, ledgerHead, ModuleName)
	for i := 0; err == nil && i < len(out); i++ {
		err = w.Files.Append(Ledger, out[i], ModuleName)
	}
	if err != nil {
		return nil, refuse(errid.VcIdLedger, "the ledger "+Ledger+" cannot be written: "+firstLine(err), "Take records each ID it gives",
			"check the folder .se of the project")
	}
	return out, nil
}

// Taken gives the IDs of the ledger; nil when there is no ledger.
func Taken(f sio.Files) (map[string]bool, error) {
	b, err := f.Read(Ledger)
	if errors.Is(err, sio.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, refuse(errid.VcIdLedger, "the ledger "+Ledger+" cannot be read: "+firstLine(err), "it holds the IDs that se id gave on this machine",
			"check the folder .se of the project")
	}
	out := map[string]bool{}
	for _, l := range strings.Split(string(b), "\n") {
		if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "#") {
			out[NormalID(l)] = true
		}
	}
	return out, nil
}

// NormalID gives id in its one written form: upper case, with I and L read as 1 and O as 0 in the body (U1).
func NormalID(id string) string {
	prefix, body, ok := strings.Cut(strings.ToUpper(strings.TrimSpace(id)), "-")
	if !ok {
		return strings.ToUpper(strings.TrimSpace(id))
	}
	return prefix + "-" + strings.NewReplacer("I", "1", "L", "1", "O", "0").Replace(body)
}

// bodyLength is the smallest length L of at least 5 with count × 1,000 < 32^L (U2).
func bodyLength(count int) int {
	l, space := 5, 1<<25
	for count*1000 >= space && l < 12 {
		l, space = l+1, space*32
	}
	return l
}

// draw gives size characters of Crockford base32 from src.
func draw(src io.Reader, size int) (string, error) {
	b := make([]byte, size)
	if _, err := io.ReadFull(src, b); err != nil {
		return "", err
	}
	for i := range b {
		b[i] = crockford[b[i]&31]
	}
	return string(b), nil
}

func prefixForm(p string) bool {
	if len(p) < 1 || len(p) > 4 {
		return false
	}
	for _, r := range p {
		if r < 'A' || r > 'Z' {
			return false
		}
	}
	return true
}

// projectPrefixes gives SE's prefixes and the project's own from se.yaml (ids.prefixes.<P>, dotted or nested).
func projectPrefixes(f sio.Files) (map[string]string, error) {
	out := Prefixes()
	b, err := f.Read(settingsFile)
	if errors.Is(err, sio.ErrNotFound) {
		return out, nil
	}
	if err != nil {
		return nil, refuse(errid.SettingsFileUnreadable, settingsFile+" cannot be read: "+firstLine(err), "the project's prefixes are in "+settingsFile,
			"check "+settingsFile)
	}
	var doc map[string]any
	if err := yaml.Unmarshal(b, &doc); err != nil {
		return nil, refuse(errid.SettingsFileForm, settingsFile+" is no YAML: "+firstLine(err), "the project's prefixes are in "+settingsFile,
			"fix "+settingsFile)
	}
	flat := map[string]any{}
	flatten("", doc, flat)
	for k, v := range flat {
		if p, ok := strings.CutPrefix(k, PrefixKeys); ok && prefixForm(strings.ToUpper(p)) {
			s, _ := v.(string)
			out[strings.ToUpper(p)] = s
		}
	}
	return out, nil
}

func flatten(at string, v any, out map[string]any) {
	m, ok := v.(map[string]any)
	if !ok {
		out[at] = v
		return
	}
	for k, x := range m {
		if at != "" {
			k = at + "." + k
		}
		flatten(k, x, out)
	}
}

// addPrefix adds the dotted key ids.prefixes.<prefix> to the end of se.yaml (U7). The calling step commits it.
func addPrefix(w Workspace, prefix, description string) error {
	if !sio.IsProject(w.Files) { // SE writes nothing into the se.yaml of another tool (C13)
		return refuse(errid.VcIdNew, "the prefix "+prefix+" is new, and this repository is no SE project", "an SE project keeps its new prefixes in "+settingsFile,
			"run se new to make it one, or use a prefix of SE")
	}
	v, err := yaml.Marshal(description)
	if err != nil {
		return err
	}
	line := PrefixKeys + prefix + ": " + strings.TrimSpace(string(v)) + "\n"
	err = w.Files.Update(settingsFile, w.By, func(old []byte) ([]byte, error) {
		return sio.AddKeys(old, line)
	})
	if err != nil {
		return refuse(errid.StateWrite, "the prefix "+prefix+" cannot be added to "+settingsFile+": "+firstLine(err),
			"a new prefix is kept in "+settingsFile, "call with the owner of "+settingsFile+", or add the prefix there")
	}
	return nil
}

// BranchIDs are the IDs that the branches of one repository hold (U3), with the commits they were read at. A branch is
// read again only when it has a new commit, so a take costs one read of the tips, whatever the size of the project.
// An ID that was read stays known. The takes that share it run one at a time (IDs).
type BranchIDs struct {
	tips map[string]bool // the commits whose trees were read
	ids  map[string]bool
}

// NewBranchIDs gives the IDs of a repository of which nothing was read.
func NewBranchIDs() *BranchIDs { return &BranchIDs{tips: map[string]bool{}, ids: map[string]bool{}} }

// known gives the IDs that this machine knows outside its working tree, in their normal form: those that it gave
// (Ledger) and those of the local branches. git is false where there is no repository, so no index and no branch.
func known(w Workspace) (ids map[string]bool, git bool, err error) {
	out, err := Taken(w.Files)
	if err != nil {
		return nil, false, err
	}
	if out == nil {
		out = map[string]bool{}
	}
	tips, err := w.VCS.Tips()
	if err != nil {
		if _, err := w.VCS.Untracked(); err != nil {
			return out, false, nil
		}
		return nil, true, refuse(errid.VcGit, "the branches cannot be read: "+firstLine(err), "an ID is unique in every local branch",
			"check the repository with git branch")
	}
	b := w.Branches
	if b == nil {
		b = NewBranchIDs()
	}
	if err := b.read(w, tips); err != nil {
		return nil, true, err
	}
	maps.Copy(out, b.ids)
	return out, true, nil
}

// read reads the trees of the tips that were not read yet: the name of each file, and the front matter id of each
// Markdown file that the working tree lacks; the item index says the others.
func (b *BranchIDs) read(w Workspace, tips map[string]string) error {
	var here map[string]bool
	for _, br := range slices.Sorted(maps.Keys(tips)) {
		tip := tips[br]
		if b.tips[tip] {
			continue
		}
		if here == nil {
			var err error
			if here, err = workingTree(w); err != nil {
				return err
			}
		}
		ps, err := w.VCS.Files(tip)
		if err != nil {
			return refuse(errid.VcGit, "the branch "+br+" cannot be read: "+firstLine(err), "an ID is unique in every local branch",
				"check the branch with git log "+br)
		}
		for _, p := range ps {
			if id := NameID(p); id != "" {
				b.ids[id] = true
			}
			if path.Ext(p) == ".md" && !here[p] {
				text, err := w.VCS.Show(tip, p)
				if err != nil && !errors.Is(err, sio.ErrNotFound) {
					return refuse(errid.VcGit, p+" of the branch "+br+" cannot be read: "+firstLine(err), "an ID is unique in every local branch",
						"check the branch with git log "+br)
				}
				if id := frontID(text); id != "" {
					b.ids[NormalID(id)] = true
				}
			}
		}
		b.tips[tip] = true
	}
	return nil
}

// workingTree gives the files of the working tree: those at HEAD and those changed since, when they exist.
func workingTree(w Workspace) (map[string]bool, error) {
	here := map[string]bool{}
	tree, _ := w.VCS.Files("HEAD") // a HEAD with no commit has none
	for _, p := range tree {
		here[p] = true
	}
	ch, err := w.VCS.Changed("HEAD")
	if err != nil {
		if ch, err = w.VCS.Untracked(); err != nil {
			return nil, refuse(errid.VcGit, "the working tree cannot be read: "+firstLine(err), "Git says which files changed",
				"check the repository with git status")
		}
	}
	for _, p := range ch {
		_, err := w.Files.Read(p)
		here[p] = err == nil
	}
	return here, nil
}

// NameID gives the ID a file's name holds ("docs/decisions/D-7K3MQ.md" holds D-7K3MQ), or "".
func NameID(p string) string {
	base := strings.TrimSuffix(path.Base(p), path.Ext(p))
	if pre, body, ok := strings.Cut(base, "-"); ok && prefixForm(pre) && body != "" && isBody(body) {
		return NormalID(base)
	}
	return ""
}

// IDText is the form of the ID of a requirement.
const IDText = `[A-Z][A-Za-z]*(?:[-_][A-Z]+)*[-_]?\d+(?:[.-]\d+)*(?:\.?[a-z])?`

var numbered = regexp.MustCompile(`^` + IDText + `$`)

func isBody(s string) bool {
	for _, r := range strings.ToUpper(s) {
		if !strings.ContainsRune(crockford+"ILO", r) {
			return false
		}
	}
	return true
}

// frontID gives the id of the item that a Markdown file is, by its front matter, or "". A page of a docs site has an id
// too, its address there (intro, 1_simple_cli): it names an item only when it has the form of an item's ID or is in
// capitals, or when the page says what the item is.
func frontID(b []byte) string {
	id := ""
	said := false
	for k, v := range FrontKeys(b) {
		switch k {
		case "id":
			id = v
		case "kind", "template", "state", "traces", "serves":
			said = true
		}
	}
	if said || ItemForm(id) || id != "" && id[0] >= 'A' && id[0] <= 'Z' && id == strings.ToUpper(id) {
		return id
	}
	return ""
}

// ItemForm says whether id has the form of an item's ID, which no word of a text has: that of a requirement (R1), or a
// prefix with a body from the ID service (REQ-7K3MQ), in lower case only with a prefix of SE.
func ItemForm(id string) bool {
	up := strings.ToUpper(id)
	prefix, body, _ := strings.Cut(up, "-")
	return numbered.MatchString(id) || len(body) >= 5 && NameID(up) != "" && (id == up || Prefixes()[prefix] != "")
}

// SitePage says whether the Markdown file is a page of a docs site: its front matter says how the site shows it, and
// it is no item.
func SitePage(b []byte) bool {
	if frontID(b) != "" {
		return false
	}
	for k := range FrontKeys(b) {
		switch k {
		case "id", "title", "authors", "slug", "layout", "permalink", "sidebar_label", "sidebar_position", "hide_title", "nav_order":
			return true
		}
	}
	return false
}

// FrontKeys gives each top-level key of a Markdown file's front matter with its value, and each key of se:, where a
// document from a template of SE has its own. Any other indented one is of something in the page. None for a file with no
// front matter.
func FrontKeys(b []byte) iter.Seq2[string, string] {
	return func(yield func(k, v string) bool) {
		first, s, _ := strings.Cut(string(b), "\n")
		if strings.TrimSuffix(first, "\r") != "---" {
			return
		}
		s, _, _ = strings.Cut(s, "\n---")
		s = strings.ReplaceAll(s, "\r", "") // the line breaks of Windows
		own := false                        // in se:
		for _, l := range strings.Split(s, "\n") {
			if !strings.HasPrefix(l, " ") {
				own = strings.TrimRight(l, " ") == "se:"
			} else if own {
				l = strings.TrimLeft(l, " ")
			}
			if k, v, ok := strings.Cut(l, ":"); ok && !yield(strings.TrimRight(k, " "), strings.Trim(strings.TrimSpace(v), `"'`)) {
				return
			}
		}
	}
}

// Oldest gives ps with the oldest file first, by its first commit in ages (FirstCommits); a file of no commit is the
// newest. Of the files that hold one ID, the first keeps it (U5).
func Oldest(ages map[string]int, ps []string) []string {
	out := slices.Clone(ps)
	sort.SliceStable(out, func(i, j int) bool {
		ai, aj := rank(ages, out[i]), rank(ages, out[j])
		return ai < aj || ai == aj && out[i] < out[j]
	})
	return out
}

// FirstCommits gives each path the index of the first commit that holds it, oldest first; none before the first commit.
func FirstCommits(g sio.VersionControl) (map[string]int, error) {
	out := map[string]int{}
	if _, err := g.Head("HEAD"); errors.Is(err, sio.ErrNotFound) {
		return out, nil
	}
	l, err := g.Log("HEAD")
	if err != nil {
		return nil, err
	}
	for i := len(l) - 1; i >= 0; i-- {
		for _, p := range l[i].Files {
			if _, ok := out[p]; !ok {
				out[p] = len(l) - 1 - i
			}
		}
	}
	return out, nil
}

func rank(age map[string]int, p string) int {
	if a, ok := age[p]; ok {
		return a
	}
	return int(^uint(0) >> 1) // not committed: the newest
}

// TakeAsk answers one ask of ids/take (VC2.6): {prefix, n (1 by default), for}. The answer lists the IDs, one per
// line.
func TakeAsk(w Workspace, ask msg.Message) ([]msg.Message, error) {
	r, ok := ask.(*msg.Request)
	if !ok {
		return nil, refuse(errid.MsgType, "ids/take got no request", "a request message", "send a request")
	}
	prefix, _ := r.Args["prefix"].(string)
	n := 1
	switch v := r.Args["n"].(type) {
	case float64:
		n = int(v)
	case int:
		n = v
	}
	what, _ := r.Args["for"].(string)
	ids, err := Take(w, prefix, n, what)
	if err != nil {
		return nil, err
	}
	return []msg.Message{&msg.Answer{Lines: ids}}, nil
}

// ItemID gives the ID that an item's front matter names, or "".
func ItemID(b []byte) string { return frontID(b) }

// TakenPrefix says whether id has the form of an ID that Take gives, of a prefix SE or the project knows.
func TakenPrefix(f sio.Files, id string) (bool, error) {
	pre, body, ok := strings.Cut(NormalID(id), "-")
	if !ok || !prefixForm(pre) || !isBody(body) || len(body) < 5 {
		return false, nil
	}
	known, err := projectPrefixes(f)
	_, ok = known[pre]
	return ok, err
}
