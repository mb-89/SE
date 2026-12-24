diff --git a/se/internal/state/manifest.go b/se/internal/state/session/manifest.go
similarity index 69%
rename from se/internal/state/manifest.go
rename to se/internal/state/session/manifest.go
index 27da7f343..dce565f15 100644
--- a/se/internal/state/manifest.go
+++ b/se/internal/state/session/manifest.go

-package state
+package session
 
 import (
 	"errors"

 	"se/internal/errid"
 	sio "se/internal/io"
 	"se/internal/keep"
+	"se/internal/state"
 )
 
 // manifestPath is the page that lists the documents of a project, each as an Obsidian link, which obs makes a chapter

 var bare = regexp.MustCompile(`^- \[\[[^\]|]*\|[^\]]*\]\]( \(\[[^\]]*\]\(\S*\)\))?$`)
 
 // list writes the manifest anew at the end of the step, when the step has a document in docs/, and gives its path; "" when
-// there is nothing to change. A line of the person stays; a document that is not listed comes at the end, those of the
-// steps first; SE's line of a document that is gone goes. later are the changed files that this commit leaves out: the list
-// names none of them yet.
-func list(x sio.IO, model []Step, step Step, later []string) (string, error) {
-	in := func(p string) bool { return strings.HasPrefix(p, docsDir) }
-	if !slices.ContainsFunc(step.Owns, in) {
+// there is nothing to change. later are the changed files that this commit leaves out: the list names none of them yet.
+func list(x sio.IO, model []state.Step, step state.Step, later []string) (string, error) {
+	if !slices.ContainsFunc(step.Owns, func(p string) bool { return strings.HasPrefix(p, docsDir) }) {
 		return "", nil
 	}
 	names, err := x.Files.List(strings.TrimSuffix(docsDir, "/"))
-	if err != nil {
 	if errors.Is(err, sio.ErrNotFound) {
 		return "", nil
+	} else if err != nil {
+		return "", err
 	}
+	read, err := x.Files.Read(manifestPath)
+	old := string(read)
+	if errors.Is(err, sio.ErrNotFound) {
+		old = "---\ntitle: The documents of this project\n---\n\n"
+	} else if err != nil {
 		return "", err
 	}
-	names = slices.DeleteFunc(names, func(n string) bool { return slices.Contains(later, docsDir+n) })
+	text := withDocs(old, slices.DeleteFunc(names, func(n string) bool { return slices.Contains(later, docsDir+n) }), model)
+	if text == string(read) {
+		return "", nil
+	}
+	return manifestPath, keep.Replace(x.Files, manifestPath, owner, read, []byte(text))
+}
+
+// withDocs gives the manifest old with a line for each document of names, the files in docs/. A line of the person stays; a document that
+// is not listed comes at the end, those of the steps first; SE's line of a document that is gone goes.
+func withDocs(old string, names []string, model []state.Step) string {
 	docs := map[string]string{} // the link of a document -> its title
 	var order []string
 	add := func(name, title string) {

 	}
 	for _, s := range model {
 		for _, p := range s.Owns {
-			if in(p) {
-				add(strings.TrimPrefix(p, docsDir), s.Name)
+			if name, in := strings.CutPrefix(p, docsDir); in {
+				add(name, s.Name)
 			}
 		}
 	}
 	for _, n := range names {
 		add(n, strings.TrimSuffix(n, ".md"))
 	}
-	old, err := x.Files.Read(manifestPath)
-	if err != nil && !errors.Is(err, sio.ErrNotFound) {
-		return "", err
-	}
-	read := old
-	if err != nil {
-		old = []byte("---\ntitle: The documents of this project\n---\n\n")
-	}
-	eol := keep.EOL(string(old))
+	eol := keep.EOL(old)
 	var out []string
 	var fence keep.Fence // a line in a block of code stays as it is; its document counts as listed all the same
-	for _, line := range strings.SplitAfter(string(old), "\n") {
+	for _, line := range strings.SplitAfter(old, "\n") {
 		l := strings.TrimRight(line, "\r\n")
 		code := fence.In(l)
 		if m := listed.FindStringSubmatch(l); m != nil {

 			at++
 		}
 	}
-	for _, d := range order {
-		out = slices.Insert(out, at, docLine(d, docs[d])+eol)
-		at++
-	}
-	text := strings.Join(out, "")
-	if text == string(read) {
-		return "", nil
+	for i, d := range order {
+		order[i] = docLine(d, docs[d]) + eol
 	}
-	return manifestPath, keep.Replace(x.Files, manifestPath, owner, read, []byte(text))
+	return strings.Join(slices.Insert(out, at, order...), "")
 }
 
 // docLine is the line of the document doc in the manifest.

 // lead refuses the end of the step that owns the README while a README does not name the list of documents: a reader begins
 // there. The README is the person's file, so SE asks for the line and does not write it. A project with no README or no
 // list has nothing to name. nil: nothing is missing.
-func lead(x sio.IO, step Step) *cli.Answer {
-	if !step.owned(readme) {
+func lead(x sio.IO, step state.Step) *cli.Answer {
+	if !step.Owned(readme) {
 		return nil
 	}
 	b, err := x.Files.Read(readme)

 		return nil
 	}
 	if err != nil {
-		a := cli.Fail(errid.StateRead, "cannot read the README ("+err.Error()+")", "run se "+step.ID+" again")
+		a := cannotRead("the README", err, "se "+step.ID)
 		return &a
 	}
-	a := cli.Refuse(errid.StateStepDocuments, "step "+step.ID+" is not done; nothing committed: "+readme+" does not name the list of the documents",
-		"add this line to "+readme+": The documents: ["+manifestPath+"]("+manifestPath+"), then se "+step.ID)
-
-	return &a
+	return notDone(errid.StateStepDocuments, step, readme+" does not name the list of the documents",
+		"add this line to "+readme+": The documents: ["+manifestPath+"]("+manifestPath+")")
 }
