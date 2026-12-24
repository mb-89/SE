package testsel

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

)

// Each case: a first state, then one change. go says another list, and the key is the same.
func TestRealRvKey(t *testing.T) {
	d := newGoDisk(t)
	env := d.env
	out := t.TempDir()
	w := func(p, s string) {
		p = filepath.Join(out, p)
		_ = os.MkdirAll(filepath.Dir(p), 0o700)
		if err := os.WriteFile(p, []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	all := ""
	bl := "//" + "go:build windows\n\n"
	for _, c := range []struct {
		name          string
		before, after func()
	}{
		{"import of a package in a hidden folder", func() {
			d.put(".hid/h/h.go", "package h\n")
			d.put("c/c.go", "package c\n\nimport _ \"m/.hid/h\"\n")
		}, func() { d.put(".hid/h/h.go", "package h\n\nimport _ \"m/b\"\n") }},
		{"replace to a hidden folder", func() {
			d.put(".local/go.mod", "module l\n\ngo 1.24\n")
			d.put(".local/l.go", "package l\n")
			d.put("go.mod", "module m\n\ngo 1.24\n\nrequire l v0.0.0\n\nreplace l => ./.local\n")
		}, func() { d.put(".local/l.go", "package l\n\nimport _ \"os\"\n") }},
		{"go.work uses a hidden folder", func() {
			d.put(".local/go.mod", "module l\n\ngo 1.24\n")
			d.put(".local/l.go", "package l\n")
			d.put("go.mod", "module m\n\ngo 1.24\n")
			d.put("go.work", "go 1.24\n\nuse (\n\t.\n\t./.local\n)\n")
		}, func() { d.put(".local/l.go", "package l\n\nimport _ \"os\"\n") }},
		{"a hidden folder below testdata that a test imports", func() {
			d.put("a/testdata/.g/g.go", "package gen\n")
			d.put("a/x_test.go", "package a_test\n\nimport _ \"m/a/testdata/.g\"\n")
		}, func() { d.put("a/testdata/.g/g.go", "package gen\n\nimport _ \"m/b\"\n") }},
		{"replace ./../ outside", func() {
			up := filepath.Join(filepath.Dir(d.top), "lx")
			_ = os.MkdirAll(up, 0o700)
			t.Cleanup(func() { _ = os.RemoveAll(up) })
			d.put("../lx/go.mod", "module l\n\ngo 1.24\n")
			d.put("../lx/l.go", "package l\n")
			d.put("go.mod", "module m\n\ngo 1.24\n\nrequire l v0.0.0\n\nreplace l => ./../lx\n")
		}, func() { d.put("../lx/l.go", "package l\n\nimport _ \"os\"\n") }},
		{"GOWORK names dev.work", func() {
			d.put("l2/go.mod", "module l\n\ngo 1.24\n")
			d.put("l2/l.go", "package l\n\nimport _ \"os\"\n")
			d.put("go.mod", "module m\n\ngo 1.24\n")
			d.put("dev.work", "go 1.24\n\nuse (\n\t.\n\t./local\n)\n")
			d.set("GOWORK=" + d.at("dev.work"))
		}, func() { d.put("dev.work", "go 1.24\n\nuse (\n\t.\n\t./l2\n)\n") }},
		{"link x.go to a file outside", func() {
			w("o.go", "package c\n\nimport _ \"l\"\n")
			d.gone("c/c.go")
			_ = os.Symlink(filepath.Join(out, "o.go"), d.at("c/c.go"))
		}, func() { w("o.go", "package c\n\nimport _ \"os\"\n") }},
		{"replace to a link to a folder outside", func() {
			w("l/go.mod", "module l\n\ngo 1.24\n")
			w("l/l.go", "package l\n")
			d.gone("local")
			_ = os.Symlink(filepath.Join(out, "l"), d.at("local"))
		}, func() { w("l/l.go", "package l\n\nimport _ \"os\"\n") }},
		{"embed of a link folder", func() {
			w("web/1", "1")
			d.gone("b/web")
			_ = os.Symlink(filepath.Join(out, "web"), d.at("b/web"))
			d.swap("b/b.go", "web all", "web/* all")
		}, func() { w("web/2", "1") }},
		{"embed */x", func() { d.swap("b/b.go", "web all:hid testdata/*.txt", "*/*.html") }, func() { d.put("b/n/y.html", "1") }},
		{"embed all:.", func() { d.swap("b/b.go", "web all:hid testdata/*.txt", "all:*") }, func() { d.put("b/.n/y.html", "1") }},
		{"embed [w]eb", func() { d.swap("b/b.go", "web all:hid testdata/*.txt", "[w]eb/[xy].html") }, func() { d.put("b/web/y.html", "1") }},
		{"embed backquote", func() { d.swap("b/b.go", "web all:hid testdata/*.txt", "`web`") }, func() { d.put("b/web/y.html", "1") }},
		{"embed 2nd line block", func() { d.swap("b/b.go", "web all:hid testdata/*.txt", "web\n\t//go:embed hid") }, func() { d.put("b/hid/y.html", "1") }},
		{"embed of a file with BOM", func() { d.put("b/b.go", "\ufeffpackage b\n\nimport \"embed\"\n\n//go:embed web\nvar F embed.FS\n") }, func() { d.put("b/web/y.html", "1") }},
		{"BOM and import", func() { d.put("c/c.go", "\ufeffpackage c\n\nimport _ \"l\"\n") }, func() { d.put("c/c.go", "\ufeffpackage c\n\nimport _ \"l\"\nimport _ \"os\"\n") }},
		{"many blocks, comments", func() { d.put("c/c.go", "package c\n\nimport (\n_ \"l\"\n)\n/* x */\n// y\n") }, func() { d.put("c/c.go", "package c\n\nimport (\n_ \"l\"\n)\n/* x */\n// y\nimport _ \"os\"\n") }},
		{"imports; on one line", func() { d.put("c/c.go", "package c; import _ \"l\"; var X int\n") }, func() { d.put("c/c.go", "package c; import _ \"l\"; import _ \"os\"; var X int\n") }},
		{"build line after block comment", func() { d.put("c/n.go", "/* x */\n\npackage c\n") }, func() { d.put("c/n.go", "/* x */\n\n"+bl+"package c\n") }},
		{"plus build", func() { d.put("go.mod", "module m\n\ngo 1.24\n\nrequire l v0.0.0\n\nreplace l => ./local\n"); d.put("c/n.go", "package c\n") }, func() { d.put("c/n.go", "// +build windows\n\npackage c\n") }},
		{"cgo comment", func() {}, func() { d.swap("cc/cc.go", "// int f(void);", "// #cgo windows CFLAGS: -x\n// int f(void);") }},
		{"a NUL after the imports", func() {}, func() { d.put("c/c.go", "package c\n\nimport _ \"l\"\n\n// \x00\nvar X int\n") }},
		{"a file without right to read", func() {}, func() { _ = os.Chmod(d.at("c/c.go"), 0) }},
		{"non-UTF-8 name", func() {}, func() { d.put("c/n\xff.go", "package c\n") }},
		{"a folder with the name x.go", func() {}, func() { d.put("n.go/n.go", "package n\n") }},
		{"swig", func() {}, func() { d.put("cc/n.swig", "x") }},
		{"syso", func() {}, func() { d.put("c/n.syso", "x") }},
		{"a package turns to main", func() {}, func() { d.put("c/c.go", "package main\n\nimport _ \"l\"\n\nfunc main() {}\n") }},
		{"embed folder gets go.mod", func() {}, func() { d.put("b/web/go.mod", "module z\n") }},
		{"toolchain line", func() {}, func() { d.put("go.mod", "module m\n\ngo 1.24\ntoolchain go1.27.5\n\nrequire l v0.0.0\n\nreplace l => ./local\n") }},
		{"same size, same time, other content", func() {
			d.put("c/n.go", "// +xuild windows\n\n//go:xuild windows\n\npackage c\n")
			tm := time.Now().Add(-time.Hour)
			_ = os.Chtimes(d.at("c/n.go"), tm, tm)
		}, func() {
			d.put("c/n.go", "// +build windows\n\n//go:build windows\n\npackage c\n")
			tm := time.Now().Add(-time.Hour)
			_ = os.Chtimes(d.at("c/n.go"), tm, tm)
		}},
		{"GOFLAGS -mod=mod to vendor", func() { d.set("GOFLAGS=-mod=mod") }, func() { d.set("GOFLAGS=-tags=never") }},
	} {
		d.env = env
		d.fresh()
		c.before()
		list, key := d.says()
		c.after()
		got, now := d.says()
		say := "held"
		switch {
		case key == "" || now == "":
			say = "go is asked"
		case got == list:
			say = "go says the same"
			if key == now {
				say += ", key too"
			}
		case key == now:
			say = "MISSED"
		}
		say2 := t.Logf
		if say == "MISSED" {
			say2 = t.Errorf
		}
		all += fmt.Sprintf("%-55s %s (list before: %v, after: %v)\n", c.name, say, list != "no list", got != "no list")
		say2("%-55s %s (list before: %v, after: %v)", c.name, say, list != "no list", got != "no list")
	}
	_ = os.WriteFile("/tmp/claude-0/s/696064399085/scratchpad/rs-pc/out.txt", []byte(all), 0o600)
}
