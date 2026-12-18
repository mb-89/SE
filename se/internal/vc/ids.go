package vc

// The ID service (VC2.5, DEC-U85): unique IDs for a known prefix, atomic and offline. An ID is the prefix, a dash
// and a random body in Crockford base32. It is checked against every ID the machine knows: the working tree and
// all local branches. Two machines that never met can draw one ID; the check ids-001 finds it when they merge.

import (
	"crypto/rand"
	"errors"
	"io"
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

// MaxTake is the most IDs one take gives.
const MaxTake = 100

// Ledger is the file of the IDs that Take gave on this machine (VC2.6 I5): one ID per line, machine-local. The rule
// ids-002 finds an item ID of a known prefix that it does not hold.
const Ledger = ".se/ids.local"

// ledgerHead is the first line of the ledger.
const ledgerHead = "# The IDs that se id gave on this machine (VC2.6). Machine-local: never committed."

// settingsFile is the project's settings; its keys ids.prefixes.<P> hold the project's own prefixes (U6).
const settingsFile = "se.yaml"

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
	known, err := projectPrefixes(w.Files)
	if err != nil {
		return nil, err
	}
	if _, ok := known[prefix]; !ok {
		if description == "" {
			return nil, refuse("the prefix "+prefix+" is not known", "a new prefix comes with a description",
				"give a description of what "+prefix+" names, or use one of "+strings.Join(sortedKeys(known), ", "))
		}
		if err := addPrefix(w, prefix, description); err != nil {
			return nil, err
		}
	}
	seen, err := KnownIDs(w.Files, w.VCS)
	if err != nil {
		return nil, err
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
		body, err := draw(src, size)
		if err != nil {
			return nil, refuse("no random source: "+firstLine(err), "an ID is drawn at random", "check the system")
		}
		id := prefix + "-" + body
		if seen[id] || t.given[id] {
			continue
		}
		seen[id], t.given[id] = true, true
		out = append(out, id)
	}
	if _, err := w.Files.Head(Ledger, ledgerHead, ModuleName); err != nil {
		return nil, refuse("the ledger "+Ledger+" cannot be written: "+firstLine(err), "Take records each ID it gives",
			"check the folder .se of the project")
	}
	for _, id := range out {
		if err := w.Files.Append(Ledger, id, ModuleName); err != nil {
			return nil, refuse("the ledger "+Ledger+" cannot be written: "+firstLine(err),
				"Take records each ID it gives", "check the folder .se of the project")
		}
	}
	return out, nil
}

// Taken gives the IDs of the ledger, and whether the ledger exists.
func Taken(f sio.Files) (map[string]bool, bool) {
	b, err := f.Read(Ledger)
	if err != nil {
		return nil, false
	}
	out := map[string]bool{}
	for _, l := range strings.Split(string(b), "\n") {
		if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "#") {
			out[NormalID(l)] = true
		}
	}
	return out, true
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
	out := map[string]string{}
	for k, v := range Prefixes() {
		out[k] = v
	}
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
		if p, ok := strings.CutPrefix(k, "ids.prefixes."); ok && prefixForm(strings.ToUpper(p)) {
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
	line := "ids.prefixes." + prefix + ": " + strings.TrimSpace(string(v)) + "\n"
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

// KnownIDs gives every ID this machine knows, in its normal form: the front matter id of each Markdown file and
// the name of each file, in the working tree and in the tree of each local branch (U3). Of a branch, it reads the
// front matter only of the Markdown files the working tree lacks; a file both hold is named by the working tree.
func KnownIDs(f sio.Files, g sio.VersionControl) (map[string]bool, error) {
	out := map[string]bool{}
	add := func(p string, b []byte) {
		if id := nameID(p); id != "" {
			out[id] = true
		}
		if b != nil {
			if id := frontID(b); id != "" {
				out[NormalID(id)] = true
			}
		}
	}
	tree, err := workingTree(f, g)
	if err != nil {
		return nil, err
	}
	here := map[string]bool{}
	for _, p := range tree {
		here[p] = true
		var b []byte
		if path.Ext(p) == ".md" {
			b, _ = f.Read(p)
		}
		add(p, b)
	}
	branches, _ := g.Branches()
	for _, br := range branches {
		ps, err := g.Files(br)
		if err != nil {
			continue
		}
		for _, p := range ps {
			var b []byte
			if path.Ext(p) == ".md" && !here[p] {
				b, _ = g.Show(br, p)
			}
			add(p, b)
		}
	}
	return out, nil
}

// workingTree gives the files at HEAD and the files changed since, untracked ones included, that exist.
func workingTree(f sio.Files, g sio.VersionControl) ([]string, error) {
	ps, _ := g.Files("HEAD") // a repository with no commit has none at HEAD
	ch, err := g.Changed("HEAD")
	if err != nil {
		ch, _ = g.Untracked()
	}
	seen := map[string]bool{}
	var out []string
	for _, p := range append(ps, ch...) {
		if seen[p] {
			continue
		}
		seen[p] = true
		if _, err := f.Read(p); err == nil {
			out = append(out, p)
		}
	}
	return out, nil
}

// nameID gives the ID a file's name holds ("docs/decisions/D-7K3MQ.md" holds D-7K3MQ), or "".
func nameID(p string) string {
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

// Duplicate is one ID that two or more files of the working tree hold (U5). Keep is the oldest file, by its first
// commit; Rename are the newer ones, which get a new ID.
type Duplicate struct {
	ID     string
	Keep   string
	Rename []string
}

// Duplicates gives the IDs that more than one Markdown file of the working tree holds in its front matter (U5).
func Duplicates(f sio.Files, g sio.VersionControl) ([]Duplicate, error) {
	tree, err := workingTree(f, g)
	if err != nil {
		return nil, err
	}
	by := map[string][]string{}
	for _, p := range tree {
		if path.Ext(p) != ".md" {
			continue
		}
		if b, err := f.Read(p); err == nil {
			if id := frontID(b); id != "" {
				by[NormalID(id)] = append(by[NormalID(id)], p)
			}
		}
	}
	var dups []Duplicate
	var age map[string]int
	for id, ps := range by {
		if len(ps) < 2 {
			continue
		}
		if age == nil {
			age = firstCommits(g)
		}
		sort.SliceStable(ps, func(i, j int) bool {
			ai, aj := rank(age, ps[i]), rank(age, ps[j])
			return ai < aj || ai == aj && ps[i] < ps[j]
		})
		dups = append(dups, Duplicate{ID: id, Keep: ps[0], Rename: slices.Clone(ps[1:])})
	}
	sort.Slice(dups, func(i, j int) bool { return dups[i].ID < dups[j].ID })
	return dups, nil
}

// firstCommits gives each path the index of the first commit that holds it, oldest first.
func firstCommits(g sio.VersionControl) map[string]int {
	out := map[string]int{}
	l, _ := g.Log("HEAD")
	for i := len(l) - 1; i >= 0; i-- {
		for _, p := range l[i].Files {
			if _, ok := out[p]; !ok {
				out[p] = len(l) - 1 - i
			}
		}
	}
	return out
}

func rank(age map[string]int, p string) int {
	if a, ok := age[p]; ok {
		return a
	}
	return int(^uint(0) >> 1) // not committed: the newest
}

func sortedKeys(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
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
func TakenPrefix(f sio.Files, id string) bool {
	pre, body, ok := strings.Cut(NormalID(id), "-")
	if !ok || !prefixForm(pre) || !isBody(body) || len(body) < 5 {
		return false
	}
	known, err := projectPrefixes(f)
	if err != nil {
		return false
	}
	_, ok = known[pre]
	return ok
}
