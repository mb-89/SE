// Command mod is one module as its own process (option B). It joins the
// workspace account with the token, answers se.<module>.* in a queue group,
// and says ready. On SIGTERM it drains: no new requests, in-flight ones finish.
package main

import (
	"encoding/json"
	"os"
	"os/signal"
	"syscall"

	"github.com/nats-io/nats.go"
)

func main() {
	mod, ver := os.Getenv("SE_MODULE"), os.Getenv("SE_VERSION")
	nc, err := nats.Connect(os.Getenv("SE_URL"), nats.UserInfo(os.Getenv("SE_USER"), os.Getenv("SE_PASS")), nats.NoReconnect())
	if err != nil {
		os.Exit(3)
	}
	nc.QueueSubscribe("se."+mod+".*", mod, func(m *nats.Msg) {
		if m.Subject == "se."+mod+".crash" {
			os.Exit(2) // a crash of this module only
		}
		var v map[string]any
		if json.Unmarshal(m.Data, &v) != nil {
			m.Respond([]byte(`{"refused":"bad json"}`))
			return
		}
		v["v"] = ver
		out, _ := json.Marshal(v)
		m.Respond(out)
	})
	nc.Flush()
	nc.Publish("hub.ready."+mod, []byte(ver))
	nc.Flush()
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGTERM, os.Interrupt)
	<-sig
	done := make(chan struct{})
	nc.SetClosedHandler(func(*nats.Conn) { close(done) })
	nc.Drain()
	<-done
}
