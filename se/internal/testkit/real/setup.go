package real

import (
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"se/internal/io/localdoor/hookport"
	"se/internal/io/osdoor"
)

// Setup runs install, which installs SE in the home of a test and starts its hub, and gives config, the path of the hook.json
// of that home. An install takes the first port of SE's range on which nobody listens, and its hub listens there a moment
// later. So one install runs at a time on this machine, also of tests in other programs, until the door of the home answers
// for its own token. Without this two homes can take one port: the hooks of one then reach the hub of the other, or nobody
// once that one has ended. A home that ends its hub frees its port too, so it starts the next one in here.
func Setup(t testing.TB, install func() (config string)) {
	t.Helper()
	free, err := osdoor.Real{}.Lock(filepath.Join(os.TempDir(), "se-test-setup.lock"))
	if err != nil {
		t.Fatal(err)
	}
	defer free()
	b, err := os.ReadFile(install())
	if err != nil {
		t.Fatal(err)
	}
	door, err := hookport.Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	said := ""
	for end := time.Now().Add(30 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		if said = asks(door); said == "" {
			return
		}
	}
	t.Fatalf("the door of this home does not answer on port %d: %s", door.Port, said)
}

// asks posts to a route that no door has: only the door with this token looks for the route and finds none. "" means it did.
func asks(c hookport.Config) string {
	r, err := http.NewRequest(http.MethodPost, "http://127.0.0.1:"+strconv.Itoa(c.Port)+"/none", strings.NewReader("{}"))
	if err != nil {
		return err.Error()
	}
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Authorization", "Bearer "+c.Token)
	resp, err := (&http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{DisableKeepAlives: true}}).Do(r)
	if err != nil {
		return err.Error()
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		return resp.Status
	}
	return ""
}
