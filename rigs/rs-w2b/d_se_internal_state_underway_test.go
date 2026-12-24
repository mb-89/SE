diff --git a/se/internal/state/underway_test.go b/se/internal/state/underway_test.go
new file mode 100644
index 000000000..171d58682
--- /dev/null
+++ b/se/internal/state/underway_test.go

+package state
+
+import (
+	"errors"
+	"testing"
+
+	"se/internal/io/files"
+)
+
+// A push has a commit of its own checked out while its record is there and no branch is. The record is read again only after
+// a change of it.
+func TestMerges(t *testing.T) {
+	tree := files.NewFake(files.Rules{})
+	on := errors.New("no branch")
+	m := &Merges{Files: tree, Git: branchFunc(func() error { return on })}
+	if m.Now() {
+		t.Error("with no record a push has the tree")
+	}
+	_ = tree.Seed(UnderWayPath, []byte("branch: work\n"))
+	if m.Now() {
+		t.Error("the record is read with no word of a change")
+	}
+	m.Heard("a.md")
+	m.Heard(UnderWayPath)
+	if !m.Now() {
+		t.Error("with the record and no branch no push has the tree")
+	}
+	if on = nil; m.Now() {
+		t.Error("a person checked a branch out after a push that was ended half way, and the push still has the tree")
+	}
+	tree.Delete(UnderWayPath)
+	if on = errors.New("no branch"); m.Now() {
+		t.Error("the push ended, and it still has the tree")
+	}
+	_ = tree.Seed(UnderWayPath, []byte("branch: work\n"))
+	if m.HeardAny(); !m.Now() {
+		t.Error("after a change that names no file the record is not read again")
+	}
+}
+
+type branchFunc func() error
+
+func (f branchFunc) Branch() (string, error) { return "", f() }
