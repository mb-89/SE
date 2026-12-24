package programs

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"se/internal/io/localdoor"
)

// takerEnv makes the test binary act as a new build that takes over: it writes what it got to the file of this name.
const takerEnv = "SE_TEST_TAKER"

// newerEnv names a newer build, which takes the file of the taker as the taker starts; the taker then writes its stamp.
const newerEnv = "SE_TEST_NEWER"

// asEnv makes the taker a build that "ends" before its first act, one that "waits" before it, or an "old" one, which does
// not know the handover: it writes at each start whether it has a mark. It lives on when it has one, and else takes the
// port of portEnv. A "slow" one needs longer for its first act than for a step of the handover. Two more say where they
// are and end: "at" writes its folder, and "path" prints its PATH.
const (
	asEnv   = "SE_TEST_AS"
	portEnv = "SE_TEST_PORT"
)

// taker is the main of the new build.
func taker() {
	if to := os.Getenv(takerEnv); to != "" {
		switch os.Getenv(asEnv) {
		case "waits": // it starts, and goes on once the file beside its own is there
			_ = os.WriteFile(to, nil, 0o600)
			for _, err := os.Stat(to + ".go"); err != nil; _, err = os.Stat(to + ".go") {
				time.Sleep(time.Millisecond)
			}
			Process{}.Left()
			time.Sleep(time.Minute)
		case "slow": // a virus scanner reads the new program first
			time.Sleep(takeWait + time.Second)
		case "at":
			at, _ := os.Getwd()
			_ = os.WriteFile(to, []byte(at), 0o600)
			os.Exit(0)
		case "path":
			fmt.Println(os.Getenv("PATH"))
			os.Exit(0)
		case "ends":
			os.Exit(2)
		case "old":
			marked := os.Getenv(successorEnv) != ""
			said := fmt.Sprintln("start", marked)
			if !marked {
				_, err := net.Listen("tcp", os.Getenv(portEnv))
				said += fmt.Sprintln("its port, error", err)
			}
			f, _ := os.OpenFile(to, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
			_, _ = f.WriteString(said)
			_ = f.Close()
			if marked {
				time.Sleep(time.Minute) // nothing comes before its word
			}
			os.Exit(0)
		}
		if newer := os.Getenv(newerEnv); newer != "" {
			_ = os.Rename(newer, os.Args[0])
			_ = os.WriteFile(to, []byte(Process{}.Stamp()), 0o600)
			os.Exit(0)
		}
		if door := (Process{}).Door(); door != nil { // a module program: it says whether the handle is the socket
			ln, err := localdoor.Listener(door) // on Windows the socket is tied to the program that listened last
			said := fmt.Sprint(err)
			if err == nil {
				said = ln.Addr().String()
			}
			_ = os.WriteFile(to, []byte(said+" "+os.Getenv(doorEnv)), 0o600)
			os.Exit(0)
		}
		left, door, ok := Process{}.Left()
		if ok && door != nil {
			ln, err := net.FileListener(door)
			if err == nil {
				_ = ln.(*net.TCPListener).SetDeadline(time.Now().Add(5 * time.Second)) // a hang guard only
				_, err = ln.Accept()
			}
			left = fmt.Append(left, " and a caller, error ", err)
		}
		_ = os.WriteFile(to, left, 0o600)
		os.Exit(0)
	}
}

// A program that knows the handover gets the values and the socket, with the caller that waits in it. One that does not,
// an older build, is started anew with neither: it takes its port itself.
func TestASuccessorGetsWhatItKnows(t *testing.T) {
	dir := t.TempDir()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	handle := func() *os.File {
		t.Helper()
		door, err := ln.(*net.TCPListener).File()
		if err != nil {
			t.Fatal(err)
		}
		return door
	}
	door := handle()
	take := func(exe, to, as string) error {
		return Process{}.successor(takeWait, exe, nil, append(os.Environ(), takerEnv+"="+to, asEnv+"="+as, portEnv+"="+ln.Addr().String()),
			[]byte("the values"), door, nil) // takeWait: the test does not wait longer for the old build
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
	caller, err := net.DialTimeout("tcp", ln.Addr().String(), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer caller.Close()
	knows := filepath.Join(dir, "knows")
	if err := take(os.Args[0], knows, ""); err != nil {
		t.Fatal(err)
	}
	wrote(knows, "the values and a caller, error <nil>")
	seen := filepath.Join(dir, "seen")
	door = handle()
	_ = ln.Close() // now only door holds the port
	if err := take(os.Args[0], seen, "old"); err != nil {
		t.Fatal(err)
	}
	wrote(seen, "start true\nstart false\nits port, error <nil>\n")
	// Not Stat: on Windows it asks the system about the number that a closed file has, and names no closed file.
	if err := door.Close(); !errors.Is(err, os.ErrClosed) {
		t.Errorf("a second close of the socket: %v; want %v", err, os.ErrClosed)
	}
}

// A successor that is slow to start, such as while a virus scanner reads the new program, takes the place: it is not ended
// and started a second time, without the values.
func TestASlowSuccessorTakesThePlace(t *testing.T) {
	t.Parallel() // it takes as long as the slow start
	to := filepath.Join(t.TempDir(), "slow")
	if err := (Process{}).Successor(os.Args[0], nil, append(os.Environ(), takerEnv+"="+to, asEnv+"=slow"), []byte("the values"), nil, nil); err != nil {
		t.Fatal(err)
	}
	for end := time.Now().Add(10 * time.Second); ; time.Sleep(10 * time.Millisecond) { // a hang guard only
		got, err := os.ReadFile(to)
		if string(got) == "the values" {
			return
		}
		if time.Now().After(end) {
			t.Fatalf("the slow successor got %q, error %v; want the values", got, err)
		}
	}
}

// A person who ends a program while its successor starts ends both, and no successor starts after that.
func TestAStoppedProgramGetsNoSuccessor(t *testing.T) {
	to, stop := filepath.Join(t.TempDir(), "started"), make(chan struct{})
	take := func(stop chan struct{}) error { // an hour: only the person ends the wait for the first word
		end := make(chan error, 1)
		go func() {
			end <- Process{}.successor(time.Hour, os.Args[0], nil, append(os.Environ(), takerEnv+"="+to, asEnv+"=waits"), nil, nil, stop)
		}()
		select {
		case err := <-end:
			return err
		case <-time.After(20 * time.Second): // a hang guard only
			return errors.New("the person waits for a successor that says nothing")
		}
	}
	go func() {
		for _, err := os.Stat(to); err != nil; _, err = os.Stat(to) {
			time.Sleep(time.Millisecond)
		}
		close(stop) // the successor has not said its first word, and never does
	}()
	if err := take(stop); !errors.Is(err, ErrStopped) { // it comes back once the successor has ended
		t.Errorf("stopped while the successor starts: %v; want %v", err, ErrStopped)
	}
	if err := os.Remove(to); err != nil {
		t.Fatal(err)
	}
	if err := take(stop); !errors.Is(err, ErrStopped) {
		t.Errorf("stopped before the start: %v; want %v", err, ErrStopped)
	}
	if _, err := os.Stat(to); err == nil {
		t.Error("a program that a person ended started a successor")
	}
}

// MOD1.12: a module program gets a handle on the socket of the door, at each start; the hub's own stays open.
func TestAModuleProgramGetsTheDoor(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	door, err := ln.(*net.TCPListener).File()
	if err != nil {
		t.Fatal(err)
	}
	defer door.Close()
	for i := range 2 {
		to, end := filepath.Join(t.TempDir(), "said"), make(chan int, 1)
		if _, err := (Modules{Door: door}).Start(os.Args[0], nil, map[string]string{takerEnv: to}, func(code int, _ string) { end <- code }); err != nil {
			t.Fatal(err)
		}
		select {
		case <-end:
		case <-time.After(20 * time.Second): // a hang guard only
			t.Fatal("the module program does not end")
		}
		if got, _ := os.ReadFile(to); string(got) != ln.Addr().String()+" " {
			t.Errorf("start %d: the program has the socket %q; want %s, and no variable that a child would read", i+1, got, ln.Addr())
		}
	}
}
