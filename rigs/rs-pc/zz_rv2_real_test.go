package testsel

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/programs"
	"se/internal/io/vcs"
)

// Each case: a first state, then one change. go says another list, and the key is the same.
func TestRealRvKey2(t *testing.T) {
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
	_ = w
	for _, c := range []struct {
		name          string
		before, after func()
	}{
		{"replace ./../ outside", func() {
			up := filepath.Join(filepath.Dir(d.top), "lx")
			t.Cleanup(func() { _ = os.RemoveAll(up) })
			d.put("../lx/go.mod", "module l\n\ngo 1.24\n")
			d.put("../lx/l.go", "package l\n")
			d.put("go.mod", "module m\n\ngo 1.24\n\nrequire l v0.0.0\n\nreplace l => ./../lx\n")
		}, func() { d.put("../lx/l.go", "package l\n\nimport _ \"m/b\"\n") }},
		{"replace `../` outside", func() {
			d.put("../lx/go.mod", "module l\n\ngo 1.24\n")
			d.put("../lx/l.go", "package l\n")
			d.put("go.mod", "module m\n\ngo 1.24\n\nrequire l v0.0.0\n\nreplace l => `../lx`\n")
		}, func() { d.put("../lx/l.go", "package l\n\nimport _ \"m/b\"\n") }},
		{"replace .. outside", func() {
			t.Cleanup(func() { _ = os.Remove(d.at("../go.mod")); _ = os.Remove(d.at("../l.go")) })
			d.put("../go.mod", "module l\n\ngo 1.24\n")
			d.put("../l.go", "package l\n")
			d.put("go.mod", "module m\n\ngo 1.24\n\nrequire l v0.0.0\n\nreplace l => ..\n")
		}, func() { d.put("../l.go", "package l\n\nimport _ \"m/b\"\n") }},
		{"replace ./sub/../../lx outside", func() {
			d.put("../lx/go.mod", "module l\n\ngo 1.24\n")
			d.put("../lx/l.go", "package l\n")
			d.put("go.mod", "module m\n\ngo 1.24\n\nrequire l v0.0.0\n\nreplace l => ./a/../../lx\n")
		}, func() { d.put("../lx/l.go", "package l\n\nimport _ \"m/b\"\n") }},
		{"replace ../ (control)", func() {
			d.put("../lx/go.mod", "module l\n\ngo 1.24\n")
			d.put("../lx/l.go", "package l\n")
			d.put("go.mod", "module m\n\ngo 1.24\n\nrequire l v0.0.0\n\nreplace l => ../lx\n")
		}, func() { d.put("../lx/l.go", "package l\n\nimport _ \"m/b\"\n") }},
		{"GOMOD above the repository", func() {
			t.Cleanup(func() { _ = os.Remove(d.at("../go.mod")); _ = os.RemoveAll(d.at("../oo")) })
			d.gone("go.mod")
			d.gone("a")
			d.gone("c")
			d.gone("local")
			n := "z/" + filepath.Base(d.top)
			d.put("../go.mod", "module z\n\ngo 1.24\n")
			d.put("../oo/o.go", "package oo\n")
			d.put("a/a.go", "package a\n\nimport _ \"z/oo\"\n")
			_ = n
		}, func() { d.put("../oo/o.go", "package oo\n\nimport _ \"z/"+filepath.Base(d.top)+"/b\"\n") }},
		{"a stale index of go: build line, same size and time, then touch", func() {
			old := time.Now().Add(-time.Hour)
			d.put("c/n.go", "//"+"go:build !never1\n\npackage c\n")
			_ = os.Chtimes(d.at("c/n.go"), old, old)
			_ = os.Chtimes(d.at("c/c.go"), old, old)
			d.says()
			d.put("c/n.go", "//"+"go:build !linux1\n\npackage c\n")
			d.put("c/n.go", "//"+"go:build windows\n\npackage c\n")
			_ = os.Chtimes(d.at("c/n.go"), old, old)
		}, func() { now := time.Now(); _ = os.Chtimes(d.at("c/n.go"), now, now) }},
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
	_ = os.WriteFile("/tmp/claude-0/s/696064399085/scratchpad/rs-pc/out2.txt", []byte(all), 0o600)
}

func TestRealRvTime(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real")
	}
	top := vcs.Top(".")
	base := sio.IO{Files: files.Real{Root: top}, VCS: &vcs.Real{Dir: top}, Programs: programs.Real{Dir: top}}
	out := ""
	took := func(what string, do func()) {
		at := time.Now()
		do()
		out += fmt.Sprintf("%-30s %v\n", what, time.Since(at).Round(time.Millisecond))
	}
	for range 3 {
		x := base
		x.Files = sio.Still(base.Files)
		took("listReads, nothing read before", func() { _, err := listReads(x, nil); out += fmt.Sprint(err, " ") })
		x.Files = sio.Still(base.Files)
		_, _, tree, _, _ := treeHashes(x)
		took("listReads after treeHashes", func() { _, _ = listReads(x, tree) })
		took("goSettings", func() { _, err := goSettings(x, "se"); out += fmt.Sprint(err, " ") })
		took("go list", func() { _, err := asked(x, "se"); out += fmt.Sprint(err, " ") })
	}
	_ = os.WriteFile("/tmp/claude-0/s/696064399085/scratchpad/rs-pc/time.txt", []byte(out), 0o600)
}
