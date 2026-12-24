package vcs

import (
	"bufio"
	"fmt"
	"io"
	"strings"
	"testing"

	"se/internal/testkit/wild"
)

// A person or a program can write any character into the message of a commit, also those that mark the parts of an answer of git log.
// Such a message ends no program, hides no commit, and hides no text that the commit adds.
func TestRealAMessageHoldsTheMarksOfGitLog(t *testing.T) {
	r, _ := indexRepo(t)
	id := strings.Repeat("ab", 20)
	for _, mark := range []string{"\x1e", "\x1f", "\n\x1e", "\x1e\x1f\x1f\x1f\x1f", "\n\x1e\x1f\x1f\x1f\x1f\x1f", "\x1e" + id, "-" + id + "\x1f\x1f\x1f\x1e"} {
		in, data := &strings.Builder{}, func(s string) string { return fmt.Sprintf("data %d\n%s\n", len(s), s) }
		commit := func(n int, branch, message, more, file string) {
			fmt.Fprintf(in, "commit refs/heads/%s\nmark :%d\nauthor A <a@b> %d +0100\ncommitter A <a@b> %d +0100\n%s%sM 100644 inline %s.go\n%s", branch, n, n*1000, n*1000,
				data(message), more, file, data("func "+file+"() {}\n"))
		}
		fmt.Fprint(in, "reset refs/heads/end\n\n")
		commit(1, "end", "first", "", "a")
		commit(2, "end", "title\n\nwords "+mark+" more\n\nKey: v "+mark+" w", "from :1\n", "b")
		commit(3, "side", "side", "from :1\n", "c")
		commit(4, "end", "join\n\nwords "+mark+" more\n\nKey: v "+mark+" w", "from :2\nmerge :3\nD a.go\n", "d")
		if _, err := r.git(in.String(), "fast-import", "--quiet", "--force"); err != nil {
			t.Fatal(err)
		}
		cs, err := r.Log("refs/heads/end")
		if err != nil || len(cs) != 4 {
			t.Errorf("%q: the log gives %d commits, %v; want 4", mark, len(cs), err)
		}
		for _, c := range cs {
			if len(c.Files) != 1 && c.Message[:4] != "join" {
				t.Errorf("%q: %q changes %q; want one file", mark, c.Message, c.Files)
			}
		}
		for _, ref := range []string{"refs/heads/end", "refs/heads/side..refs/heads/end"} {
			if cs, _, err := r.Trailed(ref, "Key"); err != nil || len(cs) != 2 && !strings.Contains(mark, "\n") {
				t.Errorf("%q: %d commits of %s have the trailer, %v; want 2", mark, len(cs), ref, err)
			}
		}
		js, err := r.Joins("refs/heads/side", "refs/heads/end", "", line)
		if err != nil || len(js) != 1 {
			t.Errorf("%q: %d joins, %v; want 1", mark, len(js), err)
		}
		out, err := r.git("", "log", "-p", "--format="+sentFormat, "refs/heads/end")
		if err != nil {
			t.Fatal(err)
		}
		var added []string
		for _, s := range sentOf(out) {
			for _, a := range s.Adds {
				added = append(added, a.Text)
			}
		}
		if got := strings.Join(added, " "); !strings.Contains(got, "func b") {
			t.Errorf("%q: the text sent is %q; want the one of the commit too", mark, got)
		}
	}
}

// Whatever git writes, or a part of it, is read to its end or gives an error.
func TestAnyAnswerOfGitIsRead(t *testing.T) {
	id := strings.Repeat("ab", 20)
	at := "2026-01-02T03:04:05Z"
	wild.Bytes(t, 16, 12000, []string{
		">" + id + "\x1f" + id + "\x1f" + at + "\x1fKey: v\n\x1e\n-" + id + "\x1f\x1f" + at + "\x1f\x1e",
		"\x1e" + id + "\x1f" + at + "\x1fa <b>\x1fmsg\n\x1f\n\ndiff --git a/x b/x\n--- a/x\n+++ b/x\n@@ -1,2 +3,4 @@\n+a\n b\n-c\n",
		"tree " + id + "\nauthor A <a@b> 123 +0100\ncommitter A <a@b> 123 +0100\n\nmsg\n\nKey: v\n",
		id + " blob 5\nab cd\n" + id + " missing\n",
	}, func(s string) {
		_, _, _ = trailed(s, "a..b", "Key")
		_ = sentOf(s)
		_ = takenOut(s, line)
		_, _ = objectOf(id, s)
		for _, part := range recordsOf(s) {
			if f := fieldsOf(part); len(f) > 4 {
				_, _ = commitOf(f)
			}
		}
		k := &kept{in: nopWriter{io.Discard}, out: bufio.NewReader(strings.NewReader(s))}
		_, _, _, _ = k.once("contents", id)
	})
}

type nopWriter struct{ io.Writer }

func (nopWriter) Close() error { return nil }
