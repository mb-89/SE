package vc

// The ID service (VC2.5, DEC-U85): unique IDs for a known prefix, atomic and offline. An ID is the prefix, a dash
// and a random body in Crockford base32. It is checked against every ID the machine knows: the working tree and
// all local branches. Two machines that never met can draw one ID; the check ids-001 finds it when they merge.

import (
	"crypto/rand"
	"errors"
	"io"
	"maps"
	"path"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"

	"gopkg.in/yaml.v3"

	sio "se/internal/io"
	"se/internal/msg"
)

// crockford is the alphabet of an ID's body: no I, L, O or U.
const crockford = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

// Workspace is what each take gets: the project's ports and the owner that se.yaml is written as.
type Workspace struct {
	Files sio.Files
	VCS   sio.VersionControl
	Rand  io.Reader // the random source of new IDs; nil: crypto/rand
	IDs   *IDs      // the IDs the process gave (NewIDs); nil: each take is atomic alone
	By    string    // the owner of the file written: se.yaml for a new prefix
	// Used says which of ids, of the prefix, the working tree uses or used, and how many IDs of the prefix there are:
	// the item index answers it (items/ids).
	Used func(prefix string, ids []string) (used []string, count int, err error)
	// Branches keeps what the takes read of the branches; nil: each take reads every branch.
	Branches *BranchIDs
}

// MaxTake is the most IDs one take gives.
const MaxTake = 100

// Ledger is the file of the IDs that Take gave on this machine (VC2.6 I5): one ID per line, machine-local. The rule
// ids-002 finds an item ID of a known prefix that it does not hold.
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
		return nil, refuse("the prefix "+strconv.Quote(prefix)+" has the wrong form",
			"a prefix is 1 to 4 letters", "use a prefix such as REQ or D")
	}
	if n < 1 || n > MaxTake {
		return nil, refuse("a take of "+strconv.Itoa(n)+" IDs", "a take gives 1 to "+strconv.Itoa(MaxTake)+" IDs",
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
			return nil, refuse("the prefix "+prefix+" is not known", "a new prefix comes with a description",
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
		return nil, refuse("this take has no item index", "the item index says the IDs that the working tree uses",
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
				return nil, refuse("no random source: "+firstLine(err), "an ID is drawn at random", "check the system")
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
		return nil, refuse("the ledger "+Ledger+" cannot be written: "+firstLine(err), "Take records each ID it gives",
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
		return nil, refuse("the ledger "+Ledger+" cannot be read: "+firstLine(err), "it holds the IDs that se id gave on this machine",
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
		return nil, refuse(settingsFile+" cannot be read: "+firstLine(err), "the project's prefixes are in "+settingsFile,
			"check "+settingsFile)
	}
	var doc map[string]any
	if err := yaml.Unmarshal(b, &doc); err != nil {
		return nil, refuse(settingsFile+" is no YAML: "+firstLine(err), "the project's prefixes are in "+settingsFile,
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
	v, err := yaml.Marshal(description)
	if err != nil {
		return err
	}
	line := PrefixKeys + prefix + ": " + strings.TrimSpace(string(v)) + "\n"
	err = w.Files.Update(settingsFile, w.By, func(old []byte) ([]byte, error) {
		s := string(old)
		if s == "{}\n" || strings.TrimSpace(s) == "{}" {
			s = ""
		}
		if s != "" && !strings.HasSuffix(s, "\n") {
			s += "\n"
		}
		return []byte(s + line), nil
	})
	if err != nil {
		return refuse("the prefix "+prefix+" cannot be added to "+settingsFile+": "+firstLine(err),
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
		return nil, true, refuse("the branches cannot be read: "+firstLine(err), "an ID is unique in every local branch",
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
			return refuse("the branch "+br+" cannot be read: "+firstLine(err), "an ID is unique in every local branch",
				"check the branch with git log "+br)
		}
		for _, p := range ps {
			if id := NameID(p); id != "" {
				b.ids[id] = true
			}
			if path.Ext(p) == ".md" && !here[p] {
				text, err := w.VCS.Show(tip, p)
				if err != nil && !errors.Is(err, sio.ErrNotFound) {
					return refuse(p+" of the branch "+br+" cannot be read: "+firstLine(err), "an ID is unique in every local branch",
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
			return nil, refuse("the working tree cannot be read: "+firstLine(err), "Git says which files changed",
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

func isBody(s string) bool {
	for _, r := range strings.ToUpper(s) {
		if !strings.ContainsRune(crockford+"ILO", r) {
			return false
		}
	}
	return true
}

// frontID gives the id of a Markdown file's front matter, or "".
func frontID(b []byte) string {
	s, ok := strings.CutPrefix(string(b), "---\n")
	if !ok {
		return ""
	}
	s, _, _ = strings.Cut(s, "\n---")
	for _, l := range strings.Split(s, "\n") {
		if k, v, ok := strings.Cut(l, ":"); ok && strings.TrimSpace(k) == "id" {
			return strings.Trim(strings.TrimSpace(v), `"'`)
		}
	}
	return ""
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
		return nil, refuse("ids/take got no request", "a request message", "send a request")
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
