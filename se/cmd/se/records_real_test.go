package main

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"se/internal/resolve"
)

// worded are the commands that take words of the person or a choice of theirs, each with inputs that hold them. MARK is the
// word that the test looks for. wordless are the others: they take none, or their words are the files of the project. se cfg set and se cfg reset ask a person at a terminal, which this test has not. se note done closes a note, and stands where that note stands. The words of se form and se retro answer that no
// file takes go in as notes, so se note stands for them. A new command stands in one of the two.
func worded() map[string][]string {
	return map[string][]string{
		"note":   {"note", "MARK"},
		"id":     {"id", "MRK", "--for", "MARK"},
		"change": {"change", "add", "MARK", "--enters", "need"},
		"raid":   {"raid", "add", "risk", "MARK", "--p", "2", "--i", "2"},
	}
}

const wordless = "bench,cfg get,cfg renew,cfg reset,cfg set,check,cockpit,doc create,doc get,doc patch,doc render,findings,fits,form,help,mode,new,next,note done,note list," +
	"pre-push,push,release,requirements,retro,retro answer,services,showcase,snapshot,state,status,step,test,tool call-listener check," +
	"tool call-listener map,tool call-listener start,tool call-listener status,tool call-listener stop,tool call-listener tasks,trace,trust,update,version"

// What the person says to a build of SE beside the installed one is not lost with the build: the command refuses and names the
// installed SE, or its record is there when the build and its runtime folder are gone. The same where no SE is installed.
func TestRealNoWordIsLostWithABuild(t *testing.T) {
	reg, err := resolve.Default()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range reg.Tools() {
		if worded()[c.Name] == nil && !strings.Contains(","+wordless+",", ","+c.Name+",") {
			t.Errorf("se %s: say in worded or in wordless whether it takes words of the person", c.Name)
		}
	}
	for _, installed := range []bool{true, false} {
		r := newFaultRig(t)
		t.Cleanup(r.endOwns)
		other := r.anotherBuild()
		if !installed {
			if err := os.Remove(r.se); err != nil && filepath.Ext(r.se) == "" {
				t.Fatal(err)
			} else if err != nil {
				t.Skip("Windows deletes no program that runs")
			}
		}
		said := map[string]string{}
		for name, args := range worded() {
			word := "kept-" + strings.ReplaceAll(name, " ", "-")
			in := make([]string, len(args))
			for i, a := range args {
				in[i] = strings.ReplaceAll(a, "MARK", word)
			}
			out := r.by(other, in...)
			switch {
			case installed && strings.Contains(out, "refused") && strings.Contains(out, r.se):
			case strings.Contains(out, "refused"):
				t.Errorf("installed %v, se %q: %s; want it done, or a refusal that names %s", installed, in, out, r.se)
			default:
				said[word] = name
			}
		}
		if _, kept := said["kept-note"]; kept == installed {
			t.Errorf("installed %v: a note through the build is taken %v", installed, kept)
		}
		if err := os.RemoveAll(filepath.Dir(other)); err != nil && filepath.Ext(other) == "" {
			t.Fatal(err)
		}
		if filepath.Ext(other) == "" {
			r.until("the hub of the deleted build ends", 30*time.Second, func() bool { return len(r.owns()) == 0 })
		} else {
			r.endOwns()
			for _, dir := range r.owns() {
				_ = os.RemoveAll(dir)
			}
		}
		all := r.kept()
		for word, name := range said {
			if !bytes.Contains(all, []byte(word)) {
				t.Errorf("installed %v: no file holds what the person said to se %s", installed, name)
			}
		}
	}
}

// kept gives the paths and the content of all files of the rig but the programs.
func (r *faultRig) kept() []byte {
	var out bytes.Buffer
	_ = filepath.WalkDir(filepath.Dir(r.proj), func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() && !strings.HasPrefix(p, filepath.Dir(r.se)) {
			b, _ := os.ReadFile(p)
			out.WriteString(p + "\n")
			out.Write(b)
		}
		return nil
	})
	return out.Bytes()
}
