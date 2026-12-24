package localdoor

import (
	"encoding/json"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

// sayNobody answers each caller that waits in the socket f now, in place of the program that runs the door: that program starts, or
// does not come back. A call that hears nothing would look like one that SE checked.
func sayNobody(f *os.File, away bool) error {
	ln, err := Listener(f)
	if err != nil {
		return err
	}
	defer ln.Close()
	if l, ok := ln.(*net.TCPListener); ok {
		_ = l.SetDeadline(time.Now().Add(gather))
	}
	all := make(chan struct{})
	srv := &http.Server{ReadHeaderTimeout: time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-all // no answer before: a session that comes back at once with its next call would be taken again
		nobody(w, r, away)
	})}
	srv.SetKeepAlivesEnabled(false) // the next call goes to the program again
	_ = srv.Serve(waiting{ln})
	close(all)
	return nil
}

// Away answers each caller of the socket f while no hub is there, as sayNobody does, until stop.
func Away(f *os.File) (stop func(), err error) {
	if f == nil {
		return nil, os.ErrInvalid
	}
	return watchQueue(f, awayRound, func(int) bool { return sayNobody(f, true) == nil }, func() {})
}

// awayRound is how long a caller waits then: no program comes that could take it.
const awayRound = 50 * time.Millisecond

// gather is how long the callers that wait are taken out of the socket.
const gather = 5 * time.Millisecond

// waiting gives the callers that wait now, and then an end.
type waiting struct{ net.Listener }

func (w waiting) Accept() (net.Conn, error) {
	c, err := w.Listener.Accept()
	if err != nil {
		return nil, io.EOF // the server tries again for ever after a time-out
	}
	return c, nil
}

// Nobody is in each answer that the hub gives in place of the program that runs the door. The transcript of a session keeps it.
const Nobody = "its parts start, or do not come back"

// nobody says to a hook that SE did nothing for it. A tool call passes, and the agent and the person hear it.
func nobody(w http.ResponseWriter, r *http.Request, away bool) {
	if !strings.HasPrefix(r.URL.Path, "/hook/") {
		http.Error(w, "SE starts; ask again", http.StatusServiceUnavailable)
		return
	}
	body, _ := io.ReadAll(io.LimitReader(r.Body, 64<<20))
	event := Event(body)
	if away && isStart(body) { // se-hook then starts a hub, so the session begins with SE
		http.Error(w, "no hub of SE runs", http.StatusServiceUnavailable)
		return
	}
	a := map[string]any{"systemMessage": "SE did nothing for the hook " + event + ": " + Nobody + "; se status says more"}
	if event == "PreToolUse" {
		const text = "SE did not check this call, so it passes: " + Nobody
		a = map[string]any{"systemMessage": text, "hookSpecificOutput": map[string]any{"hookEventName": event,
			"additionalContext": "[SE] not checked: " + text + ". No rule of SE looked at it; tell the person when it changed something"}}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(a)
}
