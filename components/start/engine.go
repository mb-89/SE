package start

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"se/components/template"
)

// PinnedRemedy is how a session comes to run the binary its checkout pins: the start places and
// runs it (docs/boot.md "Versions and self-tests").
const PinnedRemedy = "restart the session, whose start places and runs the pinned binary"

var (
	templateNamed   = regexp.MustCompile(`templates/([\w.-]+)\.md`)
	templateVersion = regexp.MustCompile(`(?m)^version:[ \t]*["']?([^"'\s]+)`)
)

// TemplateVersion is the version the front matter of root's templates/<name>.md declares, "" where
// it declares none.
func TemplateVersion(root, name string) string {
	data, err := os.ReadFile(filepath.Join(root, template.TemplatesFolder, name+".md"))
	if err != nil {
		return ""
	}
	if m := templateVersion.FindSubmatch(data); m != nil {
		return string(m[1])
	}
	return ""
}

// EngineLine is what the session is told where its template engine, the se binary that runs
// (running), is older than the one root pins (pinned): it asks that binary to load root's
// templates as its working tree holds them (`template show --tree`), and where it cannot, one line
// naming the template it refused with its version, both binaries' versions and the update. Each
// gate then runs the checkout's own engine or refuses, naming the same, and never skips the check
// (scripts/go_door.py `call`). Nothing where the binary is current, or loads the templates.
func EngineLine(ctx context.Context, feed Feed, binary, running, pinned, root string) []string {
	older, ok := ParseVersion(running)
	newer, ok2 := ParseVersion(pinned)
	if binary == "" || root == "" || !ok || !ok2 || !older.less(newer) {
		return nil
	}
	names, _ := filepath.Glob(filepath.Join(root, template.TemplatesFolder, "*.md"))
	if len(names) == 0 || feed == nil {
		return nil
	}
	sort.Strings(names)
	request, err := os.CreateTemp("", "se-engine-*.json")
	if err != nil {
		return nil
	}
	defer os.Remove(request.Name())
	data, _ := json.Marshal(map[string]string{"template": strings.TrimSuffix(filepath.Base(names[0]), ".md")})
	request.Write(data)
	request.Close()
	ctx, cancel := context.WithTimeout(ctx, LoadTimeout)
	defer cancel()
	_, errs, code, err := feed(ctx, root, []string{binary, "template", "show", "--root", root, "--tree"}, request.Name())
	if err != nil || code == 0 {
		return nil
	}
	refused := "the checkout's templates"
	if m := templateNamed.FindStringSubmatch(errs); m != nil {
		refused = "templates/" + m[1] + ".md"
		if v := TemplateVersion(root, m[1]); v != "" {
			refused += " " + v
		}
	}
	return []string{"Templates: the running se binary " + running + " cannot load " + refused + " of " +
		filepath.ToSlash(root) + ", which pins se " + pinned + "; each gate runs the checkout's own engine or refuses, " +
		"never skips the check. To update: " + PinnedRemedy + "."}
}
