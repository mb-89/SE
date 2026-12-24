diff --git a/se/internal/state/person.go b/se/internal/state/person.go
index 2b3e71a1d..668bccdbc 100644
--- a/se/internal/state/person.go
+++ b/se/internal/state/person.go

 	"strings"
 
 	sio "se/internal/io"
-	"se/internal/vc"
+	"se/internal/vc/trail"
 )
 
 // This file says who acts, and which yes the person gave here. All programs of a machine run as one user, so neither is a proof:

 // yesKey is the setting of Git, in this clone alone, that says who blessed what in a terminal here, and when. All working trees of the clone
 // share it. The ID of the commit is not in it, for a rebase changes that, and the yes holds for the same content.
 func yesKey(ts sio.Trailers) string {
-	said := []string{ts.Get(vc.TrailerBlessed), ts.Get(vc.TrailerStep), ts.Get(vc.TrailerInputs), ts.Get(vc.TrailerOutput)}
-	return fmt.Sprintf("%s%x.by", vc.YesSection, sha256.Sum256([]byte(strings.Join(said, "\x00"))))
+	said := []string{ts.Get(trail.TrailerBlessed), ts.Get(trail.TrailerStep), ts.Get(trail.TrailerInputs), ts.Get(trail.TrailerOutput)}
+	return fmt.Sprintf("%s%x.by", trail.YesSection, sha256.Sum256([]byte(strings.Join(said, "\x00"))))
 }
 
 // KeepYes keeps the yes with the trailers ts, before its commit is made.
 func KeepYes(x sio.IO, ts sio.Trailers) error {
-	return x.VCS.SetConfig(yesKey(ts), ts.Get(vc.TrailerBlessed)+" "+ts.Get(vc.TrailerStep))
+	return x.VCS.SetConfig(yesKey(ts), ts.Get(trail.TrailerBlessed)+" "+ts.Get(trail.TrailerStep))
 }
 
-// Unproven gives each yes of the commits cs that no prompt of SE took here, as a commit of its own (vc.Marks): one message can hold many.
+// Unproven gives each yes of the commits cs that no prompt of SE took here, as a commit of its own (trail.Marks): one message can hold many.
 func Unproven(x sio.IO, cs []sio.Commit) (out []sio.Commit, err error) {
-	for _, c := range vc.Marks(cs) {
-		if c.Trailers.Get(vc.TrailerBlessed) == "" {
+	for _, c := range trail.Marks(cs) {
+		if c.Trailers.Get(trail.TrailerBlessed) == "" {
 			continue
 		}
 		if by, err := x.VCS.Setting(yesKey(c.Trailers)); err != nil {
