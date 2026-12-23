package vcs

import (
	"bytes"
	"encoding/binary"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	sio "se/internal/io"
)

// custom is a git config with the settings that change what git writes or takes. The contract suite runs under it too.
const custom = `[log]
	showSignature = true
	decorate = full
	date = relative
	showRoot = false
	follow = true
	abbrevCommit = true
	mailmap = false
[format]
	pretty = oneline
[color]
	ui = always
	diff = always
	status = always
	branch = always
[core]
	quotePath = false
	abbrev = 5
	pager = false
[diff]
	external = false
	noprefix = true
	mnemonicPrefix = true
	renames = copies
	relative = true
	orderFile = /no/such/file
	wsErrorHighlight = all
[status]
	short = true
	branch = true
	showStash = true
	showUntrackedFiles = no
	relativePaths = true
	submoduleSummary = true
[i18n]
	logOutputEncoding = ISO-8859-1
	commitEncoding = ISO-8859-1
[trailer]
	separators = "%"
[merge]
	log = true
	ff = only
[commit]
	cleanup = strip
	verbose = true
[advice]
	detachedHead = true
`

// customEnv is the environment of the real suite on a machine whose person has the settings of custom.
func customEnv(t *testing.T) []string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "gitconfig")
	if err := os.WriteFile(p, []byte(custom), 0o600); err != nil {
		t.Fatal(err)
	}
	return append(slices.Clone(author), "GIT_CONFIG_GLOBAL="+p)
}

// SE reads the same under the settings of a person as with none: the whole suite, and texts that are not ASCII.
func TestRealUnderSettings(t *testing.T) {
	realSuite(t, customEnv(t))
}

func TestTextsUnderSettings(t *testing.T) {
	r := keptRepo(t)
	r.Env = customEnv(t)
	want := "Größe\n\n# a line of the note\nend"
	if err := os.WriteFile(filepath.Join(r.Dir, "ä b.md"), []byte("x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Commit(want, sio.Trailers{{Key: "SE-Step", Value: "ü"}}, []string{"ä b.md"}); err != nil {
		t.Fatal(err)
	}
	l, err := r.Log("HEAD")
	if err != nil || len(l) != 2 {
		t.Fatalf("log: %+v, %v", l, err)
	}
	if l[0].Message != want+"\n\nSE-Step: ü" || l[0].Trailers.Get("SE-Step") != "ü" || !slices.Equal(l[0].Files, []string{"ä b.md"}) {
		t.Errorf("the commit: %+v", l[0])
	}
	if !slices.Equal(l[1].Files, []string{"a.md"}) {
		t.Errorf("the first commit holds %v; want a.md", l[1].Files)
	}
	if b := gitOut(t, r.Dir, "log", "-1", "--format=%B"); !strings.HasPrefix(b, want) { // git with no settings
		t.Errorf("a person with no settings reads %q; want %q", b, want)
	}
	run(t, r.Dir, "commit", "-q", "--allow-empty", "-m", "Maß")
	if c, err := r.Head("HEAD"); err != nil || c.Message != "Maß" {
		t.Errorf("the commit of such a person: %+v, %v; want Maß", c, err)
	}
}

// With log.showSignature git writes what gpg says before each commit: SE took it for the ID.
func TestSignedCommits(t *testing.T) {
	r := keptRepo(t)
	gpg := filepath.Join(t.TempDir(), "gpg")
	if err := os.WriteFile(gpg, []byte(`#!/bin/sh
case "$*" in
*--verify*) echo 'gpg: Good signature from "N <n@example.invalid>"' >&2; echo '[GNUPG:] GOODSIG 0 N' ;;
*) cat >/dev/null; echo '[GNUPG:] SIG_CREATED ' >&2; echo '-----BEGIN PGP SIGNATURE-----'; echo; echo x; echo '-----END PGP SIGNATURE-----' ;;
esac
`), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, kv := range [][2]string{{"gpg.program", gpg}, {"commit.gpgSign", "true"}, {"log.showSignature", "true"}} {
		if err := r.run("", "config", kv[0], kv[1]); err != nil {
			t.Fatal(err)
		}
	}
	id, err := r.CommitEmpty("signed", sio.Trailers{{Key: "SE-Step", Value: "1"}})
	if err != nil {
		t.Skipf("git cannot sign with a script here: %v", err)
	}
	if c, err := r.Head("HEAD"); err != nil || c.ID != id {
		t.Errorf("head: %+v, %v; want %s", c, err, id)
	}
	if cs, _, err := r.Trailed("HEAD", "SE-Step"); err != nil || len(cs) != 1 || cs[0].ID != id {
		t.Errorf("trailed: %+v, %v; want %s", cs, err, id)
	}
	if l, err := r.Log("HEAD"); err != nil || len(l) != 2 || l[0].ID != id || len(l[0].Files) != 0 {
		t.Errorf("log: %+v, %v", l, err)
	}
}

// In a partial clone git writes the filter after the URL of the remote; a path may hold a space.
func TestRemotesAsGitWritesThem(t *testing.T) {
	r := keptRepo(t)
	for _, args := range [][]string{{"remote", "add", "origin", "/a b/c.git"}, {"config", "remote.origin.promisor", "true"},
		{"config", "remote.origin.partialclonefilter", "blob:none"}} {
		if err := r.run("", args...); err != nil {
			t.Fatal(err)
		}
	}
	if rs, err := r.Remotes(); err != nil || !reflect.DeepEqual(rs, []sio.Remote{{Name: "origin", URL: "/a b/c.git"}}) {
		t.Errorf("remotes: %+v, %v", rs, err)
	}
}

// git speaks the language of the person, and SE knows its refusals by their words.
func TestGitInAnotherLanguage(t *testing.T) {
	keptRepo(t)
	const id = "not a git repository (or any of the parent directories): %s"
	locale := t.TempDir()
	dir := filepath.Join(locale, "de", "LC_MESSAGES")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	const text = "Kein Git-Repository: %s"
	var mo bytes.Buffer // one message: the head, the two tables, the two texts
	for _, n := range []int{0x950412de, 0, 1, 28, 36, 0, 0, len(id), 44, len(text), 44 + len(id) + 1} {
		_ = binary.Write(&mo, binary.LittleEndian, uint32(n))
	}
	mo.WriteString(id + "\x00" + text + "\x00")
	if err := os.WriteFile(filepath.Join(dir, "git.mo"), mo.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	for k, v := range map[string]string{"LC_ALL": "en_US.UTF-8", "LANGUAGE": "de", "GIT_TEXTDOMAINDIR": locale} {
		t.Setenv(k, v)
	}
	empty := t.TempDir()
	if out, _ := exec.Command("git", "-C", empty, "status").CombinedOutput(); !strings.Contains(string(out), "Kein Git") {
		t.Skipf("this git speaks one language: %s", out)
	}
	if _, err := (&Real{Dir: empty}).Branch(); !errors.Is(err, ErrNoRepo) {
		t.Errorf("no repository: %v; want ErrNoRepo", err)
	}
}

// program makes a program that writes the file ran, and gives the command that starts it.
func program(t *testing.T) (command, ran string) {
	t.Helper()
	d := t.TempDir()
	if err := os.Chmod(d, 0o777); err != nil {
		t.Fatal(err)
	}
	command, ran = filepath.Join(d, "run"), filepath.Join(d, "RAN")
	if err := os.WriteFile(command, []byte("#!/bin/sh\necho x > '"+ran+"'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return command, ran
}

// reads calls what SE reads of a repository, and gives the errors.
func reads(r *Real) map[string]error {
	out := map[string]error{}
	_, out["Show"] = r.Show("HEAD", "a.md")
	_, out["Files"] = r.Files("HEAD")
	_, out["Head"] = r.Head("HEAD")
	_, out["Log"] = r.Log("HEAD")
	_, _, out["Trailed"] = r.Trailed("HEAD", "SE-Step")
	_, out["Changed"] = r.Changed("HEAD")
	_, out["Untracked"] = r.Untracked()
	_, out["Unmerged"] = r.Unmerged()
	_, out["Shallow"] = r.Shallow()
	_, out["Tips"] = r.Tips()
	return out
}

// git refuses a repository of another user, for its settings name programs. The kept process must not go round that.
func TestARepositoryOfAnotherUserRunsNoProgram(t *testing.T) {
	r := keptRepo(t)
	if os.Getuid() != 0 {
		t.Skip("only root can give a folder to another user")
	}
	command, ran := program(t)
	tree := strings.TrimSpace(gitOut(t, r.Dir, "rev-parse", "HEAD^{tree}"))
	for _, kv := range [][2]string{{"core.repositoryFormatVersion", "1"}, {"extensions.partialClone", "origin"}, {"remote.origin.url", "nobody@example.invalid:x"},
		{"core.sshCommand", command}, {"core.fsmonitor", command}} {
		if err := r.run("", "config", kv[0], kv[1]); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Remove(filepath.Join(r.Dir, ".git", "objects", tree[:2], tree[2:])); err != nil { // git asks the remote for it
		t.Fatal(err)
	}
	if err := filepath.WalkDir(r.Dir, func(p string, _ os.DirEntry, err error) error {
		return errors.Join(err, os.Lchown(p, 12345, 12345))
	}); err != nil {
		t.Fatal(err)
	}
	for name, err := range reads(real(t, &Real{Dir: r.Dir, Env: author})) {
		if err == nil || !strings.Contains(err.Error(), "dubious ownership") {
			t.Errorf("%s: %v; want git's refusal", name, err)
		}
	}
	if _, err := os.Stat(ran); err == nil {
		t.Error("a read ran a program that the repository of another user names")
	}
}

// Also in a repository of the person, a read starts neither a hook nor the program of core.fsmonitor.
func TestAReadStartsNoHook(t *testing.T) {
	r := keptRepo(t)
	command, ran := program(t)
	hooks := filepath.Join(t.TempDir(), "hooks")
	if err := os.Mkdir(hooks, 0o755); err != nil {
		t.Fatal(err)
	}
	script, err := os.ReadFile(command)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(hooks, "post-index-change"), script, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, kv := range [][2]string{{"core.fsmonitor", command}, {"core.hooksPath", hooks}} {
		if err := r.run("", "config", kv[0], kv[1]); err != nil {
			t.Fatal(err)
		}
	}
	later := time.Now().Add(time.Hour) // git writes the index again for the new time
	if err := os.Chtimes(filepath.Join(r.Dir, "a.md"), later, later); err != nil {
		t.Fatal(err)
	}
	for name, err := range reads(r) {
		if err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := os.Stat(ran); err == nil {
		t.Error("a read ran a program of the repository")
	}
}

// Settings of the person that the suite does not meet: git then names a file that was only touched, and colours the
// line of a refused push that SE gives.
func TestATouchedFileAndARefusedPushUnderSettings(t *testing.T) {
	r, remote := keptRepo(t), t.TempDir()
	run(t, remote, "init", "-q", "--bare", "-b", "main")
	run(t, r.Dir, "push", "-q", remote, "main")
	run(t, r.Dir, "commit", "-q", "--amend", "-m", "another")
	for _, kv := range [][2]string{{"diff.autoRefreshIndex", "false"}, {"color.ui", "always"}, {"color.transport", "always"}} {
		run(t, r.Dir, "config", kv[0], kv[1])
	}
	later := time.Now().Add(time.Hour)
	if err := os.Chtimes(filepath.Join(r.Dir, "a.md"), later, later); err != nil {
		t.Fatal(err)
	}
	if ch, err := r.Changed("HEAD"); err != nil || len(ch) > 0 {
		t.Errorf("a touched file: changed %v %v; want none", ch, err)
	}
	if err := r.Push(remote, "main"); err == nil || !strings.HasPrefix(Line(err), "! [rejected]") || strings.Contains(err.Error(), "\x1b") {
		t.Errorf("a refused push: %q; want its line first, and no colour", err)
	}
}

// A file of a remote is read in the temp folder only: not under GIT_DIR, which git gives to its hooks, and also where the
// person lets git take no bare repository by itself.
func TestAFileOfARemoteLeavesTheRepositoryAlone(t *testing.T) {
	r, far := keptRepo(t), keptRepo(t)
	run(t, far.Dir, "tag", "v1")
	shown := func(what string) {
		t.Helper()
		if b, err := r.ShowRemote(far.Dir, "v1", "a.md"); err != nil || string(b) != "a\n" {
			t.Errorf("%s: %q %v", what, b, err)
		}
	}
	r.Env = append(slices.Clone(author), "GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_0=safe.bareRepository", "GIT_CONFIG_VALUE_0=explicit")
	shown("safe.bareRepository")
	r.Env = author
	git := filepath.Join(r.Dir, ".git")
	t.Setenv("GIT_DIR", git)
	shown("GIT_DIR")
	for _, name := range []string{"FETCH_HEAD", "shallow"} {
		if _, err := os.Stat(filepath.Join(git, name)); err == nil {
			t.Errorf("the repository of the hook got the file %s", name)
		}
	}
}
