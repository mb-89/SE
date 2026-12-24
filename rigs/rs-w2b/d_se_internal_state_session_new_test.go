diff --git a/se/internal/state/new_test.go b/se/internal/state/session/new_test.go
similarity index 86%
rename from se/internal/state/new_test.go
rename to se/internal/state/session/new_test.go
index 27cd1ed8b..149177f87 100644
--- a/se/internal/state/new_test.go
+++ b/se/internal/state/session/new_test.go

-package state
+package session
 
 import (
 	"errors"

 	"se/internal/io/vcs"
 	"se/internal/msg"
 	"se/internal/resolve"
+	"se/internal/state"
 )
 
 // identityUnknown is git as it is on a host whose Git has no identity: a commit fails with git's own text.

 	if a.Kind != cli.Refusal || !strings.Contains(a.Note.Remedy, "git config --global user.name") {
 		t.Fatalf("%+v; want a refusal with the commands that set the identity", a)
 	}
-	if len(fs.Snapshot()) != 0 || InRepo(x.VCS) {
+	if len(fs.Snapshot()) != 0 || state.InRepo(x.VCS) {
 		t.Errorf("a refused se new wrote %v", fs.Snapshot())
 	}
 }

 		t.Errorf("se.yaml %q", b)
 	}
 }
+
+// The .gitignore of a person keeps its lines and gets those that it lacks, once; a fresh project ignores what a test run makes too.
+func TestTheGitignoreGetsWhatItLacks(t *testing.T) {
+	const own = "# files SE keeps on this machine only; do not commit them\n"
+	for _, c := range []struct {
+		old   string
+		fresh bool
+		want  string
+	}{
+		{"", false, own + "a\nb\n"},
+		{"mine", false, "mine\n" + own + "a\nb\n"},
+		{"a\r\nmine\r\n", false, "a\r\nmine\r\n" + own + "b\n"},
+		{"b\na\n", true, "b\na\n"},
+	} {
+		if got := ignoring(c.old, []string{"a", "b"}, c.fresh); got != c.want {
+			t.Errorf("%q: %q, want %q", c.old, got, c.want)
+		}
+	}
+	if got := ignoring("", []string{"a"}, true); !strings.HasPrefix(got, own+"a\n# files that a build or a test run makes\n") || !strings.HasSuffix(got, "/\n") {
+		t.Errorf("fresh: %q", got)
+	}
+}
