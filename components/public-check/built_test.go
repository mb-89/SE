package publiccheck

// --built: a built page, or a folder of them, checked as a source of its own. Pages are written
// here from fragments, so no tracked file holds the value a test plants.

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"

	"kern/v4/cli"
)

// islandOf is obs's data island holding data: base64 gzip of its JSON, plain JSON, or another
// encoding.
func islandOf(t *testing.T, data any, encoding string) string {
	t.Helper()
	text, err := json.Marshal(data) // its < is written \u003c, as obs writes it
	if err != nil {
		t.Fatal(err)
	}
	if encoding == "plain" {
		return `<script id="artifact-data" type="application/json" data-artifact-data>` + string(text) + `</script>`
	}
	var packed bytes.Buffer
	writer := gzip.NewWriter(&packed)
	if _, err := writer.Write(text); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return `<script id="artifact-data" type="application/octet-stream" data-artifact-data data-compression="` + encoding +
		`" data-encoding="` + encoding + `">` + base64.StdEncoding.EncodeToString(packed.Bytes()) + `</script>`
}

func page(t *testing.T, body string, data any, encoding string) string {
	found := ""
	if data != nil {
		found = islandOf(t, data, encoding)
	}
	if body == "" {
		body = "<p>clean</p>"
	}
	return "<!doctype html>\n<html>\n<body>\n" + body + "\n" + found + "\n</body>\n</html>\n"
}

// site is a folder of built files beside the repository.
func site(t *testing.T, r *fakeRepo, files map[string]string) string {
	t.Helper()
	folder := filepath.Join(filepath.Dir(r.dir), "site")
	for name, content := range files {
		target := filepath.Join(folder, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatal(err)
		}
		writeFile(t, target, content)
	}
	return folder
}

func TestALocalTermInABuiltPageAttributeIsNamedByLineAndColumn(t *testing.T) {
	r := newRepo(t)
	r.write(LocalFile, "# kept private\n\n"+secretTerm+"\n")
	r.commit(map[string]string{"README.md": "clean\n"}, "Add files")
	folder := site(t, r, map[string]string{"index.html": page(t, `<a title="by Example-SecretCorp">x</a>`,
		map[string]any{"notes": []any{}}, "gzip")})
	out, code := r.run(Options{Built: filepath.Join(folder, "index.html")})
	expect(t, out, code, 1, "built:index.html:4:14: local-term:3", "public-check: FAILED with 1 hit(s) (1 built files, ")
	lacks(t, out, "secret", " commits")
}

func TestAnAddressInAGzipIslandIsNamedByItsFieldPath(t *testing.T) {
	r := newRepo(t)
	r.commit(map[string]string{"README.md": "clean\n"}, "Add files")
	address := "alice" + at + "corp.test"
	folder := site(t, r, map[string]string{"docs/index.html": page(t, "", map[string]any{"notes": []any{
		map[string]string{"id": "a", "html": "<p>clean</p>"}, map[string]string{"id": "b", "html": "<p>Write to " + address + "</p>"}}}, "gzip")})
	out, code := r.run(Options{Built: folder})
	expect(t, out, code, 1, "built:docs/index.html artifact-data notes[1].html: email-address")
	lacks(t, out, address, "corp")
}

func TestAKeyAndAPlainIslandAreScannedByLineAndByFieldPath(t *testing.T) {
	r := newRepo(t)
	r.write(LocalFile, secretTerm+"\n")
	r.commit(map[string]string{"README.md": "clean\n"}, "Add files")
	folder := site(t, r, map[string]string{"p.html": page(t, "", map[string]any{"Example-SecretCorp": map[string]int{"x": 1}}, "plain")})
	out, code := r.run(Options{Built: filepath.Join(folder, "p.html")})
	// the raw text of a plain island is read by line too
	expect(t, out, code, 1, "built:p.html artifact-data <local-term:1> (the key): local-term:1", "built:p.html:5:")
	lacks(t, out, "secret")
}

func TestABuiltFileNameHitIsRedacted(t *testing.T) {
	r := newRepo(t)
	r.write(LocalFile, secretTerm+"\n")
	r.commit(map[string]string{"README.md": "clean\n"}, "Add files")
	folder := site(t, r, map[string]string{"example-secretcorp/index.html": page(t, "", nil, "")})
	out, code := r.run(Options{Built: folder})
	expect(t, out, code, 1, "built:<local-term:1>/index.html (file name): local-term:1")
	lacks(t, out, "secret")
}

func TestCleanBuiltPagesPassAndNoAllowEntryApplies(t *testing.T) {
	r := newRepo(t)
	r.commit(map[string]string{AllowFile: "# reasoned\nnowhere.txt:1\n", "README.md": "clean\n"}, "Add files")
	folder := site(t, r, map[string]string{"index.html": page(t, "", map[string]any{"notes": []any{map[string]string{"html": "<p>clean</p>"}}}, "gzip"),
		"timeline.html": page(t, "", nil, ""), "assets/app.js": "console.log(1)\n"})
	for target, count := range map[string]string{filepath.Join(folder, "index.html"): "1", folder: "3"} {
		out, code := r.run(Options{Built: target})
		expect(t, out, code, 0, "public-check: passed ("+count+" built files, se "+seHead[:7]+")")
		lacks(t, out, "allow", "verdict recorded")
	}
}

func TestBuiltFilesAreReadInTheSortedOrderOfTheirRelativePaths(t *testing.T) {
	r := newRepo(t)
	files, err := BuiltFiles(site(t, r, map[string]string{"b/z.html": "z", "a.html": "a", "b/a.html": "b"}))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, file := range files {
		names = append(names, file.Path)
	}
	if !reflect.DeepEqual(names, []string{"a.html", "b/a.html", "b/z.html"}) {
		t.Fatalf("the order is %v", names)
	}
}

func TestWhatTheBuiltCheckCannotReadIsASetupErrorNamingIt(t *testing.T) {
	with := func(t *testing.T, folder, body string) string {
		writeFile(t, filepath.Join(folder, "p.html"), body)
		return filepath.Join(folder, "p.html")
	}
	for _, c := range []struct {
		make  func(t *testing.T, folder string) string
		named string
	}{
		{func(t *testing.T, folder string) string { return filepath.Join(folder, "missing.html") }, "missing.html: no such file or folder"},
		{func(t *testing.T, folder string) string { return folder }, "the folder holds no file"},
		{func(t *testing.T, folder string) string {
			return with(t, folder, page(t, "", map[string]any{}, "zstd"))
		}, "built:p.html: its artifact-data island has data-encoding 'zstd'"},
		{func(t *testing.T, folder string) string {
			return with(t, folder, page(t, `<script id="artifact-data" type="application/json">{</script>`, nil, ""))
		}, "built:p.html: its artifact-data island is not JSON"},
		{func(t *testing.T, folder string) string {
			return with(t, folder, page(t, `<script id="artifact-data" type="application/octet-stream" data-encoding="gzip">not base64!</script>`, nil, ""))
		}, "built:p.html: its artifact-data island is no base64 gzip"},
	} {
		r := newRepo(t)
		r.commit(map[string]string{"README.md": "clean\n"}, "Add files")
		folder := filepath.Join(filepath.Dir(r.dir), "site")
		if err := os.MkdirAll(folder, 0o755); err != nil {
			t.Fatal(err)
		}
		out, code := r.run(Options{Built: c.make(t, folder)})
		expect(t, out, code, 2, c.named)
	}
}

func TestBuiltWithAHistoryOptionIsASetupErrorNamingBoth(t *testing.T) {
	for _, option := range []string{"--range", "--history"} {
		r := newRepo(t)
		r.commit(map[string]string{"README.md": "clean\n"}, "Add files")
		o := Options{Built: site(t, r, map[string]string{"index.html": page(t, "", nil, "")})}
		if option == "--range" {
			o.Range = "HEAD"
		} else {
			o.History = "HEAD"
		}
		out, code := r.run(o)
		expect(t, out, code, 2, "--built and "+option+" exclude each other")
	}
}

var addVerb sync.Once

func TestBuiltExcludesTheOtherSources(t *testing.T) {
	addVerb.Do(func() { cli.Add(Verb) })
	folder := t.TempDir()
	for _, option := range []string{"--staged", "--rev=HEAD", "--message-file=m.txt"} {
		var out, stderr bytes.Buffer
		code := cli.Run("se", []string{"public-check", "--built", folder, option}, &out, &stderr)
		if code != 2 || !strings.Contains(out.String(), "exclude each other") {
			t.Errorf("%s: exit %d:\n%s%s", option, code, out.String(), stderr.String())
		}
	}
}
