package delegation

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"kern/v4/git"
)

// A bare name in se.toml's [outside] lies beside the checkout's home, its origin; without an origin
// it is refused, naming the entry (tests/test_work_ticket_issues.py held the Python original to it,
// before the turn start's outside part went to Go).

type originOnly struct{ url string }

func (o originOnly) Run(_ context.Context, c git.Command) (string, error) {
	if o.url != "" && strings.Join(c.Args, " ") == "remote get-url origin" {
		return o.url + "\n", nil
	}
	return "", &git.Error{Command: c, Code: 2, Stderr: "error: No such remote 'origin'", Err: errors.New("exit status 2")}
}

func TestAnOutsideBareNameLiesBesideTheCheckoutHome(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "se.toml"), []byte("[outside]\n\"repo\" = 10\n\"other\" = 0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	restore := git.Use(originOnly{})
	_, err := outsideCutoffs(context.Background(), root)
	restore()
	if err == nil || !strings.Contains(err.Error(), "[outside] entry 'repo' is a bare name: ") || !strings.Contains(err.Error(), "origin") {
		t.Fatalf("without an origin: %v", err)
	}
	restore = git.Use(originOnly{"https://git.example/owner/repo.git"})
	defer restore()
	found, err := outsideCutoffs(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	if want := []cutoff{{"git.example/owner/repo", 10}, {"git.example/owner/other", 0}}; !reflect.DeepEqual(found, want) {
		t.Fatalf("cut-offs %v, want %v", found, want)
	}
}
