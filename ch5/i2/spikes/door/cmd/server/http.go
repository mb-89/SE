//go:build http_door

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"sync"

	"door/wire"
)

func init() { serves["http"] = serveHTTP }

func serveHTTP(dir, token string) (string, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	var smu sync.Mutex
	subs := map[chan []byte]bool{}
	mux := http.NewServeMux()
	auth := func(r *http.Request) bool { return r.Header.Get("Authorization") == "Bearer "+token }
	mux.HandleFunc("POST /call/{name}", func(w http.ResponseWriter, r *http.Request) {
		if !auth(r) {
			http.Error(w, "unknown token", http.StatusUnauthorized)
			return
		}
		b, _ := io.ReadAll(r.Body)
		e := wire.Envelope{Kind: "request", Name: r.PathValue("name"), Body: b}
		if e.Name == "fire" {
			var n int
			json.Unmarshal(b, &n)
			go fire(n, func(ev *wire.Envelope) {
				b, _ := json.Marshal(ev)
				smu.Lock()
				for c := range subs {
					select {
					case c <- b:
					default: // a slow page drops an event; it reads the value again
					}
				}
				smu.Unlock()
			})
			w.Write([]byte(`null`))
			return
		}
		a := wire.Handle(&e)
		w.Header().Set("Content-Type", "application/json")
		w.Write(a.Body)
	})
	mux.HandleFunc("GET /sub/{name}", func(w http.ResponseWriter, r *http.Request) {
		if !auth(r) && r.URL.Query().Get("token") != token {
			http.Error(w, "unknown token", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		c := make(chan []byte, 1024)
		smu.Lock()
		subs[c] = true
		smu.Unlock()
		defer func() { smu.Lock(); delete(subs, c); smu.Unlock() }()
		f := w.(http.Flusher)
		fmt.Fprint(w, ": ok\n\n")
		f.Flush()
		for {
			select {
			case b := <-c:
				fmt.Fprintf(w, "data: %s\n\n", b)
				f.Flush()
			case <-r.Context().Done():
				return
			}
		}
	})
	go http.Serve(ln, mux)
	return "http://" + ln.Addr().String(), nil
}
