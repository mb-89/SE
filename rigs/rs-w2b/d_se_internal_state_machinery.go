diff --git a/se/internal/state/machinery.go b/se/internal/state/machinery.go
new file mode 100644
index 000000000..ab6c48910
--- /dev/null
+++ b/se/internal/state/machinery.go

+package state
+
+import (
+	"strings"
+
+	"se/internal/api"
+	"se/internal/errid"
+)
+
+// Machinery is the look at SE's own machinery (C25 use 3), of the causes that say what of the installation is not in force: the files against
+// the lockfile, and the shell door in each harness (C01 installed.verify). It gives the critical lines, said before everything, and the finding chk-043 that
+// keeps them, or the closed finding when the check passes.
+func Machinery(causes []string) ([]string, api.Finding) {
+	if len(causes) == 0 {
+		return nil, api.Closed(machineryRule, "installed SE")
+	}
+	var lines []string
+	for _, c := range causes {
+		lines = append(lines, "critical: "+c+"; remedy: RUNME setup repair")
+	}
+	return lines, api.Finding{Rule: machineryRule, Path: "installed SE", Severity: "critical",
+		Cause: strings.Join(causes, "; "), Remedy: "RUNME setup repair"}
+}
+
+// machineryRule is SE's rule of its own machinery not in force (C05 chk-043).
+const machineryRule = string(errid.SetupBroken)
