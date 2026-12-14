// Command client stands in for one SE instance (an agent session's se or MCP
// server). It joins its workspace, asks each module once (starting it through
// the hub if no process answers), then stays until stdin closes.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/nats-io/nats.go"
)

func main() {
	url, _ := os.ReadFile(os.Getenv("HUB_STAND"))
	ws := os.Getenv("SE_USER")
	nc, err := nats.Connect(string(url), nats.UserInfo(ws, "tok-"+ws))
	if err != nil {
		fmt.Println("refused:", err)
		os.Exit(1)
	}
	for _, mod := range strings.Fields(os.Getenv("SE_MODULES")) {
		if err := ask(nc, mod); err != nil {
			fmt.Println("refused:", err)
			os.Exit(1)
		}
	}
	fmt.Println("ok")
	io.Copy(io.Discard, os.Stdin)
}

func ask(nc *nats.Conn, mod string) error {
	_, err := nc.Request("se."+mod+".get", []byte(`{"q":1}`), 5*time.Second)
	if errors.Is(err, nats.ErrNoResponders) {
		r, err := nc.Request("hub.start", []byte(mod), 6*time.Second)
		if err != nil {
			return err
		}
		if string(r.Data) != "ok" {
			return errors.New(string(r.Data))
		}
		_, err = nc.Request("se."+mod+".get", []byte(`{"q":1}`), 5*time.Second)
		return err
	}
	return err
}
