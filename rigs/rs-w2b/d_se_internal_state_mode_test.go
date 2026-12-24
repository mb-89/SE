diff --git a/se/internal/state/mode_test.go b/se/internal/state/mode_test.go
new file mode 100644
index 000000000..09ac47d15
--- /dev/null
+++ b/se/internal/state/mode_test.go

+package state
+
+import (
+	"testing"
+
+	sio "se/internal/io"
+	"se/internal/io/files"
+	"se/internal/io/vcs"
+	"se/internal/resolve"
+	"se/internal/settings"
+)
+
+// project is an SE project in a repository.
+func project(t *testing.T) (sio.IO, *files.Fake) {
+	t.Helper()
+	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
+	g := vcs.NewFake(tree)
+	if err := g.Init("main"); err != nil {
+		t.Fatal(err)
+	}
+	_ = tree.Seed("se.yaml", []byte("rule.chk-031.level: warning\n"))
+	return sio.IO{Files: tree, VCS: g}, tree
+}
+
+// T2 (ST1.5, DEC-U13, DEC-U66): se.yaml marks an SE project; a folder with only se.toml is foreign.
+func TestSeYamlMarksTheProject(t *testing.T) {
+	x, tree := project(t)
+	if m := Mode(x); m != "SE" {
+		t.Fatalf("with se.yaml: %s", m)
+	}
+	_ = tree.Remove("se.yaml", settings.ModuleName)
+	_ = tree.Seed("se.toml", []byte("format = \"settings/1\"\n"))
+	if m := Mode(x); m != "foreign" {
+		t.Fatalf("with only se.toml: %s", m)
+	}
+	_ = tree.Seed("se.yaml", []byte("runme:\n  run: node $here/x.js\n"))
+	if m := Mode(x); m != "foreign" {
+		t.Fatalf("with only the section of another tool: %s", m)
+	}
+}
+
+// HND1: a handover file is docs/handover.md, HANDOVER.md or handover.md in any folder, in any case; SE's local note
+// in .se/ is none, as it is never committed.
+func TestIsHandoverFile(t *testing.T) {
+	for p, want := range map[string]bool{"docs/handover.md": true, "HANDOVER.md": true, "handover.md": true,
+		"a/b/Handover.md": true, ".se/handover.md": false, "docs/handover.txt": false, "handovers.md": false} {
+		if got := IsHandoverFile(p); got != want {
+			t.Errorf("%s: %v, want %v", p, got, want)
+		}
+	}
+}
