package programs

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	sio "se/internal/io"
)

// realNode gives a project with the script text, for the real Node.
func realNode(t *testing.T, text string) Real {
	t.Helper()
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "tool.js"), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return Real{Dir: dir}
}

// A kept script answers line by line in one process, starts again after it ended, and is ended when it takes too long or
// is idle.
func TestRealLines(t *testing.T) {
	r := realNode(t, `require('readline').createInterface({ input: process.stdin }).on('line', (l) => {
		if (l === 'die') { console.error('boom'); process.exit(3); }
		if (l !== 'hang') console.log(l + ' ' + process.pid + ' ' + process.env.WHO);
	});`)
	r.Env = append(os.Environ(), "WHO=agent")
	l := &Lines{Real: r, File: "tool.js", Idle: time.Minute}
	defer l.Kill()
	ask := func(line string) string {
		t.Helper()
		b, err := l.Ask([]byte(line), 20*time.Second)
		if err != nil {
			t.Fatalf("%s: %v", line, err)
		}
		return string(b)
	}
	one, two := strings.Fields(ask("a")), strings.Fields(ask("b"))
	if len(one) != 3 || one[0] != "a" || two[0] != "b" || one[1] != two[1] || one[2] != "agent" {
		t.Errorf("%v, %v; want one process", one, two)
	}
	if _, err := l.Ask([]byte("die"), 20*time.Second); err == nil || !strings.Contains(err.Error(), "exit status 3") || !strings.Contains(err.Error(), "boom") {
		t.Errorf("a process that ended: %v", err)
	}
	if again := strings.Fields(ask("c")); again[1] == one[1] {
		t.Error("the ask after the end came from the ended process")
	}
	late := (*sio.Late)(nil)
	if _, err := l.Ask([]byte("hang"), 200*time.Millisecond); !errors.As(err, &late) {
		t.Errorf("a process that hangs: %v", err)
	}
	go func() { _, _ = l.Ask([]byte("hang"), 2*time.Second) }()
	for end := time.Now().Add(10 * time.Second); l.turn.TryLock(); time.Sleep(time.Millisecond) { // until it has the turn
		l.turn.Unlock()
		if time.Now().After(end) {
			t.Fatal("the ask does not begin")
		}
	}
	if b, err := l.Ask([]byte("next"), time.Second); err != nil || !strings.HasPrefix(string(b), "next ") {
		t.Errorf("an ask that waited 2 s for its turn, with 1 s for itself: %q %v", b, err)
	}
	l.Idle = 50 * time.Millisecond
	ask("d")
	for end := time.Now().Add(10 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		l.mu.Lock()
		gone := l.run == nil
		l.mu.Unlock()
		if gone {
			break
		}
		if time.Now().After(end) {
			t.Fatal("the idle process stays")
		}
	}
	ask("e")
}

// Script runs in the folder of the caller, gives the exit code of the script, and takes no file outside the project.
func TestRealScript(t *testing.T) {
	r := realNode(t, `console.log(process.cwd(), process.argv.slice(2).join(' ')); process.exitCode = 4;`)
	var out bytes.Buffer
	code, err := r.Script("tool.js", []string{"a b", "c"}, nil, &out, nil)
	cwd, _ := os.Getwd()
	if err != nil || code != 4 || !strings.Contains(out.String(), cwd) || !strings.Contains(out.String(), "a b c") {
		t.Errorf("%d %v %q", code, err, out.String())
	}
	if _, err := r.Script("../tool.js", nil, nil, &out, nil); err == nil {
		t.Error("a file outside the project ran")
	}
}
