package publiccheck

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var leak = "/" + "home/alice"

// secret is a local term's sample, its regex `example-secret\w*`.
const secretTerm = `example-secret\w*`

func TestACleanRepositoryPassesNamingTheSECommit(t *testing.T) {
	r := newRepo(t)
	r.commit(map[string]string{"README.md": "Paths look like C:" + bs + "Users" + bs + "<name>.\n"}, "Add files")
	out, code := r.run(Options{})
	expect(t, out, code, 0, passed(r, 1, 1))
	lacks(t, out, "warning")
}

func TestAProjectWithoutAnSEPinPassesNamingTheSECommitThatRan(t *testing.T) {
	r := newRepo(t)
	r.commit(map[string]string{"se.toml": "[project]\nversion = \"1.0.0\"\n"}, "Add files")
	out, code := r.run(Options{})
	expect(t, out, code, 0, passed(r, 1, 1))
}

func TestAFileHitNamesItsPlaceAndLabelOnly(t *testing.T) {
	r := newRepo(t)
	r.commit(map[string]string{"notes.txt": "first\nsee " + "/" + "home/alice/project\n"}, "Add files")
	out, code := r.run(Options{})
	expect(t, out, code, 1, "notes.txt:2:5: user-profile-path")
	lacks(t, out, "alice")
}

func TestAFileNameHit(t *testing.T) {
	r := newRepo(t)
	r.commit(map[string]string{"alice" + at + "corp.test.txt": "clean\n"}, "Add files")
	out, code := r.run(Options{})
	expect(t, out, code, 1, "(file name): email-address")
}

func TestABinaryFileHitIsNamedByItsLineWithoutItsNULs(t *testing.T) {
	r := newRepo(t)
	var payload []byte
	for _, c := range "C:" + bs + "Users" + bs + "alice" {
		payload = append(payload, byte(c), 0)
	}
	r.commit(map[string]string{"image.bin": "\x89PNG\x00\x01\n" + string(payload) + "\x00\xff"}, "Add files")
	out, code := r.run(Options{})
	expect(t, out, code, 1, "image.bin:2:1 (binary): user-profile-path")
}

func TestAPublicTermIsFound(t *testing.T) {
	r := newRepo(t)
	r.commit(map[string]string{"notes.md": "Mirror at https://acme" + ".ghe" + ".com/x\n"}, "Add files")
	out, code := r.run(Options{})
	expect(t, out, code, 1, "notes.md:1:19: enterprise-github-host")
}

func TestALocalTermIsNamedByItsLineNeverItsText(t *testing.T) {
	r := newRepo(t)
	r.write(LocalFile, "# kept private\n\n"+secretTerm+"\n")
	r.commit(map[string]string{"src/app.py": "print('built for Example-SecretCorp')\n"}, "Port the Example-SecretCorp tool")
	out, code := r.run(Options{})
	expect(t, out, code, 1, "src/app.py:1:18: local-term:3", "message:1: local-term:3")
	lacks(t, out, "secret")
}

func TestALinkedWorktreeWithoutALocalListUsesItsMainCheckouts(t *testing.T) {
	root := t.TempDir()
	main, worktree := filepath.Join(root, "main"), filepath.Join(root, "worktree")
	gitdir := filepath.Join(main, ".git", "worktrees", "worktree")
	for _, dir := range []string{gitdir, worktree} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	writeFile(t, filepath.Join(gitdir, "commondir"), "../..\n")
	writeFile(t, filepath.Join(worktree, ".git"), "gitdir: "+gitdir+"\n")
	writeFile(t, filepath.Join(main, LocalFile), secretTerm+"\n")
	found, err := LoadLocal(worktree, "")
	if err != nil || found == nil || len(found.Terms) != 1 || found.Terms[0].Label != "local-term:1" {
		t.Fatalf("the worktree's list: %+v, %v", found, err)
	}
	writeFile(t, filepath.Join(worktree, LocalFile), "other\n")
	if got := LocalListPath(worktree); got != filepath.Join(worktree, LocalFile) {
		t.Fatalf("a worktree's own list is %s", got)
	}
}

func TestASubmoduleWithoutALocalListDoesNotUseItsSuperprojects(t *testing.T) {
	root := t.TempDir()
	superproject := filepath.Join(root, "super")
	submodule := filepath.Join(superproject, "sub")
	gitdir := filepath.Join(superproject, ".git", "modules", "sub")
	for _, dir := range []string{gitdir, submodule} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	writeFile(t, filepath.Join(submodule, ".git"), "gitdir: "+gitdir+"\n")
	writeFile(t, filepath.Join(superproject, LocalFile), secretTerm+"\n")
	if got := LocalListPath(submodule); got != filepath.Join(submodule, LocalFile) {
		t.Fatalf("the submodule's list is %s", got)
	}
	if found, err := LoadLocal(submodule, ""); found != nil || err != nil {
		t.Fatalf("the submodule read %+v, %v", found, err)
	}
}

func writeFile(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestPathsWithLocalTermsAreRedacted(t *testing.T) {
	r := newRepo(t)
	r.write(LocalFile, secretTerm+"\n")
	r.commit(map[string]string{"src/example-secretTools/app.py": "x = 1\nbuilt by example-secret\n",
		"docs/alice" + at + "corp.test.md": leak + "\n"}, "Add files")
	out, code := r.run(Options{})
	expect(t, out, code, 1)
	for _, line := range []string{"src/<local-term:1>/app.py (file name): local-term:1",
		"src/<local-term:1>/app.py:2:10: local-term:1", "docs/<email-address>:1:1: user-profile-path"} {
		if !has(out, line) {
			t.Fatalf("no line %q:\n%s", line, out)
		}
	}
	lacks(t, out, "secret", "alice")
}

func TestALocalOverrideSilencesAPublicTerm(t *testing.T) {
	r := newRepo(t)
	r.write(LocalFile, "off:email-address  # this source lists contact addresses by design\n")
	r.commit(map[string]string{"contacts.md": "alice" + at + "corp.test\n", "home.md": leak + "\n"}, "Add files")
	out, code := r.run(Options{})
	expect(t, out, code, 1, "home.md:1:1: user-profile-path")
	lacks(t, strings.ReplaceAll(out, "off locally: email-address", ""), "email-address")
	if !strings.Contains(last(out), "public entries off locally: email-address") {
		t.Fatalf("the verdict names no switched-off label:\n%s", out)
	}
}

func TestAMalformedLocalListIsASetupError(t *testing.T) {
	for _, c := range []struct{ line, err string }{
		{"off:email-address\n", ".public-check.local:1: write '<regex>', 'remote:<remote name> <regex>', " +
			"'off:<public label>  # reason' or 'allow:<path> local-term:<n>  # reason'"},
		{"remote:mirror\n", ".public-check.local:1: write 'remote:<remote name> <regex>'"},
		{"remote: example-secret\n", ".public-check.local:1: write 'remote:<remote name> <regex>'"},
		{"remote:mirror example-secret(\n", ".public-check.local:1 is not a valid regex"},
		{"off:no-such-label  # why\n", ".public-check.local:1: no public entry is labelled 'no-such-label'"},
		{"example-secret(\n", ".public-check.local:1 is not a valid regex"},
	} {
		r := newRepo(t)
		r.write(LocalFile, c.line)
		out, code := r.run(Options{})
		expect(t, out, code, 2, c.err)
		lacks(t, out, "secret")
	}
}

// mirrored is a made-up remote `mirror` that holds nothing, and a commit whose file and message
// hold a term of the local list; it answers that commit.
func mirrored(r *fakeRepo) string {
	r.addRemote("mirror", "")
	return r.commit(map[string]string{"src/app.py": "print('built for Example-SecretCorp')\n"}, "Port the Example-SecretCorp tool")
}

func TestARemoteTermAppliesOnlyToAPushToItsRemote(t *testing.T) {
	for _, c := range []struct {
		name    string
		options Options
		applies bool
	}{
		{"no destination", Options{}, false},
		{"another remote", Options{Rev: "HEAD", Remote: "origin"}, false},
		{"its remote", Options{Rev: "HEAD", Remote: "mirror"}, true},
	} {
		r := newRepo(t)
		r.write(LocalFile, "remote:mirror "+secretTerm+"\n")
		head := mirrored(r)
		out, code := r.run(c.options)
		if !c.applies {
			expect(t, out, code, 0)
		} else {
			expect(t, out, code, 1, "commit "+short(head)+" src/app.py:1:18: local-term:1",
				"commit "+short(head)+" message:1: local-term:1",
				"gating HEAD --not --remotes=mirror, the commits mirror does not hold yet")
		}
		lacks(t, out, "secret")
	}
}

func TestARemoteTermNamingNoRemoteIsWarnedAboutByLine(t *testing.T) {
	r := newRepo(t)
	r.write(LocalFile, "# kept\nremote:mirorr "+secretTerm+"\n")
	out, code := r.run(Options{})
	expect(t, out, code, 0, ".public-check.local:2: no remote of this checkout is named 'mirorr', so its term applies to no push")
}

func TestTheAllowLineOfARemoteTermAppliesWithItsTerm(t *testing.T) {
	r := newRepo(t)
	r.write(LocalFile, "remote:mirror "+secretTerm+"\nallow:src/app.py local-term:1  # the tool's own name\n")
	mirrored(r)
	away, code := r.run(Options{Rev: "HEAD", Remote: "origin"})
	expect(t, away, code, 0)
	lacks(t, away, "unused")
	there, code := r.run(Options{Rev: "HEAD", Remote: "mirror"})
	expect(t, there, code, 1, "message:1: local-term:1")
	lacks(t, there, "src/app.py")
}

func TestRemoteNeedsTheCommitPushed(t *testing.T) {
	r := newRepo(t)
	out, code := r.run(Options{Remote: "mirror"})
	expect(t, out, code, 2, "--remote needs --rev: it names the commit pushed to that remote")
}

func TestATrackedLocalListIsRefused(t *testing.T) {
	for _, mode := range []Options{{}, {Staged: true}, {Rev: "HEAD"}} {
		r := newRepo(t)
		r.commit(map[string]string{"README.md": "clean\n"}, "Add files")
		r.add(LocalFile)
		r.commitIndex("Track the local list")
		out, code := r.run(mode)
		expect(t, out, code, 2, ".public-check.local is tracked by git, but a local list is never checked in: run "+
			"git rm --cached .public-check.local, then ignore it")
	}
}

func TestALocalListTrackedOnlyInTheCheckedCommitIsRefused(t *testing.T) {
	r := newRepo(t)
	r.commit(map[string]string{"README.md": "clean\n"}, "Add files")
	r.add(LocalFile)
	r.commitIndex("Track the local list")
	delete(r.index, LocalFile)
	out, code := r.run(Options{Rev: "HEAD"})
	expect(t, out, code, 2, ".public-check.local is tracked by git")
}

func TestTheMachineListIsRefusedWithItsRemedy(t *testing.T) {
	for _, configure := range []string{"default", "variable"} {
		r := newRepo(t)
		machine := filepath.Join(t.TempDir(), "elsewhere.txt")
		if configure == "default" {
			machine = filepath.Join(Home(), ".se", "private-terms.txt")
			if err := os.MkdirAll(filepath.Dir(machine), 0o755); err != nil {
				t.Fatal(err)
			}
		} else {
			t.Setenv(MachineEnv, machine)
		}
		writeFile(t, machine, "example-secret\n")
		r.commit(map[string]string{"README.md": "clean\n"}, "Add files")
		out, code := r.run(Options{})
		expect(t, out, code, 2, "the machine-level term list", "is retired: move its terms into <source>/.public-check.local, "+
			"the local list at the root of each repository or vault that needs them")
		lacks(t, out, "secret", filepath.Dir(machine))
		t.Setenv(MachineEnv, "")
	}
}

func TestTheVariableOfTheRetiredCloudListIsNoSource(t *testing.T) {
	r := newRepo(t)
	term := "zorbl" + "quux" // a made-up term, written apart so this file never holds it whole
	r.commit(map[string]string{"README.md": "made at " + term + "\n"}, "Port the "+term+" tool", as(term+" <"+r.email+">"))
	unset, before := r.run(Options{})
	t.Setenv("SE_PUBLIC_CHECK_TERMS", term+"\n")
	out, code := r.run(Options{})
	expect(t, out, code, 0)
	if out != unset || code != before {
		t.Fatalf("the variable changed the check:\n%s\n%s", unset, out)
	}
}

func TestAMissingLocalListWarns(t *testing.T) {
	r := newRepo(t)
	r.remove(LocalFile)
	r.commit(map[string]string{"README.md": "clean\n"}, "Add files")
	out, code := r.run(Options{})
	expect(t, out, code, 0, "public-check: warning: no local list (.public-check.local); only the public list was checked")
}
