package delivery_test

import (
	"archive/tar"
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// The git sim's history and transfer commands (gitsim_test.go holds its repositories): merge-base,
// merge, fetch, push, show, log, rev-list, diff, ls-tree, archive, ls-remote, status, for-each-ref
// and cat-file, answered as git answers them.
func (s *gitSim) mergeBase(r *simRepo, args []string) (string, *refusal) {
	if len(args) == 3 && args[0] == "--is-ancestor" {
		a, okA := s.resolve(r, args[1])
		b, okB := s.resolve(r, args[2])
		if !okA || !okB {
			return "", refusedWith(128, "fatal: Not a valid object name")
		}
		if s.ancestors(b)[a] {
			return "", nil
		}
		return "", refusedWith(1, "")
	}
	var ids []string
	for _, a := range args {
		id, ok := s.resolve(r, a)
		if !ok {
			return "", refusedWith(128, "fatal: Not a valid object name %s", a)
		}
		ids = append(ids, id)
	}
	if len(ids) < 2 {
		return "", refusedWith(129, "git sim: merge-base takes two commits")
	}
	base := ids[0]
	for _, id := range ids[1:] {
		base = s.base(base, id)
	}
	if base == "" {
		return "", refusedWith(1, "")
	}
	return base + "\n", nil
}

func (s *gitSim) merge(r *simRepo, args []string, env []string) (string, *refusal) {
	var plain []string
	message := ""
	ffOnly := false
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--no-edit", "-q", "--quiet", "--no-ff":
		case "--ff-only":
			ffOnly = true
		case "-m":
			message = args[i+1]
			i++
		default:
			plain = append(plain, args[i])
		}
	}
	if len(plain) != 1 {
		return "", refusedWith(129, "git sim: merge takes one commit")
	}
	theirs, ok := s.resolve(r, plain[0])
	if !ok {
		return "", refusedWith(1, "merge: %s - not something we can merge", plain[0])
	}
	ours := r.headCommit()
	if s.ancestors(ours)[theirs] {
		return "Already up to date.\n", nil
	}
	if ours == "" || s.ancestors(theirs)[ours] {
		s.write(r, ours, theirs)
		if r.head == "" {
			r.at = theirs
		} else {
			r.refs["refs/heads/"+r.head] = theirs
		}
		return fmt.Sprintf("Updating %s..%s\nFast-forward\n", short7(ours), short7(theirs)), nil
	}
	if ffOnly {
		return "", refusedWith(128, "fatal: Not possible to fast-forward, aborting.")
	}
	base := s.base(ours, theirs)
	merged, conflicts := map[string]string{}, []string{}
	a, b, o := s.files(ours), s.files(theirs), s.files(base)
	names := map[string]bool{}
	for _, m := range []map[string]string{a, b, o} {
		for k := range m {
			names[k] = true
		}
	}
	for name := range names {
		av, aok := a[name]
		bv, bok := b[name]
		ov, ook := o[name]
		switch {
		case aok == bok && av == bv:
			if aok {
				merged[name] = av
			}
		case aok == ook && av == ov:
			if bok {
				merged[name] = bv
			}
		case bok == ook && bv == ov:
			if aok {
				merged[name] = av
			}
		default:
			conflicts = append(conflicts, name)
		}
	}
	if len(conflicts) > 0 {
		sort.Strings(conflicts)
		var said []string
		for _, name := range conflicts {
			said = append(said, "CONFLICT (content): Merge conflict in "+name)
		}
		return strings.Join(said, "\n") + "\n", refusedWith(1, "Automatic merge failed; fix conflicts and then commit the result.")
	}
	author, bad := s.identity(r, env)
	if bad != nil {
		return "", bad
	}
	if message == "" {
		message = "Merge " + plain[0]
	}
	s.newCommit(r, merged, []string{ours, theirs}, author, message)
	s.write(r, ours, r.headCommit())
	return "Merge made by the 'ort' strategy.\n", nil
}

func short7(id string) string {
	if len(id) > 7 {
		return id[:7]
	}
	return id
}

func (s *gitSim) reachable(r *simRepo, commit string) bool {
	for _, id := range r.refs {
		if s.ancestors(id)[commit] {
			return true
		}
	}
	return false
}

func (s *gitSim) remoteRepo(r *simRepo, name string) (*simRepo, *refusal) {
	url, ok := r.config["remote."+strings.ToLower(name)+".url"]
	if !ok {
		return nil, refusedWith(128, "fatal: '%s' does not appear to be a git repository", name)
	}
	other := s.repos[canonical(url)]
	if other == nil {
		return nil, refusedWith(128, "fatal: '%s' does not appear to be a git repository", url)
	}
	return other, nil
}

func (s *gitSim) fetch(r *simRepo, args []string) (string, *refusal) {
	name := "origin"
	var plain []string
	for _, a := range args {
		switch {
		case a == "--unshallow":
			r.shallow = false
		case strings.HasPrefix(a, "-"):
		default:
			plain = append(plain, a)
		}
	}
	if len(plain) > 0 {
		name = plain[0]
	}
	other, bad := s.remoteRepo(r, name)
	if bad != nil {
		if o := s.repos[canonical(name)]; o != nil {
			other, bad = o, nil
		} else if _, isRemote := r.config["remote."+strings.ToLower(name)+".url"]; !isRemote {
			return "", refusedWith(128, "fatal: '%s' does not appear to be a git repository", name)
		}
	}
	if bad != nil {
		return "", bad
	}
	if len(plain) > 1 {
		for _, spec := range plain[1:] {
			if src, dst, ok := strings.Cut(strings.TrimPrefix(spec, "+"), ":"); ok {
				prefix := strings.TrimSuffix(src, "*")
				for ref, id := range other.refs {
					if strings.HasPrefix(ref, prefix) {
						r.refs[strings.TrimSuffix(dst, "*")+strings.TrimPrefix(ref, prefix)] = id
					}
				}
				continue
			}
			if _, ok := s.commits[spec]; !ok || !s.reachable(other, spec) {
				return "", refusedWith(128, "fatal: remote error: upload-pack: not our ref %s", spec)
			}
			r.refs["FETCH_HEAD"] = spec
		}
		return "", nil
	}
	for ref, id := range other.refs {
		if branch, ok := strings.CutPrefix(ref, "refs/heads/"); ok {
			r.refs["refs/remotes/"+name+"/"+branch] = id
		}
		if strings.HasPrefix(ref, "refs/tags/") {
			r.refs[ref] = id
		}
	}
	return "", nil
}

func (s *gitSim) push(r *simRepo, args []string) (string, *refusal) {
	var plain []string
	force := false
	for _, a := range args {
		switch a {
		case "-u", "--set-upstream", "-q", "--quiet", "--no-verify":
		case "--force", "-f", "--force-with-lease":
			force = true
		default:
			plain = append(plain, a)
		}
	}
	if len(plain) != 2 {
		return "", refusedWith(129, "git sim: push takes a remote and a refspec")
	}
	other, bad := s.remoteRepo(r, plain[0])
	if bad != nil {
		return "", bad
	}
	src, dst, found := strings.Cut(plain[1], ":")
	if !found {
		dst = src
	}
	dst = strings.TrimPrefix(dst, "refs/heads/")
	id, ok := s.resolve(r, src)
	if !ok {
		return "", refusedWith(1, "error: src refspec %s does not match any", src)
	}
	if old := other.refs["refs/heads/"+dst]; old != "" && !force && !s.ancestors(id)[old] {
		return "", refusedWith(1, " ! [rejected]        %s -> %s (non-fast-forward)\nerror: failed to push some refs", src, dst)
	}
	other.refs["refs/heads/"+dst] = id
	r.refs["refs/remotes/"+plain[0]+"/"+dst] = id
	return "", nil
}

func (s *gitSim) show(r *simRepo, args []string) (string, *refusal) {
	for _, a := range args {
		if rev, path, ok := strings.Cut(a, ":"); ok && !strings.HasPrefix(a, "-") {
			id, found := s.resolve(r, rev)
			if !found {
				return "", refusedWith(128, "fatal: invalid object name '%s'.", rev)
			}
			text, has := s.files(id)[path]
			if !has {
				return "", refusedWith(128, "fatal: path '%s' does not exist in '%s'", path, rev)
			}
			return text, nil
		}
	}
	format, rev := "", "HEAD"
	for _, a := range args {
		switch {
		case strings.HasPrefix(a, "--format="), strings.HasPrefix(a, "--pretty=format:"):
			format = a[strings.Index(a, ":")+1:]
			if strings.HasPrefix(a, "--format=") {
				format = strings.TrimPrefix(a, "--format=")
			}
		case strings.HasPrefix(a, "-"):
		default:
			rev = a
		}
	}
	id, ok := s.resolve(r, rev)
	if !ok {
		return "", refusedWith(128, "fatal: bad revision '%s'", rev)
	}
	return s.format(s.commits[id], format) + "\n", nil
}

func (s *gitSim) format(c *simCommit, format string) string {
	if format == "" {
		format = "%H"
	}
	subject, body, _ := strings.Cut(c.message, "\n")
	name, email, _ := strings.Cut(strings.TrimSuffix(c.author, ">"), " <")
	replacer := strings.NewReplacer("%H", c.id, "%h", c.id[:7], "%T", c.tree, "%P", strings.Join(c.parents, " "),
		"%s", subject, "%B", c.message, "%b", strings.TrimPrefix(body, "\n"), "%an", name, "%ae", email,
		"%cn", name, "%ce", email, "%n", "\n", "%x00", "\x00", "%x1f", "\x1f", "%x1e", "\x1e")
	return replacer.Replace(format)
}

func (s *gitSim) rangeCommits(r *simRepo, spec string) ([]string, *refusal) {
	var include, exclude []string
	switch {
	case strings.Contains(spec, "..."):
		a, b, _ := strings.Cut(spec, "...")
		include, exclude = []string{a, b}, nil
		ia, _ := s.resolve(r, a)
		ib, _ := s.resolve(r, b)
		if base := s.base(ia, ib); base != "" {
			exclude = []string{base}
		}
	case strings.Contains(spec, ".."):
		a, b, _ := strings.Cut(spec, "..")
		include, exclude = []string{b}, []string{a}
	default:
		include = []string{spec}
	}
	seen := map[string]bool{}
	for _, e := range exclude {
		id, ok := s.resolve(r, e)
		if !ok {
			return nil, refusedWith(128, "fatal: bad revision '%s'", e)
		}
		for c := range s.ancestors(id) {
			seen[c] = true
		}
	}
	var out []string
	for _, in := range include {
		id, ok := s.resolve(r, in)
		if !ok {
			return nil, refusedWith(128, "fatal: bad revision '%s'", in)
		}
		for c := range s.ancestors(id) {
			if !seen[c] {
				seen[c] = true
				out = append(out, c)
			}
		}
	}
	// Newest first: a commit before its parents, by creation order.
	order := map[string]int{}
	for _, c := range out {
		order[c] = s.depth(c)
	}
	sort.SliceStable(out, func(i, j int) bool { return order[out[i]] > order[out[j]] })
	return out, nil
}

func (s *gitSim) depth(id string) int {
	c := s.commits[id]
	if c == nil || len(c.parents) == 0 {
		return 0
	}
	best := 0
	for _, p := range c.parents {
		if d := s.depth(p); d > best {
			best = d
		}
	}
	return best + 1
}

func (s *gitSim) log(r *simRepo, args []string) (string, *refusal) {
	format, spec := "", "HEAD"
	for _, a := range args {
		switch {
		case strings.HasPrefix(a, "--format="):
			format = strings.TrimPrefix(a, "--format=")
		case strings.HasPrefix(a, "--pretty=format:"):
			format = strings.TrimPrefix(a, "--pretty=format:")
		case strings.HasPrefix(a, "-"):
		default:
			spec = a
		}
	}
	ids, bad := s.rangeCommits(r, spec)
	if bad != nil {
		return "", bad
	}
	var out []string
	for _, id := range ids {
		out = append(out, s.format(s.commits[id], format))
	}
	return lines(out), nil
}

func (s *gitSim) revList(r *simRepo, args []string) (string, *refusal) {
	count := false
	spec := ""
	for _, a := range args {
		switch {
		case a == "--count":
			count = true
		case strings.HasPrefix(a, "-"):
		default:
			spec = a
		}
	}
	ids, bad := s.rangeCommits(r, spec)
	if bad != nil {
		return "", bad
	}
	if count {
		return strconv.Itoa(len(ids)) + "\n", nil
	}
	return lines(ids), nil
}

func (s *gitSim) diff(r *simRepo, args []string) (string, *refusal) {
	mode := "patch"
	var revs []string
	paths := false
	var only []string
	nul := false
	for _, a := range args {
		switch {
		case a == "-z":
			nul = true
		case a == "--name-status":
			mode = "status"
		case a == "--name-only":
			mode = "names"
		case a == "--":
			paths = true
		case paths:
			only = append(only, a)
		case strings.HasPrefix(a, "-"):
		default:
			revs = append(revs, a)
		}
	}
	var from, to map[string]string
	switch {
	case len(revs) == 1 && strings.Contains(revs[0], "..."):
		a, b, _ := strings.Cut(revs[0], "...")
		ia, okA := s.resolve(r, a)
		ib, okB := s.resolve(r, b)
		if !okA || !okB {
			return "", refusedWith(128, "fatal: bad revision '%s'", revs[0])
		}
		from, to = s.files(s.base(ia, ib)), s.files(ib)
	case len(revs) == 1 && strings.Contains(revs[0], ".."):
		a, b, _ := strings.Cut(revs[0], "..")
		revs = []string{a, b}
		fallthrough
	case len(revs) == 2:
		ia, okA := s.resolve(r, revs[0])
		ib, okB := s.resolve(r, revs[1])
		if !okA || !okB {
			return "", refusedWith(128, "fatal: bad revision")
		}
		from, to = s.files(ia), s.files(ib)
	case len(revs) == 1:
		ia, ok := s.resolve(r, revs[0])
		if !ok {
			return "", refusedWith(128, "fatal: bad revision '%s'", revs[0])
		}
		from, to = s.files(ia), s.disk(r)
	default:
		from, to = s.files(r.headCommit()), s.disk(r)
	}
	names := map[string]bool{}
	for k := range from {
		names[k] = true
	}
	for k := range to {
		names[k] = true
	}
	var out []string
	for _, name := range sortedKeys(boolsToStrings(names)) {
		if len(only) > 0 && !within(name, only) {
			continue
		}
		a, aok := from[name]
		b, bok := to[name]
		if aok && bok && a == b {
			continue
		}
		switch mode {
		case "names":
			out = append(out, name)
		case "status":
			status := "M"
			if !aok {
				status = "A"
			} else if !bok {
				status = "D"
			}
			if nul {
				out = append(out, status, name)
			} else {
				out = append(out, status+"\t"+name)
			}
		default:
			old, now := "a/"+name, "b/"+name
			if !aok {
				old = "/dev/null"
			}
			if !bok {
				now = "/dev/null"
			}
			out = append(out, "diff --git a/"+name+" b/"+name, "--- "+old, "+++ "+now)
			out = append(out, hunks(splitText(a, aok), splitText(b, bok))...)
		}
	}
	if nul {
		if len(out) == 0 {
			return "", nil
		}
		return strings.Join(out, "\x00") + "\x00", nil
	}
	return lines(out), nil
}

func boolsToStrings(m map[string]bool) map[string]string {
	out := map[string]string{}
	for k := range m {
		out[k] = ""
	}
	return out
}

func within(name string, specs []string) bool {
	for _, s := range specs {
		if name == s || strings.HasPrefix(name, strings.TrimSuffix(s, "/")+"/") {
			return true
		}
	}
	return false
}

func (s *gitSim) lsTree(r *simRepo, args []string) (string, *refusal) {
	rev, names, nul := "HEAD", false, false
	for _, a := range args {
		switch {
		case a == "--name-only":
			names = true
		case a == "-z":
			nul = true
		case !strings.HasPrefix(a, "-"):
			rev = a
		}
	}
	id, ok := s.resolve(r, rev)
	if !ok {
		return "", refusedWith(128, "fatal: Not a valid object name %s", rev)
	}
	files := s.files(id)
	var out []string
	for _, name := range sortedKeys(files) {
		if names {
			out = append(out, name)
			continue
		}
		h := sha1.Sum([]byte(files[name]))
		out = append(out, "100644 blob "+hex.EncodeToString(h[:])+"\t"+name)
	}
	if nul {
		if len(out) == 0 {
			return "", nil
		}
		return strings.Join(out, "\x00") + "\x00", nil
	}
	return lines(out), nil
}

func (s *gitSim) archive(r *simRepo, args []string) (string, *refusal) {
	rev := "HEAD"
	for _, a := range args {
		if !strings.HasPrefix(a, "-") {
			rev = a
		}
	}
	id, ok := s.resolve(r, rev)
	if !ok {
		return "", refusedWith(128, "fatal: not a tree object: %s", rev)
	}
	var buf bytes.Buffer
	w := tar.NewWriter(&buf)
	files := s.files(id)
	for _, name := range sortedKeys(files) {
		_ = w.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(files[name])), Typeflag: tar.TypeReg})
		_, _ = w.Write([]byte(files[name]))
	}
	_ = w.Close()
	return buf.String(), nil
}

func (s *gitSim) lsRemote(r *simRepo, args []string) (string, *refusal) {
	var target string
	for _, a := range args {
		if !strings.HasPrefix(a, "-") {
			target = a
		}
	}
	other := s.repos[canonical(target)]
	if other == nil {
		if o, bad := s.remoteRepo(r, target); bad == nil {
			other = o
		} else {
			return "", refusedWith(128, "fatal: '%s' does not appear to be a git repository", target)
		}
	}
	var out []string
	for _, ref := range sortedKeys(other.refs) {
		out = append(out, other.refs[ref]+"\t"+ref)
	}
	return lines(out), nil
}

func (s *gitSim) status(r *simRepo) (string, *refusal) {
	head, disk := s.files(r.headCommit()), s.disk(r)
	var out []string
	for _, name := range sortedKeys(disk) {
		if old, ok := head[name]; !ok {
			out = append(out, "?? "+name)
		} else if old != disk[name] {
			out = append(out, " M "+name)
		}
	}
	for _, name := range sortedKeys(head) {
		if _, ok := disk[name]; !ok {
			out = append(out, " D "+name)
		}
	}
	return lines(out), nil
}

func (s *gitSim) forEachRef(r *simRepo, args []string) (string, *refusal) {
	format := "%(objectname) commit\t%(refname)"
	var prefixes []string
	for _, a := range args {
		switch {
		case strings.HasPrefix(a, "--format="):
			format = strings.TrimPrefix(a, "--format=")
		case strings.HasPrefix(a, "-"):
		default:
			prefixes = append(prefixes, a)
		}
	}
	var out []string
	for _, ref := range sortedKeys(r.refs) {
		if len(prefixes) > 0 && !within(ref, prefixes) {
			continue
		}
		short := strings.TrimPrefix(strings.TrimPrefix(strings.TrimPrefix(ref, "refs/heads/"), "refs/remotes/"), "refs/tags/")
		line := strings.NewReplacer("%(refname)", ref, "%(refname:short)", short, "%(objectname)", r.refs[ref]).Replace(format)
		out = append(out, line)
	}
	return lines(out), nil
}

func (s *gitSim) catFile(r *simRepo, args []string) (string, *refusal) {
	if len(args) == 2 && args[0] == "-e" {
		if rev, path, ok := strings.Cut(args[1], ":"); ok {
			id, found := s.resolve(r, rev)
			if _, has := s.files(id)[path]; found && has {
				return "", nil
			}
			return "", refusedWith(128, "")
		}
		if _, ok := s.resolve(r, args[1]); ok {
			return "", nil
		}
		return "", refusedWith(128, "")
	}
	return "", refusedWith(129, "git sim: cat-file %v", args)
}

// --- the tests' own setup, no command ---

func splitText(text string, present bool) []string {
	if !present || text == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(text, "\n"), "\n")
}

func hunks(a, b []string) []string {
	n, m := len(a), len(b)
	lcs := make([][]int, n+1)
	for i := range lcs {
		lcs[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if a[i] == b[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else if lcs[i+1][j] >= lcs[i][j+1] {
				lcs[i][j] = lcs[i+1][j]
			} else {
				lcs[i][j] = lcs[i][j+1]
			}
		}
	}
	var out, removed, added []string
	flush := func(i, j int) {
		if len(removed)+len(added) > 0 {
			out = append(out, fmt.Sprintf("@@ -%d,%d +%d,%d @@", i-len(removed)+1, len(removed), j-len(added)+1, len(added)))
			out = append(out, removed...)
			out = append(out, added...)
			removed, added = nil, nil
		}
	}
	i, j := 0, 0
	for i < n || j < m {
		switch {
		case i < n && j < m && a[i] == b[j]:
			flush(i, j)
			i, j = i+1, j+1
		case j < m && (i == n || lcs[i][j+1] >= lcs[i+1][j]):
			added = append(added, "+"+b[j])
			j++
		default:
			removed = append(removed, "-"+a[i])
			i++
		}
	}
	flush(i, j)
	return out
}
