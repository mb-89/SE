// Command spike renders the sample page, serves SE's stand-in live server, and reads a saved copy back.
//
//	spike gen <out> <live-url>
//	spike serve <port> <mode>     mode: cors (CORS and private network headers) or bare (none)
//	spike read <file>...
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"pagespike"
)

func main() {
	if len(os.Args) < 3 {
		fail(fmt.Errorf("usage: spike gen|serve|read ..."))
	}
	switch os.Args[1] {
	case "gen":
		page, err := pagespike.Render(pagespike.Sample(20), os.Args[3])
		fail(err)
		fail(os.WriteFile(os.Args[2], page, 0o644))
		fmt.Printf("{\"bytes\":%d}\n", len(page))
	case "serve":
		serve(os.Args[2], os.Args[3])
	case "read":
		out := []any{}
		for _, name := range os.Args[2:] {
			start := time.Now()
			page, err := os.ReadFile(name)
			fail(err)
			is, err := pagespike.Read(page)
			fail(err)
			took := time.Since(start)
			states := map[string]string{}
			for _, c := range is.Comments {
				states[c.ID] = is.CommentState(c)
			}
			out = append(out, map[string]any{"file": filepath.Base(name), "bytes": len(page),
				"readMicros": took.Microseconds(), "values": is.Values(), "comments": is.Comments,
				"commentStates": states, "decisions": is.Decisions, "edits": len(is.Edits)})
		}
		b, _ := json.MarshalIndent(out, "", "  ")
		fmt.Println(string(b))
	}
}

func serve(port, mode string) {
	page, err := pagespike.Render(pagespike.Sample(20), "http://127.0.0.1:"+port)
	fail(err)
	mux := http.NewServeMux()
	mux.HandleFunc("/page.html", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(page)
	})
	mux.HandleFunc("/live", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(os.Stderr, "live %s origin=%q pna=%q\n", r.Method, r.Header.Get("Origin"),
			r.Header.Get("Access-Control-Request-Private-Network"))
		if mode == "cors" {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Private-Network", "true")
			w.Header().Set("Access-Control-Allow-Methods", "GET")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"fields":{"field-03":"live value 3"}}`)
	})
	fmt.Fprintln(os.Stderr, "ready")
	fail(http.ListenAndServe("127.0.0.1:"+port, mux))
}

func fail(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
