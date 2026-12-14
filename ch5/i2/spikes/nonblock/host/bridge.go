package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"sync"
	"time"

	"nonblock/work"
)

// Bridgehead is native Go code compiled into the host. It wraps one wasm core (a Module with its queue). It runs
// long jobs on its own goroutines and gives the result to the core as a message when the job is done.
type Bridgehead struct {
	core *Module
	mu   sync.Mutex
	jobs map[uint64]*Ticket
	next uint64
}

// Start gives a ticket at once and runs the job on a goroutine. When the job is done, the bridgehead queues a short
// "done" message for the core, so the core can update its state in its own turn.
func (b *Bridgehead) Start(rounds uint64, msg []byte, onCore func(*Ticket)) *Ticket {
	t := &Ticket{Kind: long, Rounds: rounds, Done: make(chan struct{}), Sent: time.Now()}
	b.mu.Lock()
	b.next++
	t.ID = b.next
	b.jobs[t.ID] = t
	b.mu.Unlock()
	go func() {
		defer func() {
			if r := recover(); r != nil { // a panic in the bridgehead's goroutine is caught here
				t.Err = fmt.Errorf("bridgehead panic: %v", r)
			}
			t.Ended = time.Now()
			close(t.Done)
			b.core.Submit(&Ticket{Kind: short, In: msg, OnDone: onCore}) // the done event into the core
		}()
		if rounds == 0 {
			panic("bad job")
		}
		t.Result = work.Spin(1, rounds)
	}()
	return t
}

func benchBridgehead(x *rt, msg []byte, rounds uint64) {
	fmt.Println("== Bridgehead: native Go part in the host, wasm core for state ==")
	s := time.Now()
	sink = work.Spin(1, rounds)
	nat := time.Since(s)
	fmt.Printf("the long job natively, one goroutine: %s (in wasm: the -job time)\n", us(nat))

	core := x.inst(ctx, "core")
	b := &Bridgehead{core: NewModule(core, 0), jobs: map[uint64]*Ticket{}}
	coreDone := make(chan *Ticket, 1)
	t := b.Start(rounds, msg, func(c *Ticket) { coreDone <- c })
	var d dist
	tick := time.NewTicker(20 * time.Millisecond)
	swapped := false
	var swap time.Duration
loop:
	for {
		select {
		case <-t.Done:
			break loop
		case <-tick.C:
			st := &Ticket{Kind: short, In: msg}
			b.core.Submit(st)
			<-st.Done
			d = append(d, st.Ended.Sub(st.Sent))
			if !swapped && time.Since(t.Sent) > *jobFlag/2 {
				// Hot swap of the core while the job runs: stop the feeder, start a new instance, new feeder.
				ss := time.Now()
				b.core.Close()
				core.m.Close(ctx)
				core = x.inst(ctx, "core2")
				b.core = NewModule(core, 0)
				swap = time.Since(ss)
				swapped = true
			}
		}
	}
	tick.Stop()
	c := <-coreDone
	ev := c.Ended.Sub(t.Ended)
	fmt.Printf("short on the core while the bridgehead runs the job: %s\n", d)
	fmt.Printf("job %s; done event handled by the core %s after the job ended\n", us(t.Ended.Sub(t.Sent)), us(ev))
	fmt.Printf("core swapped during the job in %s; the job went on, err %v\n", us(swap), t.Err)

	// Four jobs at once: the bridgehead uses the cores; a wasm instance cannot.
	s = time.Now()
	var ts []*Ticket
	for k := 0; k < 4; k++ {
		ts = append(ts, b.Start(rounds/4, msg, nil))
	}
	for _, t := range ts {
		<-t.Done
	}
	fmt.Printf("4 jobs of a quarter each on 4 goroutines: %s (one job of the full size: %s)\n", us(time.Since(s)), us(nat))

	// A panic in the bridgehead's goroutine: recovered.
	p := b.Start(0, msg, nil)
	<-p.Done
	fmt.Printf("panic in a bridgehead goroutine with recover: err %q; host alive\n", p.Err)

	// A Go fatal error in the bridgehead (concurrent map writes): run in a child process, see its exit.
	exe, _ := os.Executable()
	out, err := exec.Command(exe, "fatal").CombinedOutput()
	first := string(out)
	if i := indexByte(first, '\n'); i > 0 {
		first = first[:i]
	}
	fmt.Printf("fatal error in a bridgehead (child process): %q, exit %v; the whole host is gone\n", first, err)
	b.core.Close()
	core.m.Close(ctx)
	fmt.Println()
}

var sink uint64

func indexByte(s string, c byte) int {
	for i := 0; i < len(s); i++ {
		if s[i] == c {
			return i
		}
	}
	return -1
}

// fatal makes the Go runtime's fatal error "concurrent map writes". recover cannot catch it.
func fatal() {
	defer func() { recover() }()
	m := map[int]int{}
	var wg sync.WaitGroup
	for g := 0; g < runtime.NumCPU(); g++ {
		wg.Add(1)
		go func() {
			defer func() { recover() }()
			defer wg.Done()
			for i := 0; i < 10_000_000; i++ {
				m[i%100] = i
			}
		}()
	}
	wg.Wait()
	fmt.Println("no fatal error this time")
}
