package programs

import (
	"strings"
	"testing"
)

// The end of a module program that crashed is its panic, not the last frame of its stack.
func TestTheTailNamesThePanic(t *testing.T) {
	for _, c := range []struct{ said, want string }{
		{"a line\npanic: planted\n\ngoroutine 7 [running]:\nmain.f()\n\t/x/main.go:3 +0x1d\nexit status 2\n", "panic: planted"},
		{"fatal error: all goroutines are asleep - deadlock!\n\ngoroutine 1\n", "fatal error: all goroutines are asleep - deadlock!"},
		{"first\nlast\n\n", "last"}, {"", ""},
		{"panic: planted\n\ngoroutine 7 [running]:\nmain.f()\n\t/usr/go/src/map.go:3 +0x1d\nse/internal/hub.g()\n\t/b/se/internal/hub/parts.go:12 +0x1d\nse/x()\n\t/b/se/internal/hub/x.go:9\n" +
			strings.Repeat("goroutine 9 [select]:\nse/x()\n\t/b/se/internal/hub/x.go:9 +0x1\n", 500), "panic: planted at se/internal/hub/parts.go:12"},
		{"goroutine 7 [running]:\ninternal/runtime/maps.fatal()\n\t/usr/go/map.go:3 +0x1d\nse/x()\n\tse/internal/items/index.go:7 +0x1d\n", "a fatal error of Go at se/internal/items/index.go:7"},
	} {
		b := &tailBuffer{}
		_, _ = b.Write([]byte(c.said))
		if got := b.last(); got != c.want {
			t.Errorf("%q: %q; want %q", c.said, got, c.want)
		}
	}
}
