package programs

import "testing"

// The end of a module program that crashed is its panic, not the last frame of its stack.
func TestTheTailNamesThePanic(t *testing.T) {
	for _, c := range []struct{ said, want string }{
		{"a line\npanic: planted\n\ngoroutine 7 [running]:\nmain.f()\n\t/x/main.go:3 +0x1d\nexit status 2\n", "panic: planted"},
		{"fatal error: all goroutines are asleep - deadlock!\n\ngoroutine 1\n", "fatal error: all goroutines are asleep - deadlock!"},
		{"first\nlast\n\n", "last"}, {"", ""},
	} {
		b := &tailBuffer{}
		_, _ = b.Write([]byte(c.said))
		if got := b.last(); got != c.want {
			t.Errorf("%q: %q; want %q", c.said, got, c.want)
		}
	}
}
