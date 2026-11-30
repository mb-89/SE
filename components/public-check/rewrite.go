package publiccheck

// The one-time history rewrite, `se public-check rewrite --repo <clone>`: it rewrites a fresh
// clone's history once so no commit or tag carries an address or a foreign identity.
//
// Every branch of the clone's origin gets a local branch first; then every local branch and tag
// is rewritten in place, commit by commit in topological order (`git commit-tree`, through kern's
// git door, which takes no stream on stdin):
//
//   - every author, committer and annotated tag's tagger becomes the project identity (se.toml
//     [project] identity, or the machine's public_identity), name and address alike, GitHub's
//     web-flow committer included, so no account login remains; dates stay;
//   - every commit and tag message loses its attribution trailers and its tracker references, with
//     the commit gates' own detectors, and every body line that holds an e-mail address, with the
//     public list's email-address term read without its accept filter, so service and noreply
//     addresses go too; an address in the subject line is cut out of it;
//   - signatures go, as a rewritten commit's or tag's is void; every tag moves to its commit's
//     rewritten commit; trees and tag names stay, so each rewritten branch carries its old tree.
//
// Before and after, it counts the addresses in every identity and message of the branches and
// tags, per place and kind, and the identities other than the project's; it prints counts and
// labels only, never an address. It writes the commit map (`<old> <new>` per line) to
// `<git dir>/rewrite-commit-map` and prints each branch's old and new head, the tags moved and the
// .public-check-allow commit entries left stale at each branch tip. It refuses a shallow, bare or
// changed clone and pushes nothing. Exit code 0 rewritten with no address or foreign identity left,
// 1 rewritten but some remain, 2 setup error.

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/dlclark/regexp2"

	"kern/v4/git"
)

// MapFile is the commit map's name in the clone's git directory.
const MapFile = "rewrite-commit-map"

var (
	identityLine = regexp.MustCompile(`^(.*?) ?<([^>]*)> (\S+ \S+)$`)
	givenIdent   = regexp.MustCompile(`^(.+?) <([^<>]+)>$`)
	blankRuns    = regexp.MustCompile(`\n{3,}`)
	// A reference and the punctuation that only existed for it: "(#5)", "#5, ", ", #5", then "#5".
	referenceForms = []*regexp2.Regexp{
		regexp2.MustCompile(`[ \t]*\([ \t]*(?:`+TrackerReference+`)[ \t]*\)`, 0),
		regexp2.MustCompile(`(?:`+TrackerReference+`)[ \t]*,[ \t]*`, 0),
		regexp2.MustCompile(`[ \t]*,[ \t]*(?:`+TrackerReference+`)`, 0),
		regexp2.MustCompile(`[ \t]*(?:`+TrackerReference+`)`, 0),
	}
	subjectAddress = mustSubjectAddress()
	trailerLine    = regexp2.MustCompile(`^[ \t]*(co-authored-by|claude-session)[ \t]*:`, regexp2.IgnoreCase)
)

// mustSubjectAddress is an address cut out of a subject line, with the brackets and the space that
// only existed for it: the public list's email-address term, whose every match counts.
func mustSubjectAddress() *regexp2.Regexp {
	for _, p := range Generic {
		if p.Label == "email-address" {
			return regexp2.MustCompile(`[ \t]*<?(?:`+strings.TrimPrefix(p.Regex.String(), "(?i)")+`)>?`, regexp2.IgnoreCase)
		}
	}
	panic("the public list holds no email-address term")
}

func replaceAll(re *regexp2.Regexp, text string) string {
	out, err := re.Replace(text, "", -1, -1)
	if err != nil {
		return text
	}
	return out
}

// CleanMessage is message without attribution trailers, tracker references and e-mail addresses,
// with the number of each removed; an untouched message comes back as it was. A body line that
// holds an address is dropped; an address in the subject line is cut out of it.
func CleanMessage(message string) (string, int, int, int) {
	trailers, references, found := len(AttributionTrailers(message)), len(TrackerReferences(message)), len(Emails(message))
	if trailers == 0 && references == 0 && found == 0 {
		return message, 0, 0, 0
	}
	var cleaned []string
	for number, line := range strings.Split(message, "\n") {
		if ok, _ := trailerLine.MatchString(line); ok {
			continue
		}
		if len(Emails(line)) > 0 {
			if number > 0 {
				continue
			}
			line = strings.TrimRight(replaceAll(subjectAddress, line), " \t\n\r\v\f")
		}
		if len(TrackerReferences(line)) > 0 {
			for _, form := range referenceForms {
				line = replaceAll(form, line)
			}
			line = strings.TrimRight(line, " \t\n\r\v\f")
		}
		cleaned = append(cleaned, line)
	}
	text := strings.Trim(blankRuns.ReplaceAllString(strings.Join(cleaned, "\n"), "\n\n"), "\n")
	return text + "\n", trailers, references, found
}

// rawObject is a commit or tag object as git cat-file prints it: its header lines and message.
type rawObject struct {
	headers []string // each header with its continuation lines joined by "\n"
	message string
}

func parseObject(raw string) rawObject {
	head, message, _ := strings.Cut(raw, "\n\n")
	var headers []string
	for _, line := range strings.Split(head, "\n") {
		if strings.HasPrefix(line, " ") && len(headers) > 0 {
			headers[len(headers)-1] += "\n" + line
			continue
		}
		headers = append(headers, line)
	}
	return rawObject{headers, message}
}

func (o rawObject) values(key string) []string {
	var found []string
	for _, header := range o.headers {
		if name, value, _ := strings.Cut(header, " "); name == key {
			found = append(found, value)
		}
	}
	return found
}

func (o rawObject) value(key string) string {
	if v := o.values(key); len(v) > 0 {
		return v[0]
	}
	return ""
}

// person is an identity line's parts: name, address and when.
type person struct{ name, email, when string }

func parsePerson(value string) (person, error) {
	m := identityLine.FindStringSubmatch(value)
	if m == nil {
		return person{}, setup("cannot read the identity line %q", value)
	}
	return person{m[1], m[2], m[3]}, nil
}

// withoutSignature is a tag message without the signature an annotated tag carries after it.
func withoutSignature(message string) string {
	for _, marker := range []string{"-----BEGIN PGP SIGNATURE-----", "-----BEGIN SSH SIGNATURE-----", "-----BEGIN SIGNED MESSAGE-----"} {
		if i := strings.Index(message, marker); i >= 0 {
			return message[:i]
		}
	}
	return message
}

// Counts is what a rewrite changed.
type Counts struct {
	Commits, Tags, Trailers, TrailerCommits, References, ReferenceCommits int
	Addresses, AddressCommits, IdentityCommits                            int
}

func (c *Counts) message(text string) string {
	cleaned, trailers, references, found := CleanMessage(text)
	c.Trailers += trailers
	c.References += references
	c.Addresses += found
	if trailers > 0 {
		c.TrailerCommits++
	}
	if references > 0 {
		c.ReferenceCommits++
	}
	if found > 0 {
		c.AddressCommits++
	}
	return cleaned
}

// Census is the addresses in a history's identities and messages, and its foreign identities.
type Census struct {
	Commits, Tags, Carriers, Foreign int
	Found                            map[[2]string]int // (place, kind) -> addresses
}

var (
	places = []string{"author", "committer", "tagger", "commit-message", "tag-message"}
	kinds  = []string{"personal", "github-noreply", "other"}
)

// Total is every address the census counted.
func (c Census) Total() int {
	total := 0
	for _, n := range c.Found {
		total += n
	}
	return total
}

// Lines is the census as printed lines: counts and labels only, never an address.
func (c Census) Lines(label string) []string {
	var found []string
	for _, place := range places {
		for _, kind := range kinds {
			if n := c.Found[[2]string{place, kind}]; n > 0 {
				found = append(found, fmt.Sprintf("%s %s %d", place, kind, n))
			}
		}
	}
	listed := strings.Join(found, ", ")
	if listed == "" {
		listed = "none"
	}
	return []string{
		fmt.Sprintf("rewrite-history: %s: %d commits, %d annotated tags; %d addresses in %d of them; %d identities other than the project's",
			label, c.Commits, c.Tags, c.Total(), c.Carriers, c.Foreign),
		"rewrite-history: " + label + ": addresses by place and kind: " + listed,
	}
}

// count adds one commit's or tag's identities (role, person) and message to the census.
func (c *Census) count(kind string, identities [][2]string, ids []person, message string, wanted person) {
	carried := false
	for i, role := range identities {
		p := ids[i]
		if p.name != wanted.name || p.email != wanted.email {
			c.Foreign++
		}
		for _, e := range Emails(p.email + " " + p.name) {
			c.Found[[2]string{role[0], e.Kind}]++
			carried = true
		}
	}
	for _, e := range Emails(message) {
		c.Found[[2]string{kind + "-message", e.Kind}]++
		carried = true
	}
	if carried {
		c.Carriers++
	}
}

// Rewriter is one rewrite of the clone at Dir.
type Rewriter struct {
	Dir      string
	Ctx      context.Context
	Identity person
	scratch  string
}

func (r *Rewriter) git(args ...string) (string, error) {
	return r.gitEnv(nil, args...)
}

func (r *Rewriter) gitEnv(env []string, args ...string) (string, error) {
	ctx := r.Ctx
	if ctx == nil {
		ctx = context.Background()
	}
	out, err := git.RunEnv(ctx, r.Dir, env, args...)
	if err != nil {
		return out, setup("git %s failed in %s: %v", strings.Join(args, " "), r.Dir, err)
	}
	return out, nil
}

func (r *Rewriter) checkFresh() error {
	if out, err := r.git("rev-parse", "--is-bare-repository"); err != nil {
		return err
	} else if strings.TrimSpace(out) == "true" {
		return setup("%s is a bare repository; rewrite a fresh clone with a working tree", r.Dir)
	}
	if out, err := r.git("rev-parse", "--is-shallow-repository"); err != nil {
		return err
	} else if strings.TrimSpace(out) == "true" {
		return setup("%s is a shallow clone, whose history the rewrite cannot see; run git -C %s fetch --unshallow --tags, or clone it again in full", r.Dir, r.Dir)
	}
	if out, err := r.git("status", "--porcelain", "--untracked-files=no"); err != nil {
		return err
	} else if strings.TrimSpace(out) != "" {
		return setup("%s has local changes; rewrite a fresh clone", r.Dir)
	}
	return nil
}

// refs is each local branch and tag with the commit it names (an annotated tag peeled).
func (r *Rewriter) refs() (map[string]string, error) {
	out, err := r.git("for-each-ref", "--format=%(refname) %(objectname) %(*objectname)", "refs/heads", "refs/tags")
	if err != nil {
		return nil, err
	}
	named := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		words := strings.Fields(line)
		if len(words) >= 2 {
			named[words[0]] = words[len(words)-1]
		}
	}
	return named, nil
}

// trackOrigin gives every branch of origin that has none a local branch at it.
func (r *Rewriter) trackOrigin() ([]string, error) {
	out, err := r.git("for-each-ref", "--format=%(refname)", "refs/remotes/origin")
	if err != nil {
		return nil, err
	}
	local, err := r.refs()
	if err != nil {
		return nil, err
	}
	var created []string
	for _, name := range strings.Fields(out) {
		branch := strings.TrimPrefix(name, "refs/remotes/origin/")
		if _, ok := local["refs/heads/"+branch]; branch != "HEAD" && !ok {
			if _, err := r.git("branch", "-q", branch, name); err != nil {
				return nil, err
			}
			created = append(created, branch)
		}
	}
	sort.Strings(created)
	return created, nil
}

// tagObject is an annotated tag: its ref, its own sha and the object it names.
type tagObject struct{ ref, sha, object, kind string }

func (r *Rewriter) tags() ([]tagObject, error) {
	out, err := r.git("for-each-ref", "--format=%(refname) %(objecttype) %(objectname) %(*objectname) %(*objecttype)", "refs/tags")
	if err != nil {
		return nil, err
	}
	var tags []tagObject
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		words := strings.Fields(line)
		if len(words) == 5 && words[1] == "tag" {
			tags = append(tags, tagObject{words[0], words[2], words[3], words[4]})
		}
	}
	return tags, nil
}

func (r *Rewriter) commits() ([]string, error) {
	out, err := r.git("rev-list", "--topo-order", "--reverse", "--branches", "--tags")
	return strings.Fields(out), err
}

func (r *Rewriter) object(kind, sha string) (rawObject, error) {
	out, err := r.git("cat-file", kind, sha)
	return parseObject(out), err
}

// census counts every local branch's and tag's commits and annotated tags.
func (r *Rewriter) census() (Census, error) {
	c := Census{Found: map[[2]string]int{}}
	shas, err := r.commits()
	if err != nil {
		return c, err
	}
	for _, sha := range shas {
		o, err := r.object("commit", sha)
		if err != nil {
			return c, err
		}
		author, err1 := parsePerson(o.value("author"))
		committer, err2 := parsePerson(o.value("committer"))
		if err1 != nil || err2 != nil {
			return c, setup("commit %s: cannot read its identities", sha)
		}
		c.Commits++
		c.count("commit", [][2]string{{"author"}, {"committer"}}, []person{author, committer}, o.message, r.Identity)
	}
	tags, err := r.tags()
	if err != nil {
		return c, err
	}
	for _, t := range tags {
		o, err := r.object("tag", t.sha)
		if err != nil {
			return c, err
		}
		c.Tags++
		var roles [][2]string
		var ids []person
		if tagger, err := parsePerson(o.value("tagger")); err == nil {
			roles, ids = [][2]string{{"tagger"}}, []person{tagger}
		}
		c.count("tag", roles, ids, withoutSignature(o.message), r.Identity)
	}
	return c, nil
}

func (r *Rewriter) messageFile(text string) (string, error) {
	file, err := os.CreateTemp(r.scratch, "message-")
	if err != nil {
		return "", setup("cannot write a message: %v", err)
	}
	defer file.Close()
	if _, err := io.WriteString(file, text); err != nil {
		return "", setup("cannot write a message: %v", err)
	}
	return file.Name(), nil
}

func (r *Rewriter) env(role string, p person) []string {
	upper := strings.ToUpper(role)
	return []string{"GIT_" + upper + "_NAME=" + r.Identity.name, "GIT_" + upper + "_EMAIL=" + r.Identity.email,
		"GIT_" + upper + "_DATE=@" + p.when}
}

// rewrite rewrites every commit of the branches and tags, then moves the refs; the commit map.
func (r *Rewriter) rewrite(counts *Counts) (map[string]string, error) {
	shas, err := r.commits()
	if err != nil {
		return nil, err
	}
	mapping := map[string]string{}
	for _, sha := range shas {
		o, err := r.object("commit", sha)
		if err != nil {
			return nil, err
		}
		if enc := o.value("encoding"); enc != "" && !strings.EqualFold(enc, "utf-8") && !strings.EqualFold(enc, "utf8") {
			return nil, setup("commit %s is encoded %s, which the rewrite does not re-encode", sha, enc)
		}
		author, err1 := parsePerson(o.value("author"))
		committer, err2 := parsePerson(o.value("committer"))
		if err1 != nil || err2 != nil {
			return nil, setup("commit %s: cannot read its identities", sha)
		}
		counts.Commits++
		message := counts.message(o.message)
		if author.name != r.Identity.name || author.email != r.Identity.email ||
			committer.name != r.Identity.name || committer.email != r.Identity.email {
			counts.IdentityCommits++
		}
		args := []string{"commit-tree", o.value("tree")}
		for _, parent := range o.values("parent") {
			if mapped, ok := mapping[parent]; ok {
				parent = mapped
			}
			args = append(args, "-p", parent)
		}
		file, err := r.messageFile(message)
		if err != nil {
			return nil, err
		}
		out, err := r.gitEnv(append(r.env("author", author), r.env("committer", committer)...), append(args, "-F", file)...)
		if err != nil {
			return nil, err
		}
		mapping[sha] = strings.TrimSpace(out)
	}
	tags, err := r.tags()
	if err != nil {
		return nil, err
	}
	for _, t := range tags {
		o, err := r.object("tag", t.sha)
		if err != nil {
			return nil, err
		}
		counts.Tags++
		target, ok := mapping[t.object]
		if !ok || t.kind != "commit" {
			continue // a tag of another object keeps it
		}
		tagger, err := parsePerson(o.value("tagger"))
		if err != nil {
			return nil, setup("tag %s: cannot read its tagger", t.ref)
		}
		if tagger.name != r.Identity.name || tagger.email != r.Identity.email {
			counts.IdentityCommits++
		}
		file, err := r.messageFile(counts.message(withoutSignature(o.message)))
		if err != nil {
			return nil, err
		}
		name := strings.TrimPrefix(t.ref, "refs/tags/")
		if _, err := r.gitEnv(r.env("committer", tagger), "tag", "-f", "-a", "--cleanup=verbatim", "-F", file, name, target); err != nil {
			return nil, err
		}
	}
	return mapping, nil
}

// Rewrite runs the rewrite of the clone at dir with identity ("" for the project's) and prints
// its report; the exit code.
func Rewrite(dir, identity string, out, errs io.Writer) int {
	fail := func(err error) int {
		fmt.Fprintf(errs, "rewrite-history: %v\n", err)
		return 2
	}
	dir, _ = filepath.Abs(dir)
	r := &Rewriter{Dir: dir}
	if err := r.checkFresh(); err != nil {
		return fail(err)
	}
	if identity == "" {
		found, err := ProjectIdentity(dir, Git{Dir: dir})
		if err != nil {
			return fail(err)
		}
		identity = found
	}
	m := givenIdent.FindStringSubmatch(identity)
	if m == nil {
		return fail(setup(`no project identity for %s: set se.toml [project] identity ("Name <email>") or pass --identity`, dir))
	}
	r.Identity = person{name: m[1], email: m[2]}
	scratch, err := os.MkdirTemp("", "rewrite-history-")
	if err != nil {
		return fail(setup("no scratch folder: %v", err))
	}
	defer os.RemoveAll(scratch)
	r.scratch = scratch
	created, err := r.trackOrigin()
	if err != nil {
		return fail(err)
	}
	before, err := r.census()
	if err != nil {
		return fail(err)
	}
	heads, err := r.refs()
	if err != nil {
		return fail(err)
	}
	if len(heads) == 0 {
		return fail(setup("%s has no branch or tag to rewrite", dir))
	}
	counts := &Counts{}
	mapping, err := r.rewrite(counts)
	if err != nil {
		return fail(setup("the rewrite of %s failed: %v", dir, err))
	}
	for name, old := range heads {
		if strings.HasPrefix(name, "refs/heads/") {
			if _, err := r.git("update-ref", name, mapping[old], old); err != nil {
				return fail(err)
			}
		} else if _, ok := mapping[old]; ok {
			if kind, _ := r.git("cat-file", "-t", name); strings.TrimSpace(kind) == "commit" {
				if _, err := r.git("update-ref", name, mapping[old]); err != nil {
					return fail(err)
				}
			}
		}
	}
	if symbolic, _ := r.git("symbolic-ref", "-q", "HEAD"); strings.TrimSpace(symbolic) != "" {
		if _, err := r.git("reset", "-q", "--hard"); err != nil { // the checked-out branch moved under its index
			return fail(err)
		}
	}
	moved, err := r.refs()
	if err != nil {
		return fail(err)
	}
	for name, old := range heads {
		if moved[name] != mapping[old] {
			return fail(setup("%s names %s after the rewrite, not the rewrite of %s", name, moved[name], old))
		}
		if strings.HasPrefix(name, "refs/heads/") {
			a, _ := r.git("rev-parse", old+"^{tree}")
			b, _ := r.git("rev-parse", name+"^{tree}")
			if a != b {
				return fail(setup("%s carries another tree after the rewrite", name))
			}
		}
	}
	gitDir, err := r.git("rev-parse", "--absolute-git-dir")
	if err != nil {
		return fail(err)
	}
	mapPath := filepath.Join(strings.TrimSpace(gitDir), MapFile)
	var olds []string
	for old := range mapping {
		olds = append(olds, old)
	}
	sort.Strings(olds)
	var text strings.Builder
	changed := 0
	for _, old := range olds {
		fmt.Fprintf(&text, "%s %s\n", old, mapping[old])
		if old != mapping[old] {
			changed++
		}
	}
	if err := os.WriteFile(mapPath, []byte(text.String()), 0o644); err != nil {
		return fail(setup("cannot write the commit map %s: %v", mapPath, err))
	}
	after, err := r.census()
	if err != nil {
		return fail(err)
	}
	if len(created) > 0 {
		fmt.Fprintf(out, "rewrite-history: %d branches of origin given a local branch: %s\n", len(created), strings.Join(created, ", "))
	}
	fmt.Fprintf(out, "rewrite-history: %d commits and %d annotated tags rewritten, %d commits with a new id; %d trailer lines dropped from %d commits, %d tracker references from %d, %d addresses from %d messages, the identity '%s <%s>' set on %d\n",
		counts.Commits, counts.Tags, changed, counts.Trailers, counts.TrailerCommits, counts.References, counts.ReferenceCommits,
		counts.Addresses, counts.AddressCommits, r.Identity.name, r.Identity.email, counts.IdentityCommits)
	for _, line := range append(before.Lines("before"), after.Lines("after")...) {
		fmt.Fprintln(out, line)
	}
	var names []string
	for name := range heads {
		names = append(names, name)
	}
	sort.Strings(names)
	tags, movedTags := 0, 0
	for _, name := range names {
		if strings.HasPrefix(name, "refs/heads/") {
			fmt.Fprintf(out, "rewrite-history: %s %s -> %s (same tree)\n", strings.TrimPrefix(name, "refs/heads/"), heads[name][:12], moved[name][:12])
		} else if strings.HasPrefix(name, "refs/tags/") {
			tags++
			if heads[name] != moved[name] {
				movedTags++
			}
		}
	}
	fmt.Fprintf(out, "rewrite-history: %d of %d tags moved to their rewritten commits\n", movedTags, tags)
	for _, name := range names {
		if !strings.HasPrefix(name, "refs/heads/") {
			continue
		}
		shown, err := r.git("show", name+":"+AllowFile)
		if err != nil {
			continue
		}
		for number, line := range splitLines(shown) {
			if strings.HasPrefix(line, "commit:") {
				entry, _ := partition(line, "#")
				fmt.Fprintf(out, "rewrite-history: %s: %s line %d: %s names a commit the rewrite replaced; delete it\n",
					strings.TrimPrefix(name, "refs/heads/"), AllowFile, number+1, strings.TrimSpace(entry))
			}
		}
	}
	fmt.Fprintf(out, "rewrite-history: commit map in %s\n", mapPath)
	if after.Total() > 0 || after.Foreign > 0 {
		fmt.Fprintf(errs, "rewrite-history: the rewritten history still holds %d addresses and %d foreign identities\n", after.Total(), after.Foreign)
		return 1
	}
	return 0
}
