package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"se/internal/testkit/real"
)

// SE_REAL=1: an edit counts at each moment of the start of the hub. A file is repaired, and a new one is written and
// committed at once, a bit later at each start. The repaired file has no open finding then, and the new one has its own,
// with no command that names a file.
func TestRealAnEditWhileTheHubStartsCounts(t *testing.T) {
	r := newFaultRig(t)
	put := func(p, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(r.proj, p), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	item := func(id, traces string) string {
		return "---\nid: " + id + "\nkind: requirement\ntraces: " + traces + "\n---\n"
	}
	put("b.md", item("REQ-BBBBB", "REQ-BBBBB"))
	for i := range 16 {
		after, fresh := time.Duration(i)*150*time.Millisecond, fmt.Sprintf("n%d.md", i)
		real.StopHub(r.pid())
		put("a.md", item("REQ-AAAAA", "REQ-CCCCC"))
		r.commit()
		started := make(chan string)
		go func() { started <- r.run("status") }()
		time.Sleep(after)
		put("a.md", item("REQ-AAAAA", "REQ-BBBBB"))
		put(fresh, item(fmt.Sprintf("REQ-NNN%02d", i), "REQ-DDDDD"))
		r.commit()
		<-started
		open := ""
		for range 50 {
			if open = r.run("findings", "--open"); !strings.Contains(open, "REQ-CCCCC") && strings.Contains(open, fresh) {
				break
			}
			time.Sleep(100 * time.Millisecond)
		}
		if strings.Contains(open, "REQ-CCCCC") {
			t.Errorf("an edit %v after the start: the finding of the repaired file is open: %s", after, open)
		}
		if !strings.Contains(open, fresh) {
			t.Errorf("a new file %v after the start has no finding: %s", after, open)
		}
	}
}
