diff --git a/se/internal/state/editable.go b/se/internal/state/editable.go
deleted file mode 100644
index 3c7d18c21..000000000
--- a/se/internal/state/editable.go
+++ /dev/null

-package state
-
-import (
-	"se/internal/install"
-	sio "se/internal/io"
-	"se/internal/msg"
-	"se/internal/settings/component"
-)
-
-// EditableTags gives the setup the editable tags of the clone (ST1.7), as the settings keep them.
-func EditableTags() install.Tags {
-	return install.Tags{Read: component.Tags, Set: component.SetEditable, Drop: component.DropEditable, Run: component.RunOf, On: component.On,
-		Folders: func(x sio.IO, root string) ([]install.Folder, []*msg.Refusal) {
-			plan := component.Editable(x, root)
-			var out []install.Folder
-			for _, it := range plan.Items {
-				out = append(out, install.Folder{Name: it.Name, Path: it.Path})
-			}
-			return out, plan.Refused
-		},
-	}
-}
