package statedir

import (
	"os"
	"path/filepath"
	"testing"
)

// The runtime folder of a program that is gone goes when the next program names itself.
func TestTheFolderOfAProgramThatIsGone(t *testing.T) {
	run, bin := t.TempDir(), t.TempDir()
	one, two := filepath.Join(bin, "one"), filepath.Join(bin, "two")
	for _, p := range []string{one, two} {
		if err := os.WriteFile(p, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := Claim(Own(run, p), p, "hub"); err != nil {
			t.Fatal(err)
		}
	}
	there := func(p string) bool { _, err := os.Stat(Own(run, p)); return err == nil }
	if !there(one) || !there(two) {
		t.Fatal("the folder of a program that is there went")
	}
	if err := os.Remove(one); err != nil {
		t.Fatal(err)
	}
	if err := Claim(Own(run, two), two, "hub"); err != nil || there(one) || !there(two) {
		t.Errorf("%v: the folder of the program that is gone %v, of the other one %v; want only the other one", err, there(one), there(two))
	}
}
