package learn

import (
	"testing"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/git"
)

// E9 behaviour 6: a retro is due when the landings reach the next multiple of learn.retro_every after the retros.
func TestRetroDue(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Default})
	g := git.NewFake(tree)
	g.Init("main")
	for i, msg := range []string{"start", "land: a\n\nSE-Landing: 1", "land: b\n\nSE-Landing: 2"} {
		_ = tree.Seed("notes/"+string(rune('a'+i))+".md", []byte("x\n"))
		if _, err := g.CommitAll(msg, false); err != nil {
			t.Fatal(err)
		}
	}
	x := sio.IO{Files: tree, Git: g}
	for every, want := range map[int]bool{2: true, 1: true, 3: false, 0: false} {
		if n, due, err := RetroDue(x, every); n != 2 || due != want || err != nil {
			t.Errorf("every %d: %d %v %v", every, n, due, err)
		}
	}
	_ = tree.Seed(retrosDir+"/0001-retro.md", []byte("x\n"))
	if _, due, _ := RetroDue(x, 2); due {
		t.Error("due after one retro at 2 landings")
	}
}
