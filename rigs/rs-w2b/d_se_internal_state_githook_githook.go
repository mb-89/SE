diff --git a/se/internal/state/githooks.go b/se/internal/state/githook/githook.go
similarity index 74%
rename from se/internal/state/githooks.go
rename to se/internal/state/githook/githook.go
index 6cf850126..1cbae68e7 100644
--- a/se/internal/state/githooks.go
+++ b/se/internal/state/githook/githook.go

-package state
+package githook
 
 import (
 	"cmp"

 	"strings"
 
 	sio "se/internal/io"
+	"se/internal/io/programs/quote"
 	"se/internal/keep"
 )
 

 	if err != nil {
 		dev = "main"
 	}
-	return strings.NewReplacer("@se@", sio.Quote(x.Install+"/bin/se"), "@dev@", sio.Quote(dev),
-		"@release@", sio.Quote(cmp.Or(release, "release"))).Replace(hookText)
+	return strings.NewReplacer("@se@", quote.Word(x.Install+"/bin/se"), "@dev@", quote.Word(dev),
+		"@release@", quote.Word(cmp.Or(release, "release"))).Replace(hookText)
 }
 
 // olderDir is the folder of hooks that se pre-push --on of an older SE named to Git.
 const olderDir = ".githooks"
 
-// StartHooks is SetHooks at the start of a session, and where the person switches the check of their pushes on. moved says in one line
-// that the check of an older SE stood in olderDir, and stands in SE's hook now; or that nobody knows whose that folder is.
+// StartHooks makes the hooks of Git in the repository of x at the start of a session, and where the person switches the check of their
+// pushes on, with release as its release branch. A hook that the repository has itself stays, and nothing runs in its place. missing says
+// in one line what nobody judges then, "" for nothing; moved that the check of an older SE stood in olderDir, and stands in SE's hook now;
+// or that nobody knows whose that folder is.
 func StartHooks(x sio.IO, release string) (moved, missing string) {
 	names, why, others := setHooks(x, release)
-	missing = lacks(names, why)
-	if others["pre-push"] != olderDir || x.Files == nil {
-		return "", missing
+	if others["pre-push"] == olderDir && x.Files != nil {
+		var done bool
+		if moved, done = adopt(x); done {
+			names, why, _ = setHooks(x, release)
 		}
-	moved, done := adopt(x)
-	if done {
-		missing = SetHooks(x, release)
 	}
-	return moved, missing
+	if len(names) == 0 {
+		return moved, ""
+	}
+	var acts []string
+	for _, n := range names {
+		acts = append(acts, GitHooks()[n])
+	}
+	return moved, why + ": no hook of SE judges " + strings.Join(acts, "; ") + "; remedy: do these acts through se push and se release"
 }
 
 // adopt takes the setting away that names olderDir to Git. It does so only where the folder holds the script of SE as SE wrote it, and

 		"Back: git config core.hooksPath " + olderDir, true
 }
 
-// SetHooks makes the hooks of Git in the repository of x, with release as its release branch, and says what is missing: ""
-// when all are there. A hook that the repository has itself stays, and nothing runs in its place.
-func SetHooks(x sio.IO, release string) string {
-	names, why, _ := setHooks(x, release)
-	return lacks(names, why)
-}
-
-// lacks says in one line what nobody judges where the hooks names are missing.
-func lacks(names []string, why string) string {
-	if len(names) == 0 {
-		return ""
-	}
-	var acts []string
-	for _, n := range names {
-		acts = append(acts, GitHooks()[n])
-	}
-	return why + ": no hook of SE judges " + strings.Join(acts, "; ") +
-		"; remedy: do these acts through se push and se release"
-}
-
-// MissingHooks is SetHooks, with the names of the hooks that are missing.
+// MissingHooks makes the hooks, and gives the names of those that are missing.
 func MissingHooks(x sio.IO, release string) []string {
 	names, _, _ := setHooks(x, release)
 	return names
