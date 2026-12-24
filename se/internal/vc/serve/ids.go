package serve

// The ID service (VC2.5, DEC-U85): unique IDs for a known prefix, atomic and offline. An ID is the prefix, a dash
// and a random body in Crockford base32. It is checked against every ID the machine knows: the working tree and
// all local branches. Two machines that never met can draw one ID; the check chk-025 finds it when they merge.

import (
	"crypto/rand"
	"errors"
	"io"
	"maps"
	"path"
	"slices"
	"strconv"
	"strings"
	"sync"

	"go.yaml.in/yaml/v3"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/vcs/gitwords"
	"se/internal/msg"
	"se/internal/vc"
)

// crockford is the alphabet of an ID's body: no I, L, O or U.
const crockford = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

// MaxTake is the most IDs one take gives.
const MaxTake = 100

// ledgerHead is the first line of the ledger.
const ledgerHead = "# The IDs that se id gave on this machine (VC2.6). Machine-local: never committed."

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
	if !vc.PrefixForm(prefix) {
		return nil, msg.Refuse(errid.VcIdPrefix, "the prefix "+strconv.Quote(prefix)+" has the wrong form",
			"a prefix is 1 to 4 letters", "use a prefix such as REQ or D")
	}
	if n < 1 || n > MaxTake {
		return nil, msg.Refuse(errid.VcIdCount, "a take of "+strconv.Itoa(n)+" IDs", "a take gives 1 to "+strconv.Itoa(MaxTake)+" IDs",
			"ask for 1 to "+strconv.Itoa(MaxTake)+" IDs")
	}
	t := w.IDs
	if t == nil {
		t = NewIDs() // no IDs handed in: this take alone is atomic
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	prefixes, err := vc.ProjectPrefixes(w.Files)
	if err != nil {
		return nil, err
	}
	if _, ok := prefixes[prefix]; !ok {
		if description == "" {
			return nil, msg.Refuse(errid.VcIdNew, "the prefix "+prefix+" is not known", "a new prefix comes with a description",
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
		return nil, msg.Refuse(errid.VcIdIndex, "this take has no item index", "the item index says the IDs that the working tree uses",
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
				return nil, msg.Refuse(errid.VcIdRandom, "no random source: "+firstLine(err), "an ID is drawn at random", "check the system")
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
	_, err = w.Files.Head(vc.Ledger, ledgerHead, vc.ModuleName)
	for i := 0; err == nil && i < len(out); i++ {
		err = w.Files.Append(vc.Ledger, out[i], vc.ModuleName)
	}
	if err != nil {
		return nil, msg.Refuse(errid.VcIdLedger, "the ledger "+vc.Ledger+" cannot be written: "+firstLine(err), "Take records each ID it gives",
			"check the folder .se of the project")
	}
	return out, nil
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

// addPrefix adds the dotted key ids.prefixes.<prefix> to the end of se.yaml (U7). The calling step commits it.
func addPrefix(w Workspace, prefix, description string) error {
	if !sio.IsProject(w.Files) { // SE writes nothing into the se.yaml of another tool (C13)
		return msg.Refuse(errid.VcIdNew, "the prefix "+prefix+" is new, and this repository is no SE project", "an SE project keeps its new prefixes in "+vc.SettingsFile,
			"run se new to make it one, or use a prefix of SE")
	}
	v, err := yaml.Marshal(description)
	if err != nil {
		return err
	}
	line := vc.PrefixKeys + prefix + ": " + strings.TrimSpace(string(v)) + "\n"
	err = w.Files.Update(vc.SettingsFile, w.By, func(old []byte) ([]byte, error) {
		return sio.AddKeys(old, line)
	})
	if err != nil {
		return msg.Refuse(errid.StateWrite, "the prefix "+prefix+" cannot be added to "+vc.SettingsFile+": "+firstLine(err),
			"a new prefix is kept in "+vc.SettingsFile, "call with the owner of "+vc.SettingsFile+", or add the prefix there")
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
// (vc.Ledger) and those of the local branches. git is false where there is no repository, so no index and no branch.
func known(w Workspace) (ids map[string]bool, git bool, err error) {
	out, err := vc.Taken(w.Files)
	if err != nil {
		return nil, false, err
	}
	if out == nil {
		out = map[string]bool{}
	}
	tips, err := w.VCS.Tips()
	if err != nil {
		if _, no := w.VCS.Untracked(); gitwords.None(no) {
			return out, false, nil
		}
		return nil, true, msg.Refuse(errid.VcGit, "the branches cannot be read: "+firstLine(err), "an ID is unique in every local branch",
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
			return msg.Refuse(errid.VcGit, "the branch "+br+" cannot be read: "+firstLine(err), "an ID is unique in every local branch",
				"check the branch with git log "+br)
		}
		for _, p := range ps {
			if id := vc.NameID(p); id != "" {
				b.ids[id] = true
			}
			if path.Ext(p) == ".md" && !here[p] {
				text, err := w.VCS.Show(tip, p)
				if err != nil && !errors.Is(err, sio.ErrNotFound) {
					return msg.Refuse(errid.VcGit, p+" of the branch "+br+" cannot be read: "+firstLine(err), "an ID is unique in every local branch",
						"check the branch with git log "+br)
				}
				if id := vc.ItemID(text); id != "" {
					b.ids[vc.NormalID(id)] = true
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
			return nil, msg.Refuse(errid.VcGit, "the working tree cannot be read: "+firstLine(err), "Git says which files changed",
				"check the repository with git status")
		}
	}
	for _, p := range ch {
		_, err := w.Files.Read(p)
		here[p] = err == nil
	}
	return here, nil
}

// TakeAsk answers one ask of ids/take (VC2.6): {prefix, n (1 by default), for}. The answer lists the IDs, one per
// line.
func TakeAsk(w Workspace, ask msg.Message) ([]msg.Message, error) {
	r, ok := ask.(*msg.Request)
	if !ok {
		return nil, msg.Refuse(errid.MsgType, "ids/take got no request", "a request message", "send a request")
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
