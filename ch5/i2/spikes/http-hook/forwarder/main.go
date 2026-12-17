// Command forwarder is the thin process hook of spike SP13: it posts the event on stdin to the local server and
// prints the answer. When the server does not answer, it prints nothing and exits 0: the call passes.
package main

import (
	"bytes"
	"io"
	"net/http"
	"os"
	"time"
)

func main() {
	in, _ := io.ReadAll(os.Stdin)
	c := http.Client{Timeout: 2 * time.Second}
	r, err := c.Post("http://127.0.0.1:18431/"+os.Args[1], "application/json", bytes.NewReader(in))
	if err != nil || r.StatusCode != 200 {
		return
	}
	io.Copy(os.Stdout, r.Body)
}
