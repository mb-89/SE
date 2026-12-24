diff --git a/se/internal/state/mode.go b/se/internal/state/mode.go
index 05dd99799..b481bae13 100644
--- a/se/internal/state/mode.go
+++ b/se/internal/state/mode.go

 import (
 	"cmp"
 	"errors"
+	"slices"
 	"strings"
 
 	"se/internal/cli"

 
 // Theirs says whether the call stands in a repository with work in it that is no SE project: its own rules count there. An
 // empty folder is a place for a new project.
-func Theirs(x sio.IO) bool { return Mode(x) != "SE" && InRepo(x.VCS) && !empty(x.Files) }
+func Theirs(x sio.IO) bool { return Mode(x) != "SE" && InRepo(x.VCS) && !Empty(x.Files) }
+
+// Empty says whether the folder of f holds nothing of the person: no file, but for hidden ones such as the harness's own
+// folder.
+func Empty(f sio.Files) bool {
+	names, err := f.List(".")
+	return errors.Is(err, sio.ErrNotFound) || err == nil && !slices.ContainsFunc(names, func(n string) bool { return !strings.HasPrefix(n, ".") })
+}
 
 // FlowTool is the tool of se-flow in a project: its setup commits the file, and the jobs on GitHub run it.
 const FlowTool = wstate.FlowTool

 	HandIn = "hand the card in with the flow's push: the tool mcp__flow__push, or node " + FlowTool + " push <card> <file>"
 )
 
+// NameDefault is the first half of the remedy where no default branch is known. Git's setting counts for a branch that is
+// here.
+const NameDefault = "name a branch that is here with git config init.defaultBranch <branch> (git fetch origin <branch>:<branch> brings one)"
+
+// RemoteOffer says how the person puts the project on a server: SE needs none, and makes none by itself.
+const RemoteOffer = "to keep a copy on GitHub: gh repo create --private --source . --remote origin; or git remote add origin <address>; then se push"
+
 // NewRemedy is the se new that makes the place of a call outside an SE project one (CR-9 K1 to K3): in a
 // repository se new with no name adds SE's missing files to it; with no repository se new <name> makes a new one.
 func NewRemedy(g sio.VersionControl) string {
