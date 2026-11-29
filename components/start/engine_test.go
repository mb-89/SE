package start_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"se/components/start"
)

// SE#1988: an installed engine older than the checkout's templates is named at start, with the
// template and both versions, and the gate is not skipped.

type engineFeed struct {
	calls [][]string
	code  int
	errs  string
}

func (e *engineFeed) feed(_ context.Context, _ string, argv []string, _ string) (string, string, int, error) {
	e.calls = append(e.calls, argv)
	return "", e.errs, e.code, nil
}

func engineCheckout(t *testing.T) string {
	root := t.TempDir()
	write(t, filepath.Join(root, "templates", "go-module.md"), "---\nname: go-module\nversion: 1.4.0\nkind: code\n---\n")
	return root
}

func TestAnEngineOlderThanTheCheckoutsTemplatesIsNamedWithBothVersionsAndTheUpdate(t *testing.T) {
	root := engineCheckout(t)
	e := &engineFeed{code: 1, errs: "se template: templates: templates/go-module.md has unknown keys gofile\n"}
	line := start.EngineLine(context.Background(), e.feed, "/bin/se-3.1.0", "3.1.0", "3.2.0", root)
	equal(t, len(line), 1)
	for _, want := range []string{"se binary 3.1.0", "templates/go-module.md 1.4.0", "pins se 3.2.0", "never skips the check", start.PinnedRemedy} {
		if !strings.Contains(line[0], want) {
			t.Fatalf("%q lacks %q", line[0], want)
		}
	}
	equal(t, e.calls[0][:5], []string{"/bin/se-3.1.0", "template", "show", "--root", root})
	equal(t, start.TemplateVersion(root, "go-module"), "1.4.0")
}

func TestACurrentEngineIsNotAskedAndOneThatLoadsTheTemplatesSaysNothing(t *testing.T) {
	root := engineCheckout(t)
	e := &engineFeed{}
	equal(t, start.EngineLine(context.Background(), e.feed, "/bin/se-3.2.0", "3.2.0", "3.2.0", root), []string(nil))
	equal(t, len(e.calls), 0)
	equal(t, start.EngineLine(context.Background(), e.feed, "/bin/se-3.1.0", "3.1.0", "3.2.0", root), []string(nil))
	equal(t, len(e.calls), 1)
	os.RemoveAll(filepath.Join(root, "templates"))
	equal(t, start.EngineLine(context.Background(), e.feed, "/bin/se-3.1.0", "3.1.0", "3.2.0", root), []string(nil))
}
