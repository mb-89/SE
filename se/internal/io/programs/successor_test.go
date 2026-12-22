package programs

import (
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// takerEnv makes the test binary act as a new build that takes over: it writes what it got to the file of this name.
const takerEnv = "SE_TEST_TAKER"

// newerEnv names a newer build, which takes the file of the taker as the taker starts; the taker then writes its stamp.
const newerEnv = "SE_TEST_NEWER"

// asEnv makes the taker a build that "ends" before its first act, or an "old" one, which does not know the handover: it
// writes its mark at each start, and lives on when it has one.
const asEnv = "SE_TEST_AS"

// taker is the main of the new build.
func taker() {
	if to := os.Getenv(takerEnv); to != "" {
		switch mark := os.Getenv(successorEnv); os.Getenv(asEnv) {
		case "ends":
			os.Exit(2)
		case "old":
			f, _ := os.OpenFile(to, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
			_, _ = f.WriteString("start " + mark + "\n")
			_ = f.Close()
			if mark != "" {
				_, _ = io.ReadAll(os.Stdin)
			}
			os.Exit(0)
		}
		if newer := os.Getenv(newerEnv); newer != "" {
			_ = os.Rename(newer, os.Args[0])
			_ = os.WriteFile(to, []byte(Process{}.Stamp()), 0o600)
			os.Exit(0)
		}
		left, door, ok := Process{}.Left()
		if ok && door != nil {
			if ln, err := net.FileListener(door); err == nil {
				left = append(left, " on "+ln.Addr().String()...)
			}
		}
		_ = os.WriteFile(to, left, 0o600)
		os.Exit(0)
	}
}

// A program that knows the handover gets the values and the socket. One that does not, an older build, is started
// anew with neither: it takes its port itself.
func TestASuccessorGetsWhatItKnows(t *testing.T) {
	dir := t.TempDir()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	handle := func() (door *os.File, mark, on string) { // what the successor gets of the socket: nothing on Windows
		t.Helper()
		if !passesHandles {
			return nil, "word", ""
		}
		if door, err = ln.(*net.TCPListener).File(); err != nil {
			t.Fatal(err)
		}
		return door, "door,word", " on " + ln.Addr().String()
	}
	door, _, on := handle()
	take := func(exe, to, as string) error {
		return Process{}.Successor(exe, nil, append(os.Environ(), takerEnv+"="+to, asEnv+"="+as), []byte("the values"), door)
	}
	wrote := func(file string, want string) {
		t.Helper()
		for end := time.Now().Add(10 * time.Second); ; time.Sleep(10 * time.Millisecond) {
			got, _ := os.ReadFile(file)
			if string(got) == want {
				return
			}
			if time.Now().After(end) {
				t.Fatalf("the successor wrote %q; want %q", got, want)
			}
		}
	}
	part := filepath.Join(dir, Real{}.File("part")) // a file that is still written: the socket stays open for the next try
	if err := os.WriteFile(part, []byte("a part of a program"), 0o700); err != nil {
		t.Fatal(err)
	}
	if take(part, "", "") == nil {
		t.Error("a part of a program started")
	}
	// One that starts and ends before its first act: a part that the system can run, or a broken build.
	if take(os.Args[0], filepath.Join(dir, "ends"), "ends") == nil {
		t.Error("a program that ended at once took the place")
	}
	knows := filepath.Join(dir, "knows")
	if err := take(os.Args[0], knows, ""); err != nil {
		t.Fatal(err)
	}
	wrote(knows, "the values"+on)
	seen := filepath.Join(dir, "seen")
	door, mark, _ := handle()
	if err := take(os.Args[0], seen, "old"); err != nil {
		t.Fatal(err)
	}
	wrote(seen, "start "+mark+"\nstart \n")
	if door == nil {
		return
	}
	if _, err := door.Stat(); err == nil || !strings.Contains(err.Error(), "closed") {
		t.Errorf("the socket is still open for the old build: %v", err)
	}
}
