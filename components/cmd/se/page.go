// se:template se/go-package 1.0.0

package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"se/components/render/obs"
	"se/components/render/timeline"
	"se/components/template"
	workqueue "se/components/work-queue"
)

// pageTemplate is the template the person's page fills: templates/work-queue.md.
const pageTemplate = "work-queue"

// pageFolder is where the page goes: a folder of its own under the system's temporary folder,
// never a repository or a worktree.
var pageFolder = func() string { return filepath.Join(os.TempDir(), "se-work-queue") }

// queuePage is the person's view of the work queue (workqueue.Page): it fills the template
// work-queue with the queue (workqueue.PageFields) through SE's Go template engine, builds it with
// obs-html through render's obs door, as the Timeline builds its page, into one page under the
// temporary folder, and opens it where a browser can; it answers the page's path and whether it
// opened it. The SE it builds with is the one `se agent` loads (findHome), else the checkout the
// binary serves where it is SE's.
func queuePage(q workqueue.Queue, role string) (string, bool, error) {
	claude, _ := exec.LookPath("claude")
	home, _ := findHome("", os.LookupEnv, &markets{claude: claude, stderr: io.Discard})
	if home == "" {
		if wd, err := os.Getwd(); err == nil && isSE(wd) {
			home = wd
		}
	}
	if home == "" {
		return "", false, fmt.Errorf("no SE found to build the page with: run SE's RUNME, or ask with --text")
	}
	manifest, err := pageManifest(q, role, home)
	if err != nil {
		return "", false, err
	}
	destination := filepath.Join(pageFolder(), "work-queue.html")
	var said strings.Builder
	if code := timeline.Build(context.Background(), obs.New(home, &said), map[string]string{"manifest.md": manifest},
		destination, q.Since.UTC().Format("2006-01-02T15:04:05Z"), &said); code != 0 {
		return "", false, fmt.Errorf("obs-html could not build the page: %s", strings.TrimSpace(said.String()))
	}
	return destination, openPage(destination), nil
}

// pageManifest is the page's one note: its title, then the filled template's body.
func pageManifest(q workqueue.Queue, role, se string) (string, error) {
	cat, err := template.CatalogAt(se, template.SERepository, se)
	if err != nil {
		return "", err
	}
	t, ok := cat[pageTemplate]
	if !ok {
		return "", fmt.Errorf("SE at %s holds no template %s", se, pageTemplate)
	}
	head, queue, read := workqueue.PageFields(q, role)
	items := make([]any, len(queue))
	for i, line := range queue {
		items[i] = line
	}
	doc, _, _, err := template.FillDocument(t, template.Object{{Key: "head", Value: head}, {Key: "queue", Value: items},
		{Key: "read", Value: read}}, "", nil, "")
	if err != nil {
		return "", fmt.Errorf("the template %s: %v", pageTemplate, err)
	}
	if strings.HasPrefix(doc, "---\n") { // the fill's own front matter names its template, not the page
		if _, body, ok := strings.Cut(doc[4:], "\n---\n"); ok {
			doc = body
		}
	}
	return "---\ntitle: \"Work queue\"\n---\n\n" + doc, nil
}

// openPage opens the page in the default browser where one can open: never in a cloud session
// or on CI, and on Linux only with a display.
func openPage(path string) bool {
	if os.Getenv("CLAUDE_CODE_REMOTE") == "true" || os.Getenv("CI") != "" {
		return false
	}
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", path)
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", "", path)
	default:
		if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
			return false
		}
		cmd = exec.Command("xdg-open", path)
	}
	return cmd.Start() == nil
}
