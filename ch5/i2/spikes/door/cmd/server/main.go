// Command server is the hub stand-in: it opens one door (-kind) in -dir, writes the standing file door.json, and
// answers envelopes with wire.Handle. Each transport is in a file of its own behind a build tag, so a server built
// with one tag carries one transport (size check).
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"door/wire"
)

var serves = map[string]func(dir, token string) (addr string, err error){}

const token = "spike-token-0123456789abcdef"

func main() {
	kind := flag.String("kind", "", "nats, unix or http")
	dir := flag.String("dir", ".", "runtime folder")
	flag.Parse()
	serve, ok := serves[*kind]
	if !ok {
		fmt.Fprintln(os.Stderr, "this build has no door", *kind)
		os.Exit(2)
	}
	addr, err := serve(*dir, token)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	b, _ := json.Marshal(map[string]string{"Addr": addr, "Token": token})
	tmp := filepath.Join(*dir, "door.json.tmp")
	os.WriteFile(tmp, b, 0o600)
	os.Rename(tmp, filepath.Join(*dir, "door.json"))
	select {}
}

// fire sends n events to publish, one each 200 µs, each with its send time.
func fire(n int, publish func(*wire.Envelope)) {
	for i := 0; i < n; i++ {
		publish(&wire.Envelope{Kind: "event", Name: "ev", Sent: wire.Now(), Body: json.RawMessage(`{"n":1}`)})
		time.Sleep(200 * time.Microsecond)
	}
}
