// se:template se/go-package 1.0.0

package delivery_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kern/v4/git"
	"kern/v4/git/gitfake"
	"se/components/delivery"
)

// project is a checkout on kern's fake git in its own folder, with an own home (no machine-local
// config but the test's), its se.toml holding seToml.
func project(t *testing.T, seToml string) (string, *gitfake.Fake) {
	t.Helper()
	ownHome(t)
	fake := gitfake.New()
	t.Cleanup(git.Use(fake))
	root := t.TempDir()
	if resolved, err := filepath.EvalSymlinks(root); err == nil {
		root = resolved
	}
	if _, err := git.Run(context.Background(), root, "init", "-b", "main"); err != nil {
		t.Fatal(err)
	}
	if seToml != "" {
		write(t, filepath.Join(root, "se.toml"), seToml)
	}
	return root, fake
}

// ownHome gives the test an empty home of its own: HOME, and USERPROFILE, which is the home
// Windows reads, so no test reads or writes the machine's ~/.se/local.toml.
func ownHome(t *testing.T) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// run runs `se delivery <args>`: its exit code, stdout and stderr.
func run(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errs bytes.Buffer
	code := delivery.Run(args[0], args[1:], strings.NewReader(""), &out, &errs)
	return code, out.String(), errs.String()
}

func config(t *testing.T, root, key string) string {
	t.Helper()
	out, err := git.Run(context.Background(), root, "config", "--local", "--get", key)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

// The identity step (as setup, the session start and sync run it) gives the checkout's local
// config the project identity and turns signing off, so a host's global commit.gpgsign signs
// nothing with a key that matches no project identity (docs/settings.md "Project settings").
func TestTheIdentityStepSetsTheProjectIdentityAndTurnsSigningOff(t *testing.T) {
	root, _ := project(t, "[project]\nidentity = \"alice <alice@example.com>\"\n")
	if _, err := git.Run(context.Background(), root, "config", "commit.gpgsign", "true"); err != nil {
		t.Fatal(err)
	}
	code, out, errs := run(t, "identity", "--worktree", root)
	if code != 0 {
		t.Fatalf("identity exits %d: %s", code, errs)
	}
	if want := "Commit identity of " + root + " set to alice from project.identity in " + filepath.Join(root, "se.toml") + "\n"; out != want {
		t.Fatalf("identity says %q, want %q", out, want)
	}
	if got := [3]string{config(t, root, "user.name"), config(t, root, "user.email"), config(t, root, "commit.gpgsign")}; got != [3]string{"alice", "alice@example.com", "false"} {
		t.Fatalf("the local config holds %v", got)
	}
}

// The machine-local public_identity wins over se.toml's, for origin's repository before the
// top-level one, and names its file as its source.
func TestTheMachineLocalPublicIdentityWinsForOriginsRepository(t *testing.T) {
	root, _ := project(t, "[project]\nidentity = \"alice <alice@example.com>\"\n")
	if _, err := git.Run(context.Background(), root, "config", "remote.origin.url", "https://github.com/acme/app.git"); err != nil {
		t.Fatal(err)
	}
	write(t, delivery.LocalConfigPath(), "public_identity = \"bob <bob@example.com>\"\n[repos.\"github.com/acme/app\"]\npublic_identity = \"carol <carol@example.com>\"\n")
	code, out, errs := run(t, "identity", "--worktree", root)
	if code != 0 || !strings.Contains(out, "set to carol from public_identity in "+delivery.LocalConfigPath()) {
		t.Fatalf("identity exits %d: %s%s", code, out, errs)
	}
	if config(t, root, "user.email") != "carol@example.com" {
		t.Fatalf("user.email is %q", config(t, root, "user.email"))
	}
}

// Without an identity in either config, git's own stays and the step says so; a malformed one is
// refused, naming its setting and the form it takes.
func TestWithoutAnIdentityGitsOwnStaysAndAMalformedOneIsRefused(t *testing.T) {
	root, _ := project(t, "")
	code, out, _ := run(t, "identity", "--worktree", root)
	if code != 0 || out != "No commit identity configured for "+root+"; git's own user.name and user.email stay\n" {
		t.Fatalf("identity exits %d: %q", code, out)
	}
	write(t, filepath.Join(root, "se.toml"), "[project]\nidentity = \"alice\"\n")
	code, _, errs := run(t, "identity", "--worktree", root)
	if code != 1 || !strings.Contains(errs, `error: project.identity in `+filepath.Join(root, "se.toml")+` must have the form "Name <email>"`) {
		t.Fatalf("a malformed identity exits %d: %s", code, errs)
	}
}

// A worktree that is no folder is refused, and a missing --worktree is a usage error.
func TestTheWorktreeMustBeAnExistingFolder(t *testing.T) {
	project(t, "")
	code, _, errs := run(t, "identity", "--worktree", filepath.Join(t.TempDir(), "gone"))
	if code != 1 || !strings.Contains(errs, "error: Worktree is not an existing directory: ") {
		t.Fatalf("a missing worktree exits %d: %s", code, errs)
	}
	if code, _, _ := run(t, "identity"); code != 2 {
		t.Fatalf("no --worktree exits %d, want the usage error's 2", code)
	}
}

// A machine-local public_identity of the wrong form is refused, naming the machine-local config.
func TestAMalformedPublicIdentityIsRefusedNamingTheMachineLocalConfig(t *testing.T) {
	root, _ := project(t, "[project]\nidentity = \"alice <alice@example.com>\"\n")
	write(t, delivery.LocalConfigPath(), "public_identity = \"mb\"\n")
	code, _, errs := run(t, "identity", "--worktree", root)
	if code != 1 || !strings.Contains(errs, "public_identity in "+delivery.LocalConfigPath()+` must have the form "Name <email>"`) {
		t.Fatalf("a malformed public identity exits %d: %s", code, errs)
	}
}
