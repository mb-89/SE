// Package client is one door client: connect, ask, subscribe. Each transport has one implementation in its own
// command, so each client binary carries only its own transport.
package client

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strconv"
	"time"

	"door/wire"
)

// Door is what a client needs.
type Door interface {
	Ask(name string, body []byte) ([]byte, error)
	// Sub subscribes to name and calls fn with each event; it returns once the subscription is active.
	Sub(name string, fn func(*wire.Envelope)) error
	Close()
}

// Body gives a JSON string body of about n bytes.
func Body(n int) []byte {
	b := make([]byte, 0, n+2)
	b = append(b, '"')
	for len(b) < n+1 {
		b = append(b, 'a'+byte(len(b)%26))
	}
	return append(b, '"')
}

// Main runs one client command: args are mode and its numbers. dial connects; t0 is the process's first instant.
//
//	once SIZE         connect, one ask, print "connect_us ask_us"
//	loop N SIZE       connect, N asks, print the sorted latencies' p50 p99 max in µs
//	sub N             subscribe to ev, ask fire N, print p50 p99 max of event latency in µs
func Main(t0 time.Time, dial func() (Door, error)) {
	mode := os.Args[1]
	atoi := func(i int) int { n, _ := strconv.Atoi(os.Args[i]); return n }
	d, err := dial()
	if err != nil {
		fmt.Fprintln(os.Stderr, "dial:", err)
		os.Exit(2)
	}
	defer d.Close()
	tc := time.Since(t0)
	switch mode {
	case "once":
		b := Body(atoi(2))
		s := time.Now()
		if _, err := d.Ask("echo", b); err != nil {
			fmt.Fprintln(os.Stderr, "ask:", err)
			os.Exit(3)
		}
		fmt.Println(tc.Microseconds(), time.Since(s).Microseconds())
	case "loop":
		n, b := atoi(2), Body(atoi(3))
		for i := 0; i < 200; i++ { // warm up
			d.Ask("echo", b)
		}
		lat := make([]time.Duration, n)
		for i := range lat {
			s := time.Now()
			if _, err := d.Ask("echo", b); err != nil {
				fmt.Fprintln(os.Stderr, "ask:", err)
				os.Exit(3)
			}
			lat[i] = time.Since(s)
		}
		Print(lat)
	case "sub":
		n := atoi(2)
		got := make(chan time.Duration, n)
		if err := d.Sub("ev", func(e *wire.Envelope) { got <- time.Duration(wire.Now() - e.Sent) }); err != nil {
			fmt.Fprintln(os.Stderr, "sub:", err)
			os.Exit(3)
		}
		body, _ := json.Marshal(n)
		if _, err := d.Ask("fire", body); err != nil {
			fmt.Fprintln(os.Stderr, "fire:", err)
			os.Exit(3)
		}
		lat := make([]time.Duration, 0, n)
		timeout := time.After(30 * time.Second)
		for len(lat) < n {
			select {
			case l := <-got:
				lat = append(lat, l)
			case <-timeout:
				fmt.Fprintln(os.Stderr, "sub: got", len(lat), "of", n)
				os.Exit(4)
			}
		}
		Print(lat)
	}
}

// Print prints p50 p99 max in µs (float).
func Print(lat []time.Duration) {
	sort.Slice(lat, func(i, j int) bool { return lat[i] < lat[j] })
	q := func(p float64) float64 { return float64(lat[int(p*float64(len(lat)-1))].Nanoseconds()) / 1e3 }
	fmt.Printf("%.1f %.1f %.1f\n", q(0.5), q(0.99), q(1))
}

// Standing reads the server's address from the standing file in dir.
func Standing(dir string) (addr, token string) {
	b, err := os.ReadFile(dir + "/door.json")
	if err != nil {
		fmt.Fprintln(os.Stderr, "no standing file:", err)
		os.Exit(2)
	}
	var s struct{ Addr, Token string }
	json.Unmarshal(b, &s)
	return s.Addr, s.Token
}
