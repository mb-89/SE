package real_test

import (
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"testing"
	"time"

	"se/internal/io/localdoor"
	kit "se/internal/testkit/real"
)

// Two homes that install side by side get two ports, also when the door of each opens only a moment after its install took
// the port, as the hub of a real install does.
func TestTwoHomesTakeNoPortTogether(t *testing.T) {
	homes := []string{"one", "two"}
	ports := make([]int, len(homes))
	var wg sync.WaitGroup
	for i, home := range homes {
		config := filepath.Join(t.TempDir(), "hook.json")
		wg.Go(func() {
			t.Run(home, func(sub *testing.T) {
				kit.Setup(sub, func() string {
					port, err := localdoor.Choose("user", localdoor.Answers)
					if err != nil {
						sub.Fatal(err)
					}
					ports[i] = port
					c := localdoor.Config{Port: port, Token: home}
					if err := os.WriteFile(config, c.Bytes(), 0o600); err != nil {
						sub.Fatal(err)
					}
					// The door stays open until both homes are set up.
					time.Sleep(200 * time.Millisecond)
					openDoor(t, c)
					return config
				})
			})
		})
	}
	wg.Wait()
	if ports[0] == ports[1] {
		t.Fatalf("both homes took port %d", ports[0])
	}
}

// openDoor listens on the port of c until t ends and answers as SE's door does to a route it does not have: 404 with the
// token of c, 401 with another. When the port is taken already, nothing opens.
func openDoor(t *testing.T, c localdoor.Config) {
	l, err := net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(c.Port))
	if err != nil {
		t.Log(err)
		return
	}
	s := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+c.Token {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	})}
	go func() { _ = s.Serve(l) }()
	t.Cleanup(func() { _ = s.Close() })
}
