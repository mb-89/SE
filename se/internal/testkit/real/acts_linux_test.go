package real

import "testing"

// A lock that a new Git takes and drops is no write: the budgets of the costs must hold with each version of Git.
func TestALockThatWritesNothingIsNoWrite(t *testing.T) {
	a := &Acts{ends: []string{"/p"}}
	l := &actLog{half: map[string]string{}, cwd: map[string]string{}}
	c := a.parse(l, `7 openat(AT_FDCWD, "/p/.git/AUTO_MERGE.lock", O_RDWR|O_CREAT|O_EXCL, 0666) = 3
7 openat(AT_FDCWD, "/p/.git/packed-refs.lock", O_RDWR|O_CREAT|O_EXCL, 0666) = 3
7 openat(AT_FDCWD, "/p/.git/index.lock", O_RDWR|O_CREAT|O_EXCL, 0666) = 3
`)
	if n := c.Row(); n != [4]int{0, 0, 1, 2} {
		t.Fatalf("the row is %v; want one write, of index.lock, and two asks", n)
	}
}
