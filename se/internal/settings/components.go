// This file is ST1.6: the components a project needs (F11.h) and the editable mode (F11.j). It reads the
// components list of se.yaml and the editable tags of se.local.yaml, finds each component on the clone's remotes,
// chooses the release its pin admits, keeps the choice in se.lock, and gives the install plan. It installs nothing:
// only `RUNME setup` installs (IN1.8). The design is old SE's docs/components.md, in YAML (DEC-U11).

package settings

import (
	"errors"
	"fmt"
	"maps"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/api/phrase"
	"se/internal/errid"
	sio "se/internal/io/port"
	"se/internal/msg"
)

// The files of the components (DEC-U11).
const (
	// LocalFile is the clone's own file: the editable tags. Git never takes it (files.Local).
	LocalFile = sio.LocalFile
	// LockFile holds the release each pin chose. It is committed.
	LockFile = "se.lock"
	// MarkFile marks a release, or a working copy, as a component.
	MarkFile = "component.yaml"
	// Owner is the element that writes se.lock.
	Owner = ModuleName
	// self is SE: an entry of every tree, so SE's own clone can run SE from its working tree (Story 9).
	self = "se"
)

// Locked is the release a pin chose: its version, its commit and the repository it came from.
type Locked struct {
	Version string `yaml:"version"`
	Commit  string `yaml:"commit"`
	Remote  string `yaml:"remote"`
}

// Lock is the content of se.lock.
type Lock struct {
	Components map[string]Locked `yaml:"components"`
}

// Item is one component of the install plan. An editable one has Path and no Version or Commit.
type Item struct {
	Name, Version, Commit, Remote string
	Editable                      bool
	Path                          string // the working copy, absolute
	Dev, Optional                 bool
	Via                           []string // the hosts that reached the name, the root first
}

// Plan is what `RUNME setup` installs: the items sorted by name, what stops the install (Refused) and what does not
// (Warnings). Each problem has cause, expectation and remedy (Q5).
type Plan struct {
	Items    []Item
	Refused  []*msg.Refusal
	Warnings []*msg.Refusal
}

// Doors are what the plan of the components reads and writes: the files of the project, and what it asks of Git (sio.VersionControl); nil:
// the caller has none.
type Doors struct {
	Files sio.Files
	VCS   interface {
		Remotes() ([]sio.Remote, error)
		RemoteTags(url string) ([]sio.Tag, error)
		ShowRemote(url, tag, path string) ([]byte, error)
		Tracked(path string) (bool, error)
	}
}

// Components gives the install plan of the clone at root (absolute): se.lock where it meets the pins, else a new
// choice, and each editable component from its working copy. It writes nothing.
func Components(x Doors, root string) Plan {
	r, p := newResolver(x, root)
	if p != nil {
		return Plan{Refused: []*msg.Refusal{p}}
	}
	tags, probs := readLocal(x)
	r.editable = tags
	plan := r.run()
	plan.Refused = append(probs, plan.Refused...)
	return plan
}

// Editable gives the plan of the editable components of the clone at root alone: each tag of se.local.yaml that a list of
// the project, or of another editable component, names. It asks no remote.
func Editable(x Doors, root string) Plan {
	tags, probs := readLocal(x)
	r := &resolver{x: x, root: root, name: filepath.Base(filepath.FromSlash(root)), editable: tags, here: true}
	plan := Plan{}
	if len(tags) > 0 {
		plan = r.run()
	}
	plan.Refused = append(probs, plan.Refused...)
	return plan
}

// Pin resolves the pins that se.lock does not meet and writes se.lock, then gives the install plan. The editable
// tags have no effect on se.lock (C12). A tree with a refusal writes no lock.
func Pin(x Doors, root string) (Plan, error) {
	r, p := newResolver(x, root)
	if p != nil {
		return Plan{Refused: []*msg.Refusal{p}}, nil
	}
	rel := r.run()
	if len(rel.Refused) == 0 {
		l := Lock{Components: map[string]Locked{}}
		for _, it := range rel.Items {
			l.Components[it.Name] = Locked{Version: it.Version, Commit: it.Commit, Remote: it.Remote}
		}
		b, _ := yaml.Marshal(l)
		if err := x.Files.Write(LockFile, b, Owner); err != nil {
			return Plan{}, err
		}
	}
	plan := Components(x, root)
	for _, q := range rel.Refused {
		if !slices.ContainsFunc(plan.Refused, func(o *msg.Refusal) bool { return o.Cause == q.Cause }) {
			plan.Refused = append(plan.Refused, q)
		}
	}
	return plan, nil
}

// ReadLock reads se.lock; a missing file is an empty lock.
func ReadLock(f sio.Files) (Lock, error) {
	l := Lock{}
	b, err := f.Read(LockFile)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return l, err
	}
	if err == nil {
		if err := yaml.Unmarshal(b, &l); err != nil {
			return l, fmt.Errorf("%s is no YAML lock: %s", LockFile, phrase.YAMLCause(err))
		}
	}
	if l.Components == nil {
		l.Components = map[string]Locked{}
	}
	return l, nil
}

// Spec is one entry of a components list.
type Spec struct {
	Name, Version string
	Optional, Dev bool
}

// readList reads the components list of a se.yaml. where names the file in a problem. A field the list does not
// take is a problem, and the entry is skipped.
func readList(data []byte, where string) ([]Spec, []*msg.Refusal) {
	var raw struct {
		Components map[string]map[string]any `yaml:"components"`
	}
	var typed struct {
		Components map[string]struct {
			Version  string `yaml:"version"`
			Optional bool   `yaml:"optional"`
			Dev      bool   `yaml:"dev"`
		} `yaml:"components"`
	}
	bad := func(cause string) []*msg.Refusal {
		return []*msg.Refusal{msg.Refuse(errid.SettingsComponentList, where+": "+cause,
			"components: {<name>: {version: <pin>, optional: <bool>, dev: <bool>}}",
			"fix the components list of "+where)}
	}
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, bad(phrase.YAMLCause(err))
	}
	if err := yaml.Unmarshal(data, &typed); err != nil {
		return nil, bad(phrase.YAMLCause(err))
	}
	var out []Spec
	var probs []*msg.Refusal
	for _, name := range slices.Sorted(maps.Keys(raw.Components)) {
		if name == self { // SE's own ports and settings, and no component that the project asks for
			continue
		}
		if _, file := raw.Components[name]["sha256"]; file { // a tool file, which the module toolfile reads
			continue
		}
		ok := true
		for _, f := range slices.Sorted(maps.Keys(raw.Components[name])) {
			switch f {
			case "version", "optional", "dev":
			case "remote", "path", "trust": // of a module with templates (sedoc.Component)
			case "editable":
				ok = false
				probs = append(probs, msg.Refuse(errid.SettingsLocalEditable,
					where+" tags "+name+" editable",
					"the editable tag is per clone: it goes into "+LocalFile+", which Git never takes",
					"move editable of "+name+" from "+where+" to "+LocalFile))
			default:
				ok = false
				probs = append(probs, bad("the entry "+name+" has the field "+f)...)
			}
		}
		e := typed.Components[name]
		if ok && e.Version == "" {
			ok = false
			probs = append(probs, bad("the entry "+name+" has no version (its pin)")...)
		}
		if ok {
			out = append(out, Spec{Name: name, Version: e.Version, Optional: e.Optional, Dev: e.Dev})
		}
	}
	return out, probs
}

// readLocal reads the editable tags of se.local.yaml: name to the path as written. It holds nothing else (C11).
func readLocal(x Doors) (map[string]string, []*msg.Refusal) {
	data, err := x.Files.Read(LocalFile)
	if errors.Is(err, sio.ErrNotFound) {
		return nil, nil
	}
	only := "only components.<name>.editable: <path> (the per-clone tags)"
	if err != nil {
		return nil, []*msg.Refusal{msg.Refuse(errid.SettingsFileUnreadable, LocalFile+" cannot be read: "+err.Error(), LocalFile+
			" is readable", "check the file's rights; until then every component comes from its release")}
	}
	if x.VCS == nil { // the caller has no Git: the setup, which has it, refuses a tracked file
	} else if tracked, err := x.VCS.Tracked(LocalFile); err == nil && tracked {
		return nil, []*msg.Refusal{msg.Refuse(errid.SettingsLocalTracked, "Git tracks "+LocalFile,
			LocalFile+" is per clone and never committed: its paths are true on one machine only",
			"git rm --cached "+LocalFile+", add it to .gitignore, and commit that")}
	}
	var top map[string]any
	if err := yaml.Unmarshal(data, &top); err != nil {
		return nil, []*msg.Refusal{msg.Refuse(errid.SettingsFileForm, LocalFile+" is no YAML map: "+phrase.YAMLCause(err), LocalFile+
			" holds "+only, "fix the line the cause names in "+LocalFile)}
	}
	tags := map[string]string{}
	var probs []*msg.Refusal
	for _, k := range slices.Sorted(maps.Keys(top)) {
		if k != "components" {
			probs = append(probs, msg.Refuse(errid.SettingsLocalKey, LocalFile+" sets "+k, LocalFile+" holds "+only,
				"move "+k+" to "+ProjectFile+" (or set it for this chat with cfg set), and remove it from "+LocalFile))
			continue
		}
		comps, _ := top[k].(map[string]any)
		for _, name := range slices.Sorted(maps.Keys(comps)) {
			entry, _ := comps[name].(map[string]any)
			for _, f := range slices.Sorted(maps.Keys(entry)) {
				if f != "editable" {
					probs = append(probs, msg.Refuse(errid.SettingsLocalKey, LocalFile+": the entry "+name+" has the field "+f,
						LocalFile+" holds "+only,
						"set "+f+" of "+name+" in "+ProjectFile+", and remove it from "+LocalFile))
				}
			}
			p, ok := entry["editable"].(string)
			if !ok || p == "" {
				if _, has := entry["editable"]; has || len(entry) == 0 {
					probs = append(probs, msg.Refuse(errid.SettingsLocalPath, LocalFile+": the entry "+name+" has no path",
						"editable: <path> of the working copy", "write the path, or remove the entry "+name))
				}
				continue
			}
			tags[name] = p
		}
	}
	return tags, probs
}

// use is one pin on a name, from one place of the tree.
type use struct {
	pin  pin
	text string
	via  []string
}

func (u use) path(name string) string { return strings.Join(append(slices.Clone(u.via), name), " > ") }

// choice is what a name of the tree got.
type choice struct {
	item    Item
	v       version
	uses    []use
	missing bool // found nowhere, or its working copy was refused
}

// resolver resolves one tree. A run starts again when a name needs a release that every pin admits (C5).
type resolver struct {
	x        Doors
	root     string
	name     string       // the root's name: the base of its folder
	remotes  []sio.Remote // origin first, then the others in Git's order
	lock     Lock
	editable map[string]string // name to the path as written; nil for se.lock's run
	tags     map[string]tagsOf // by url
	extra    map[string][]use  // pins a name must also meet, from an earlier run
	here     bool              // take the editable components alone: a released one is left out, and no remote is asked
	chosen   map[string]*choice
	plan     Plan
}

type tagsOf struct {
	tags []sio.Tag
	err  error
}

func newResolver(x Doors, root string) (*resolver, *msg.Refusal) {
	rs, err := x.VCS.Remotes()
	if err != nil {
		return nil, msg.Refuse(errid.SettingsComponentRemotes, "the remotes cannot be read: "+firstLine(err),
			"a clone with Git remotes: components are found on them", "run setup in a Git clone")
	}
	slices.SortStableFunc(rs, func(a, b sio.Remote) int {
		switch {
		case a.Name == "origin" && b.Name != "origin":
			return -1
		case b.Name == "origin" && a.Name != "origin":
			return 1
		}
		return 0
	})
	lock, err := ReadLock(x.Files)
	if err != nil {
		return nil, msg.Refuse(errid.SettingsComponentLock, firstLine(err), LockFile+" as Pin writes it",
			"remove "+LockFile+" and run setup again: it chooses each release again")
	}
	return &resolver{x: x, root: root, name: filepath.Base(filepath.FromSlash(root)), remotes: rs, lock: lock,
		tags: map[string]tagsOf{}, extra: map[string][]use{}}, nil
}

// run resolves the root's list, with the editable tags when the resolver has them.
func (r *resolver) run() Plan {
	data, err := r.x.Files.Read(ProjectFile)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return Plan{Refused: []*msg.Refusal{msg.Refuse(errid.SettingsFileUnreadable, ProjectFile+" cannot be read: "+err.Error(),
			ProjectFile+" at the top of the project is readable", "check the file's rights")}}
	}
	list, probs := readList(data, ProjectFile)
	for range 20 { // each start again adds a pin to a name, so it ends; 20 is far above a real tree
		r.chosen, r.plan = map[string]*choice{}, Plan{}
		if !r.walk(list, []string{r.name}, true) {
			break
		}
	}
	r.tagsNotMet()
	for _, n := range slices.Sorted(maps.Keys(r.chosen)) {
		if c := r.chosen[n]; !c.missing {
			r.plan.Items = append(r.plan.Items, c.item)
		}
	}
	r.plan.Refused = append(probs, r.plan.Refused...)
	return r.plan
}

// walk resolves one list of the tree. It answers true when the run must start again.
func (r *resolver) walk(list []Spec, via []string, isRoot bool) bool {
	for _, s := range list {
		if (s.Dev && !isRoot) || slices.Contains(via, s.Name) { // C4; a name on the path is that host itself
			continue
		}
		p, err := parsePin(s.Version)
		if err != nil {
			r.refuse(errid.SettingsComponentPin, via[len(via)-1]+" pins "+s.Name+" to "+s.Version+": "+err.Error(),
				"a pin as ^1.4, ~1.4.2, 1.4, 1.4.2 or >=1.2,<2", "fix the pin of "+s.Name)
			continue
		}
		u := use{pin: p, text: s.Version, via: slices.Clone(via)}
		if c, ok := r.chosen[s.Name]; ok {
			c.uses = append(c.uses, u)
			if c.missing || c.item.Editable || p.admits(c.v) {
				continue
			}
			if r.common(s.Name, c) {
				r.extra[s.Name] = slices.Clone(c.uses)
				return true
			}
			first := c.uses[0]
			r.refuse(errid.SettingsComponentConflict, fmt.Sprintf("%s: no release fits every pin: %s wants %s, %s wants %s", s.Name,
				first.path(s.Name), first.text, u.path(s.Name), u.text),
				"one version per name: a name the tree reaches twice has one release that every pin admits",
				"change one of the two pins so that one release of "+s.Name+" fits both")
			continue
		}
		if path, ok := r.editable[s.Name]; ok {
			if r.fromWorkingCopy(s, u, path) {
				return true
			}
			continue
		}
		if r.here {
			continue
		}
		c := &choice{uses: []use{u}, item: Item{Name: s.Name, Dev: s.Dev, Optional: s.Optional, Via: u.via}}
		r.chosen[s.Name] = c
		pins := append([]use{u}, r.extra[s.Name]...)
		if l, ok := r.lock.Components[s.Name]; ok && admitsAll(pins, l.Version) {
			c.item.Version, c.item.Commit, c.item.Remote = l.Version, l.Commit, l.Remote
		} else if !r.find(c, pins) {
			c.missing = true
			continue
		}
		c.v, _ = parseVersion("v" + c.item.Version)
		deps, err := r.x.VCS.ShowRemote(c.item.Remote, "v"+c.item.Version, ProjectFile)
		if err != nil && !errors.Is(err, sio.ErrNotFound) {
			r.refuse(errid.SettingsComponentRelease, s.Name+" v"+c.item.Version+": its "+ProjectFile+" cannot be read from "+c.item.Remote+": "+firstLine(err),
				"the release se.lock or the pin names can be read", "check the remote; or remove "+s.Name+" from "+LockFile)
			continue
		}
		sub, probs := readList(deps, s.Name+" v"+c.item.Version+"'s "+ProjectFile)
		r.plan.Refused = append(r.plan.Refused, probs...)
		if r.walk(sub, append(slices.Clone(via), s.Name), false) {
			return true
		}
	}
	return false
}

// fromWorkingCopy puts the component from its working copy into the plan, and walks its own list (C13).
func (r *resolver) fromWorkingCopy(s Spec, u use, written string) bool {
	abs := r.abs(written)
	c := &choice{uses: []use{u}, item: Item{Name: s.Name, Editable: true, Path: abs, Dev: s.Dev,
		Optional: s.Optional, Via: u.via}}
	r.chosen[s.Name] = c
	if !r.checkWorkingCopy(s.Name, written, abs) {
		c.missing = true
		return false
	}
	if abs == filepath.ToSlash(r.root) { // the root itself (SE in its own clone): its list is the root's
		return false
	}
	data, err := r.x.Files.Read(abs + "/" + ProjectFile)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		r.refuse(errid.SettingsComponentCopy, s.Name+" (editable "+written+"): its "+ProjectFile+" cannot be read: "+err.Error(),
			"the working copy is readable", "check the folder's rights")
		return false
	}
	sub, probs := readList(data, s.Name+" (editable "+written+")'s "+ProjectFile)
	r.plan.Refused = append(r.plan.Refused, probs...)
	return r.walk(sub, append(slices.Clone(u.via), s.Name+" (editable "+written+")"), false)
}

// checkWorkingCopy checks that the path holds the mark of the component name (C15). There is no quiet release.
func (r *resolver) checkWorkingCopy(name, written, abs string) bool {
	remedy := "fix the path of " + name + " in " + LocalFile + ", or remove its tag there to use the release"
	b, err := r.x.Files.Read(abs + "/" + MarkFile)
	var mark struct {
		Name string `yaml:"name"`
	}
	switch {
	case errors.Is(err, sio.ErrNotFound):
		r.refuse(errid.SettingsComponentCopy, name+" is editable from "+written+", which holds no "+MarkFile+" (the folder is missing, or it is no component)",
			"the working copy of "+name+" at the path, with its "+MarkFile, remedy)
	case err != nil:
		r.refuse(errid.SettingsComponentCopy, name+" is editable from "+written+", which cannot be read: "+err.Error(),
			"a working copy that SE can read", remedy)
	case yaml.Unmarshal(b, &mark) != nil || mark.Name != name:
		r.refuse(errid.SettingsComponentCopy, name+" is editable from "+written+", whose "+MarkFile+" names "+strconv.Quote(mark.Name),
			"the working copy of "+name+": its "+MarkFile+" names "+name, remedy)
	default:
		return true
	}
	return false
}

// tagsNotMet handles the editable tags that the tree did not reach: SE itself is an entry of every tree (C14);
// any other is refused.
func (r *resolver) tagsNotMet() {
	for _, name := range slices.Sorted(maps.Keys(r.editable)) {
		if _, ok := r.chosen[name]; ok {
			continue
		}
		if name == self {
			r.fromWorkingCopy(Spec{Name: self}, use{via: []string{r.name}}, r.editable[name])
			continue
		}
		r.refuse(errid.SettingsComponentUnused, LocalFile+" tags "+name+" editable, but no components list of the tree names "+name,
			"an editable tag replaces a component the tree needs",
			"add "+name+" to the components of "+ProjectFile+", or remove its tag from "+LocalFile)
	}
}

func (r *resolver) abs(written string) string {
	p := filepath.ToSlash(written)
	if !path.IsAbs(p) && !sio.Drive(p) {
		p = path.Join(filepath.ToSlash(r.root), p)
	}
	return path.Clean(p)
}

// find looks for the component on each remote's owner, origin first; the first owner with a marked release that
// every pin admits wins (C1). Found nowhere: a refusal for a required one, a warning for an optional one (C7).
func (r *resolver) find(c *choice, pins []use) bool {
	name := c.item.Name
	var tried []string
	seen := map[string]bool{}
	for _, rm := range r.remotes {
		url := sibling(rm.URL, name)
		if seen[url] {
			continue
		}
		seen[url] = true
		ts, err := r.remoteTags(url)
		if err != nil {
			tried = append(tried, rm.Name+" ("+url+"): "+firstLine(err))
			continue
		}
		if v, t, ok := r.best(url, name, ts, pins); ok {
			c.item.Version, c.item.Commit, c.item.Remote = v, t.ID, url
			return true
		}
		tried = append(tried, rm.Name+" ("+url+"): no marked release fits "+pinsText(pins))
	}
	if len(tried) == 0 {
		tried = append(tried, "the clone has no remote")
	}
	cause := name + " (" + pinsText(pins) + ", from " + strings.Join(append(slices.Clone(c.item.Via), name), " > ") +
		") is found on no remote's owner: " + strings.Join(tried, "; ")
	exp := "a repository named " + name + " beside a remote's repository, with a release v<major>.<minor>.<patch> that holds " +
		MarkFile + " and that the pin admits"
	remedy := "git remote add <name> <the url of any repository of an owner that has " + name + ">"
	if c.item.Optional {
		r.plan.Warnings = append(r.plan.Warnings, msg.Refuse(errid.SettingsComponentNotFound, cause, exp,
			remedy+"; "+name+" is optional, so SE works without it"))
	} else {
		r.refuse(errid.SettingsComponentNotFound, cause, exp, remedy)
	}
	return false
}

// common says whether the repository of the chosen release has one that every pin on the name admits.
func (r *resolver) common(name string, c *choice) bool {
	ts, err := r.remoteTags(c.item.Remote)
	if err != nil {
		return false
	}
	if len(r.extra[name]) >= len(c.uses) { // this run had these pins already
		return false
	}
	_, _, ok := r.best(c.item.Remote, name, ts, c.uses)
	return ok
}

// best gives the newest release of the tags that every pin admits and that carries the mark of name (C1, C4).
func (r *resolver) best(url, name string, ts []sio.Tag, pins []use) (string, sio.Tag, bool) {
	type rel struct {
		v version
		t sio.Tag
	}
	var rels []rel
	for _, t := range ts {
		if v, ok := parseVersion(t.Name); ok && admitsAll(pins, v.String()) {
			rels = append(rels, rel{v, t})
		}
	}
	slices.SortFunc(rels, func(a, b rel) int { return slices.Compare(b.v[:], a.v[:]) })
	for _, x := range rels {
		b, err := r.x.VCS.ShowRemote(url, x.t.Name, MarkFile)
		var mark struct {
			Name string `yaml:"name"`
		}
		if err == nil && yaml.Unmarshal(b, &mark) == nil && mark.Name == name {
			return x.v.String(), x.t, true
		}
	}
	return "", sio.Tag{}, false
}

func (r *resolver) remoteTags(url string) ([]sio.Tag, error) {
	t, ok := r.tags[url]
	if !ok {
		t.tags, t.err = r.x.VCS.RemoteTags(url)
		r.tags[url] = t
	}
	return t.tags, t.err
}

func (r *resolver) refuse(id errid.ID, cause, exp, remedy string) {
	r.plan.Refused = append(r.plan.Refused, msg.Refuse(id, cause, exp, remedy))
}

func admitsAll(pins []use, v string) bool {
	sv, ok := parseVersion("v" + v)
	return ok && !slices.ContainsFunc(pins, func(u use) bool { return !u.pin.admits(sv) })
}

func pinsText(pins []use) string {
	var out []string
	for _, u := range pins {
		if !slices.Contains(out, u.text) {
			out = append(out, u.text)
		}
	}
	return strings.Join(out, " and ")
}

// sibling gives the address of the repository name beside the repository at url: the last part of the address
// replaced, its .git kept (old SE's finding, step 3).
func sibling(url, name string) string {
	u := strings.TrimRight(url, "/\\")
	suffix := ""
	if strings.HasSuffix(u, ".git") {
		u, suffix = strings.TrimSuffix(u, ".git"), ".git"
	}
	return u[:strings.LastIndexAny(u, "/\\:")+1] + name + suffix
}

func firstLine(err error) string {
	l, _, _ := strings.Cut(strings.TrimSpace(err.Error()), "\n")
	return l
}

// version is a release version: major, minor, patch.
type version [3]int

func (v version) String() string { return fmt.Sprintf("%d.%d.%d", v[0], v[1], v[2]) }

// parseVersion reads a release tag v<major>.<minor>.<patch>.
func parseVersion(tag string) (version, bool) {
	s, ok := strings.CutPrefix(tag, "v")
	if !ok {
		return version{}, false
	}
	v, n, err := partial(s)
	return v, err == nil && n == 3
}

// partial reads 1 to 3 dotted numbers, an optional v first; the missing ones are 0. n is how many were given.
func partial(s string) (version, int, error) {
	var v version
	parts := strings.Split(strings.TrimPrefix(strings.TrimSpace(s), "v"), ".")
	if len(parts) > 3 {
		return v, 0, fmt.Errorf("%q has more than three numbers", s)
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 || p != strconv.Itoa(n) {
			return v, 0, fmt.Errorf("%q is no version", s)
		}
		v[i] = n
	}
	return v, len(parts), nil
}

// bound is one comparison of a pin: op is one of >=, >, <=, <, =.
type bound struct {
	op string
	v  version
}

// pin is a range of release versions: every bound holds (old SE's docs/modules.md, "version").
type pin []bound

// parsePin reads ^1.4 (1.4.0 up to 2.0.0), ~1.4.2 (up to 1.5.0), 1.4 (any 1.4.x), 1.4.2 (exactly) and >=1.2,<2.
func parsePin(s string) (pin, error) {
	var out pin
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			return nil, fmt.Errorf("an empty pin")
		}
		var op string
		for _, o := range []string{">=", "<=", ">", "<", "=", "^", "~"} {
			if rest, ok := strings.CutPrefix(part, o); ok {
				op, part = o, rest
				break
			}
		}
		v, n, err := partial(part)
		if err != nil {
			return nil, err
		}
		next := func(i int) version { // the first version above v at the place i
			w := v
			w[i]++
			for j := i + 1; j < 3; j++ {
				w[j] = 0
			}
			return w
		}
		switch op {
		case "^":
			i := 0
			for i < n-1 && v[i] == 0 {
				i++
			}
			out = append(out, bound{">=", v}, bound{"<", next(i)})
		case "~":
			out = append(out, bound{">=", v}, bound{"<", next(min(1, n-1))})
		case "":
			if n == 3 {
				out = append(out, bound{"=", v})
			} else {
				out = append(out, bound{">=", v}, bound{"<", next(n - 1)})
			}
		default:
			out = append(out, bound{op, v})
		}
	}
	return out, nil
}

func (p pin) admits(v version) bool {
	for _, b := range p {
		c := slices.Compare(v[:], b.v[:])
		ok := map[string]bool{">=": c >= 0, ">": c > 0, "<=": c <= 0, "<": c < 0, "=": c == 0}[b.op]
		if !ok {
			return false
		}
	}
	return len(p) > 0
}
