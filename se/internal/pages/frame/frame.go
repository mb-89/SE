// Package frame is SE's page frame (PG1.1): it writes a page as a small obs vault and makes one self-contained HTML
// file of it with obs-document and obs-html, in the style of a style folder (DEC-U40). SE holds no HTML template
// and no look of its own; the one CSS rule it adds hides the live status in the band (F13).
package frame

import (
	"cmp"
	"crypto/rand"
	"errors"
	"fmt"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"

	sio "se/internal/io"
)

// Note is one note of the vault: a view or an item.
type Note struct {
	Slug   string         // the file name without .md: lower-case letters, digits and hyphens
	Title  string         // the note's title
	Fields map[string]any // more front-matter fields; not "title"
	Body   string         // Markdown
}

// View is one tab of the page: a top-level chapter, with its items as its children.
type View struct {
	Note
	Items []Note
	// Unlisted are notes of the vault that the contents do not list (PG1.4 V9): obs-html opens a table row of such a
	// note in place, and a link to one in a floating window.
	Unlisted []Note
}

// Page is what SE gives the frame.
type Page struct {
	Title  string
	Views  []View
	Layout string            // obs-html's layout of the page; "" is app (F2)
	Files  map[string]string // more files of the vault by path, such as obs's comment overlay files (PG3.1)
}

// Runner runs one program sealed, cut off from git and the network (the programs module, C38 and C9).
type Runner interface {
	Sealed(name string, args []string, stdin string) (sio.Result, error)
}

// Clock gives the time.
type Clock interface{ Now() time.Time }

// Frame builds pages. It reaches the files, the programs and the clock through doors that a main builds (AT1.5
// B9): the frame is no door.
type Frame struct {
	// Programs gives a runner whose programs get env ("NAME=value") on top of their environment.
	Programs func(env []string) Runner
	// Files is the files door: it reads the style folder and the page, and writes the temporary vault in Temp.
	Files sio.Files
	Clock Clock
	Style string // a style folder: a checkout of obs-html-style-generic (DEC-U40); "" is the style that obs-html has
	Temp  string // the folder for the temporary vault: an absolute path in the temp folder of Files
}

// writer is the element that writes the vault and removes a failed page.
const writer = "PG1 Pages"

// Snippet is the CSS snippet of the vault (F13): the band shows nothing technical. obs-html on its provisional
// branch shows the live status in the band and has no option to move it into the menu; this rule hides it there.
const Snippet = "/* SE (PG1.1, F13): nothing technical in the band; the live status waits for its place in the menu. */\n" +
	"[data-top-band] .live-status { display: none; }\n"

const snippetName = "se-band"

var slugRE = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// Own gives a path in the temp folder that no other page has, also one that another project makes at the same time.
func (f Frame) Own() string {
	return filepath.Join(f.Temp, "se-page-"+strings.ToLower(rand.Text()))
}

func refuse(format string, a ...any) error { return &sio.Refused{Msg: fmt.Sprintf(format, a...)} }

func checkNote(n Note, seen map[string]bool) error {
	if !slugRE.MatchString(n.Slug) || n.Slug == "manifest" {
		return refuse("the note slug %q is not allowed; remedy: use lower-case letters, digits and hyphens, not \"manifest\"", n.Slug)
	}
	if seen[n.Slug] {
		return refuse("the note slug %q is used twice; remedy: give each view and item its own slug", n.Slug)
	}
	seen[n.Slug] = true
	if strings.TrimSpace(n.Title) == "" || strings.ContainsAny(n.Title, "[]|\n\r") {
		return refuse("the title %q of note %s is not allowed; remedy: a title on one line, without [, ] or |", n.Title, n.Slug)
	}
	if _, ok := n.Fields["title"]; ok {
		return refuse("note %s has a field \"title\"; remedy: give the title in Title, not in Fields", n.Slug)
	}
	return nil
}

// frontMatter writes the title first, then the other fields in name order.
func frontMatter(title string, fields map[string]any) (string, error) {
	b, err := yaml.Marshal(struct {
		Title  string
		Fields map[string]any `yaml:",inline"`
	}{title, fields})
	return "---\n" + string(b) + "---\n", err
}

// Vault gives the files of the page's vault, by path in the vault: the manifest with the app layout and the views
// in order (F2, F3), one note per view and item, and the band snippet (F13).
func Vault(p Page) (map[string]string, error) {
	if strings.TrimSpace(p.Title) == "" || strings.ContainsAny(p.Title, "\n\r") {
		return nil, refuse("the page title %q is not allowed; remedy: a title on one line", p.Title)
	}
	if len(p.Views) == 0 {
		return nil, refuse("the page %q has no view; remedy: give the page at least one view", p.Title)
	}
	files := map[string]string{}
	seen := map[string]bool{}
	var order strings.Builder
	var notes, unlisted []Note
	for _, v := range p.Views {
		notes, unlisted = append(append(notes, v.Note), v.Items...), append(unlisted, v.Unlisted...)
		fmt.Fprintf(&order, "- [[%s|%s]]\n", v.Slug, v.Title)
		for _, n := range v.Items {
			fmt.Fprintf(&order, "  - [[%s|%s]]\n", n.Slug, n.Title)
		}
	}
	for _, n := range append(notes, unlisted...) { // the unlisted ones last, so a refusal names the listed note first
		if err := checkNote(n, seen); err != nil {
			return nil, err
		}
		fm, err := frontMatter(n.Title, n.Fields)
		if err != nil {
			return nil, fmt.Errorf("note %s: %w", n.Slug, err)
		}
		files[n.Slug+".md"] = fm + "\n# " + n.Title + "\n\n" + strings.TrimSpace(n.Body) + "\n"
	}
	fm, err := frontMatter(p.Title, map[string]any{
		"obsHtml": map[string]any{"layout": cmp.Or(p.Layout, "app"), "appearance": "system", "cssSnippets": []string{snippetName}},
	})
	if err != nil {
		return nil, err
	}
	files["manifest.md"] = fm + "\n" + order.String()
	files[".obsidian/snippets/"+snippetName+".css"] = Snippet
	for name, body := range p.Files {
		clean := path.Clean(name)
		_, taken := files[clean]
		if name == "" || clean != name || path.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, "../") || taken {
			return nil, refuse("the file %q cannot go into the vault: it leaves the vault or replaces a file of the "+
				"frame; remedy: give a clean relative path that no view or item uses", name)
		}
		files[clean] = body
	}
	return files, nil
}

// CheckStyle refuses a folder that is no style folder: it must hold the files style.css and assets.json (F4).
func CheckStyle(files sio.Files, dir string) error {
	for _, f := range []string{"style.css", "assets.json"} {
		if _, err := files.Read(filepath.Join(dir, f)); errors.Is(err, sio.ErrNotFound) {
			return refuse("the style folder %s has no %s; remedy: check out obs-html-style-generic on the branch %s "+
				"(git clone -b %s https://github.com/mb-89/obs-html-style-generic) and give its folder", dir, f, sio.ObsStyleBranch, sio.ObsStyleBranch)
		} else if err != nil {
			return err
		}
	}
	return nil
}

// Build writes the page as one HTML file at out. It checks the style, writes the vault into a temporary folder,
// runs obs-document and obs-html sealed with the clock's time as the build time, and refuses a page that loads
// from outside its file (F4 to F11). On a failure no page stays at out.
func (f Frame) Build(p Page, out string) (err error) {
	var args []string
	if f.Style != "" {
		if err := CheckStyle(f.Files, f.Style); err != nil {
			return err
		}
		args = []string{"--style", f.Style}
	}
	files, err := Vault(p)
	if err != nil {
		return err
	}
	tmp := f.Own()
	root := filepath.Join(tmp, "vault")
	doc := filepath.Join(tmp, "document.json")
	defer func() { _ = f.Files.RemoveAll(tmp, writer) }()
	defer func() {
		if err != nil {
			_ = f.Files.Remove(out, writer)
		}
	}()
	for name, body := range files {
		if err := f.Files.Write(filepath.Join(root, filepath.FromSlash(name)), []byte(body), writer); err != nil {
			return err
		}
	}
	r := f.Programs([]string{"SOURCE_DATE_EPOCH=" + strconv.FormatInt(f.Clock.Now().Unix(), 10)})
	if err := run(r, "obs-document", "--source", filepath.Join(root, "manifest.md"), "--document", doc); err != nil {
		return err
	}
	if err := run(r, "obs-html", append([]string{doc, out}, args...)...); err != nil {
		return err
	}
	b, err := f.Files.Read(out)
	if err != nil {
		return fmt.Errorf("obs-html wrote no page at %s: %w", out, err)
	}
	if loads := Offline(b); len(loads) > 0 {
		return refuse("the page would load from outside its file: %s; remedy: embed the resource or remove it from the note",
			strings.Join(loads, "; "))
	}
	return nil
}

func run(r Runner, name string, args ...string) error {
	res, err := r.Sealed(name, args, "")
	if err != nil {
		return err
	}
	if res.Exit != 0 {
		return fmt.Errorf("%s failed (exit %d): %s", name, res.Exit, cmp.Or(strings.TrimSpace(res.Stderr), strings.TrimSpace(res.Stdout)))
	}
	return nil
}
