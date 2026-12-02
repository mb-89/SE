package publiccheck

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"kern/v4/git"
)

// File is one file the check reads: its path and its bytes, and where it is read from a tree, its
// blob id (Sha), whose bytes are left unread where the check knows the blob clean (cleanStore).
type File struct {
	Path string
	Data []byte
	Sha  string
}

// Commit is one commit of a range: its full sha, author and committer as `Name <email>`, message.
type Commit struct {
	Sha, Author, Committer, Message string
}

// Repo is what the check reads of a repository; Git is the real one, through kern's git door,
// and the tests hold a fake.
type Repo interface {
	// Toplevel is the checkout's root.
	Toplevel(dir string) (string, error)
	// TreeFiles is the blobs of a commit's tree, submodules left out; with staged, the index's.
	// A blob skip answers true for is listed without its bytes.
	TreeFiles(rev string, staged bool, skip func(path, sha string) bool) ([]File, error)
	// WorktreeFiles is the tracked files as the working tree holds them.
	WorktreeFiles() ([]File, error)
	// Log is the commits of the revisions, as git log walks them.
	Log(revisions []string) ([]Commit, error)
	// Ident is git var's GIT_AUTHOR_IDENT or GIT_COMMITTER_IDENT, its date left out.
	Ident(role string) (string, error)
	// HasCommit is whether rev names a commit this clone holds.
	HasCommit(rev string) bool
	// CommitOf is the full sha of rev's commit, TreeOf of its tree.
	CommitOf(rev string) (string, error)
	TreeOf(rev string) (string, error)
	// RemoteRefs is refs/remotes/origin's refs; Remotes the remotes' names.
	RemoteRefs() ([]string, error)
	Remotes() ([]string, error)
	// Tracked is whether git tracks path, in the index or in rev's tree where rev is given.
	Tracked(path, rev string) (bool, error)
	// ShallowBoundary is the commits whose parents a shallow clone has not fetched.
	ShallowBoundary() (map[string]bool, error)
	// RevList is the commits of the revisions.
	RevList(revisions []string) ([]string, error)
	// CommonDir is the git directory every worktree of the repository shares.
	CommonDir() (string, error)
	// OriginURL is origin's URL, "" without one.
	OriginURL() string
	// Parents is each commit reachable from HEAD with its parents, in rev-list's order.
	Parents() ([][]string, error)
	// Holds is whether rev's tree holds path.
	Holds(rev, path string) bool
}

// Git is a repository through kern's git door.
type Git struct {
	Dir string
	Ctx context.Context
}

func (g Git) run(args ...string) (string, error) {
	ctx := g.Ctx
	if ctx == nil {
		ctx = context.Background()
	}
	out, err := git.Run(ctx, g.Dir, args...)
	if err != nil {
		return out, setup("%v", err)
	}
	return out, nil
}

func (g Git) Toplevel(dir string) (string, error) {
	out, err := Git{Dir: dir, Ctx: g.Ctx}.run("rev-parse", "--show-toplevel")
	return strings.TrimSpace(out), err
}

// showChunk is how many blobs one `git show` reads, below every platform's command-line limit.
const showChunk = 400

func (g Git) TreeFiles(rev string, staged bool, skip func(path, sha string) bool) ([]File, error) {
	if staged {
		tree, err := g.run("write-tree")
		if err != nil {
			return nil, err
		}
		rev = strings.TrimSpace(tree)
	}
	listing, err := g.run("ls-tree", "-r", "-z", "-l", "--full-tree", rev)
	if err != nil {
		return nil, err
	}
	type item struct {
		path, sha string
		size      int
	}
	var items []item
	for _, line := range strings.Split(listing, "\x00") {
		if line == "" {
			continue
		}
		meta, path, _ := strings.Cut(line, "\t")
		fields := strings.Fields(meta)
		if len(fields) < 4 || fields[0] == "160000" || fields[1] != "blob" {
			continue // submodules are checked in their own repository
		}
		size, err := strconv.Atoi(fields[3])
		if err != nil {
			return nil, setup("git ls-tree: no size for %s", path)
		}
		items = append(items, item{path, fields[2], size})
	}
	contents := map[string][]byte{}
	var shas []string
	sizes := map[string]int{}
	for _, it := range items {
		if skip != nil && skip(it.path, it.sha) {
			continue
		}
		if _, ok := sizes[it.sha]; !ok {
			sizes[it.sha] = it.size
			shas = append(shas, it.sha)
		}
	}
	for start := 0; start < len(shas); start += showChunk {
		end := min(start+showChunk, len(shas))
		out, err := g.run(append([]string{"show", "--no-textconv"}, shas[start:end]...)...)
		if err != nil {
			return nil, err
		}
		position := 0
		for _, sha := range shas[start:end] {
			size := sizes[sha]
			if position+size > len(out) {
				return nil, setup("git show answered %d bytes for blobs of %d", len(out), position+size)
			}
			contents[sha] = []byte(out[position : position+size])
			position += size
		}
		if position != len(out) {
			return nil, setup("git show answered %d bytes for blobs of %d", len(out), position)
		}
	}
	files := make([]File, 0, len(items))
	for _, it := range items {
		files = append(files, File{Path: it.path, Data: contents[it.sha], Sha: it.sha})
	}
	return files, nil
}

func (g Git) WorktreeFiles() ([]File, error) {
	listing, err := g.run("ls-files", "-z")
	if err != nil {
		return nil, err
	}
	var files []File
	for _, path := range strings.Split(listing, "\x00") {
		if path == "" {
			continue
		}
		full := filepath.Join(g.Dir, filepath.FromSlash(path))
		if !isFile(full) {
			continue
		}
		data, err := os.ReadFile(full)
		if err != nil {
			return nil, setup("%s: %v", path, err)
		}
		files = append(files, File{Path: path, Data: data})
	}
	return files, nil
}

func (g Git) Log(revisions []string) ([]Commit, error) {
	args := append([]string{"log", "-z", "--format=%H%x1f%an <%ae>%x1f%cn <%ce>%x1f%B"}, revisions...)
	out, err := g.run(append(args, "--")...)
	if err != nil {
		return nil, err
	}
	var commits []Commit
	for _, record := range strings.Split(out, "\x00") {
		if strings.TrimSpace(record) == "" {
			continue
		}
		parts := strings.SplitN(record, "\x1f", 4)
		if len(parts) < 4 {
			continue
		}
		commits = append(commits, Commit{parts[0], parts[1], parts[2], parts[3]})
	}
	return commits, nil
}

func (g Git) Ident(role string) (string, error) {
	variable := "GIT_AUTHOR_IDENT"
	if role == "committer" {
		variable = "GIT_COMMITTER_IDENT"
	}
	out, err := g.run("var", variable)
	if err != nil {
		return "", err
	}
	if i := strings.LastIndex(out, ">"); i >= 0 {
		out = out[:i]
	}
	return out + ">", nil
}

func (g Git) HasCommit(rev string) bool {
	if strings.Trim(rev, "0") == "" {
		return false
	}
	_, err := g.run("cat-file", "-e", rev+"^{commit}")
	return err == nil
}

func (g Git) CommitOf(rev string) (string, error) {
	out, err := g.run("rev-parse", "--verify", rev+"^{commit}")
	return strings.TrimSpace(out), err
}

func (g Git) TreeOf(rev string) (string, error) {
	out, err := g.run("rev-parse", "--verify", "--quiet", rev+"^{tree}")
	return strings.TrimSpace(out), err
}

func (g Git) RemoteRefs() ([]string, error) {
	out, err := g.run("for-each-ref", "--format=%(refname)", "refs/remotes/origin")
	return strings.Fields(out), err
}

func (g Git) Remotes() ([]string, error) {
	out, err := g.run("remote")
	return strings.Fields(out), err
}

func (g Git) Tracked(path, rev string) (bool, error) {
	out, err := g.run("ls-files", "--", path)
	if err != nil {
		return false, err
	}
	if strings.TrimSpace(out) == "" && rev != "" {
		out, err = g.run("ls-tree", "--name-only", rev, "--", path)
		if err != nil {
			return false, err
		}
	}
	return strings.TrimSpace(out) != "", nil
}

func (g Git) ShallowBoundary() (map[string]bool, error) {
	out, err := g.run("rev-parse", "--is-shallow-repository")
	if err != nil || strings.TrimSpace(out) != "true" {
		return map[string]bool{}, err
	}
	out, err = g.run("rev-parse", "--git-path", "shallow")
	if err != nil {
		return nil, err
	}
	path := strings.TrimSpace(out)
	if !filepath.IsAbs(path) {
		path = filepath.Join(g.Dir, path)
	}
	boundary := map[string]bool{}
	data, err := os.ReadFile(path)
	if err != nil {
		return boundary, nil
	}
	for _, sha := range strings.Fields(string(data)) {
		boundary[sha] = true
	}
	return boundary, nil
}

func (g Git) RevList(revisions []string) ([]string, error) {
	out, err := g.run(append(append([]string{"rev-list"}, revisions...), "--")...)
	return strings.Fields(out), err
}

func (g Git) CommonDir() (string, error) {
	out, err := g.run("rev-parse", "--git-common-dir")
	if err != nil {
		return "", err
	}
	dir := strings.TrimSpace(out)
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(g.Dir, dir)
	}
	return dir, nil
}

func (g Git) Parents() ([][]string, error) {
	out, err := g.run("rev-list", "--parents", "HEAD")
	if err != nil {
		return nil, err
	}
	var commits [][]string
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		if words := strings.Fields(line); len(words) > 0 {
			commits = append(commits, words)
		}
	}
	return commits, nil
}

func (g Git) Holds(rev, path string) bool {
	_, err := g.run("cat-file", "-e", rev+":"+path)
	return err == nil
}

func (g Git) OriginURL() string {
	out, err := g.run("remote", "get-url", "origin")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

// SeCommit is the commit of the se checkout at dir, "" where it is none.
func SeCommit(dir string) string {
	if dir == "" {
		return ""
	}
	commit, err := Open(dir).CommitOf("HEAD")
	if err != nil {
		return ""
	}
	return strings.ToLower(commit)
}

var _ = fmt.Sprintf
