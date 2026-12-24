diff --git a/se/internal/state/names.go b/se/internal/state/names.go
new file mode 100644
index 000000000..7868a1e14
--- /dev/null
+++ b/se/internal/state/names.go

+package state
+
+import (
+	"path"
+	"strings"
+)
+
+// LookLine is the commit trailer that records from where a project looks again at what rests on a changed text (chk-027):
+// a commit, or Here for the commit that says it. Git keeps the first one, so a later one moves nothing.
+const (
+	LookLine = "SE-Looks-From"
+	Here     = "this commit"
+)
+
+// IsHandoverFile says whether p is a handover file that must never be committed (HND1): docs/handover.md, or a
+// file named HANDOVER.md or handover.md (any case) in any folder. SE's local note in .se/ is none: Git ignores it.
+func IsHandoverFile(p string) bool {
+	p = path.Clean(strings.ReplaceAll(p, "\\", "/"))
+	if strings.HasPrefix(p, ".se/") {
+		return false
+	}
+	return strings.EqualFold(path.Base(p), "handover.md")
+}
