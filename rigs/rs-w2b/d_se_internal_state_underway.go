diff --git a/se/internal/state/underway.go b/se/internal/state/underway.go
index f2bd398d7..b8f93a253 100644
--- a/se/internal/state/underway.go
+++ b/se/internal/state/underway.go

 	quiet bool // no command has the tree, as long as the record did not change
 }
 
-// Heard takes in that the file p changed. A sender that says only that something changed names UnderWayPath.
+// Heard takes in that the file p changed.
 func (m *Merges) Heard(p string) {
 	if p == UnderWayPath {
+		m.HeardAny()
+	}
+}
+
+// HeardAny takes in that something changed, and nobody says which file.
+func (m *Merges) HeardAny() {
 	m.mu.Lock()
 	defer m.mu.Unlock()
 	m.quiet = false
 }
-}
 
 // Now starts no program, and reads the record only at first and after a change of it.
 func (m *Merges) Now() bool {
