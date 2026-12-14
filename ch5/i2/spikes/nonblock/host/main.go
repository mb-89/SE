// Command host measures non-blocking patterns for one wazero instance per module.
// Run: go run . [-job 2s] [all|queue|during|worker|goroutines]
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"nonblock/work"
)

var ctx = context.Background()

func us(d time.Duration) string {
	switch {
	case d < time.Millisecond:
		return fmt.Sprintf("%.1f µs", float64(d.Nanoseconds())/1000)
	case d < time.Second:
		return fmt.Sprintf("%.1f ms", float64(d.Microseconds())/1000)
	}
	return fmt.Sprintf("%.2f s", d.Seconds())
}

type dist []time.Duration

func (d dist) pct(p float64) time.Duration {
	if len(d) == 0 {
		return 0
	}
	s := append(dist(nil), d...)
	sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })
	return s[int(p*float64(len(s)-1))]
}
func (d dist) String() string {
	return fmt.Sprintf("p50 %s, p99 %s, max %s (n=%d)", us(d.pct(.5)), us(d.pct(.99)), us(d.pct(1)), len(d))
}

func heap() uint64 {
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.HeapInuse
}

func sys() uint64 {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.Sys
}

var guestFlag = flag.String("guest", "guest.wasm", "the guest module file")
var jobFlag = flag.Duration("job", 2*time.Second, "CPU time of the long job")

func main() {
	flag.Parse()
	what := flag.Arg(0)
	if what == "fatal" {
		fatal()
		return
	}
	if what == "" {
		what = "all"
	}
	fmt.Printf("cores %d, GOMAXPROCS %d, %s\n", runtime.NumCPU(), runtime.GOMAXPROCS(0), runtime.Version())
	x := newRT(ctx)
	msg := work.Sample()
	fmt.Printf("message %d bytes\n", len(msg))
	rpm := calibrate(x)
	rounds := uint64(float64(rpm) * float64(jobFlag.Milliseconds()))
	fmt.Printf("long job: %d rounds, target %s\n\n", rounds, *jobFlag)
	if what == "all" || what == "queue" {
		benchQueue(x, msg)
	}
	if what == "all" || what == "during" {
		benchDuring(x, msg, rounds, rpm)
	}
	if what == "all" || what == "worker" {
		benchWorker(x, msg, rounds)
	}
	if what == "all" || what == "bridgehead" {
		benchBridgehead(x, msg, rounds)
	}
	if what == "all" || what == "goroutines" {
		probeGoroutines(x)
	}
	os.Exit(0)
}

// calibrate gives the rounds of Spin per millisecond inside the instance.
func calibrate(x *rt) uint64 {
	i := x.inst(ctx, "cal")
	defer i.m.Close(ctx)
	const n = 20_000_000
	i.call(ctx, "job_all", n)
	s := time.Now()
	i.call(ctx, "job_all", n)
	d := time.Since(s)
	rpm := uint64(float64(n) / (float64(d.Microseconds()) / 1000))
	fmt.Printf("calibrate: %d rounds in %s = %d rounds per ms\n", n, us(d), rpm)
	return rpm
}

// ---- Design 1: the ticket queue, short messages only ----

func benchQueue(x *rt, msg []byte) {
	fmt.Println("== Design 1: ticket queue in the host (short messages) ==")
	in := x.inst(ctx, "q")
	defer in.m.Close(ctx)
	// Baseline: a direct call with no queue.
	var direct dist
	ds := time.Now()
	for k := 0; k < 5000; k++ {
		s := time.Now()
		in.handle(ctx, msg)
		direct = append(direct, time.Since(s))
	}
	directRate := 5000 / time.Since(ds).Seconds()
	fmt.Println("direct call, no queue:", direct)

	m := NewModule(in, 0)
	defer m.Close()

	// Enqueue latency while the feeder works: one producer floods the queue.
	const N = 50000
	h0 := heap()
	ts := make([]*Ticket, N)
	var enq dist
	start := time.Now()
	for k := range ts {
		ts[k] = &Ticket{Kind: short, In: msg}
		s := time.Now()
		m.Submit(ts[k])
		enq = append(enq, time.Since(s))
	}
	all := time.Since(start)
	h1 := heap()
	for _, t := range ts {
		<-t.Done
	}
	el := time.Since(start)
	fmt.Printf("enqueue, 1 producer, %d messages: %s; all queued in %s\n", N, enq, us(all))
	fmt.Printf("  longest queue %d; heap for the queued tickets about %d KB (%d B per ticket, message shared)\n",
		m.Max, (h1-h0)>>10, (h1-h0)/N)
	fmt.Printf("  throughput: %d messages done in %s = %.0f per s (direct: %.0f per s)\n", N, us(el),
		float64(N)/el.Seconds(), directRate)
	for _, t := range ts {
		m.Collect(t.ID)
	}

	// Enqueue latency with 4 producers at once (several agents and hooks).
	var mu sync.Mutex
	var enq4 dist
	var wg sync.WaitGroup
	start = time.Now()
	var last []*Ticket
	for p := 0; p < 4; p++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var d dist
			var mine []*Ticket
			for k := 0; k < N/4; k++ {
				t := &Ticket{Kind: short, In: msg}
				s := time.Now()
				m.Submit(t)
				d = append(d, time.Since(s))
				mine = append(mine, t)
			}
			mu.Lock()
			enq4 = append(enq4, d...)
			last = append(last, mine...)
			mu.Unlock()
		}()
	}
	wg.Wait()
	for _, t := range last {
		<-t.Done
		m.Collect(t.ID)
	}
	el = time.Since(start)
	fmt.Printf("enqueue, 4 producers: %s; throughput %.0f per s\n", enq4, float64(N)/el.Seconds())

	// Round trip on an idle queue: wait, poll, done event.
	var wait, poll, event dist
	for k := 0; k < 3000; k++ {
		t := &Ticket{Kind: short, In: msg}
		s := time.Now()
		m.Submit(t)
		<-t.Done
		wait = append(wait, time.Since(s))
		m.Collect(t.ID)
	}
	for k := 0; k < 3000; k++ {
		t := &Ticket{Kind: short, In: msg}
		s := time.Now()
		id := m.Submit(t)
		for m.Poll(id) != 2 {
			runtime.Gosched()
		}
		poll = append(poll, time.Since(s))
		m.Collect(id)
	}
	ev := make(chan time.Duration, 1)
	for k := 0; k < 3000; k++ {
		t := &Ticket{Kind: short, In: msg}
		t.OnDone = func(t *Ticket) { ev <- t.Ended.Sub(t.Sent) }
		m.Submit(t)
		event = append(event, <-ev)
		m.Collect(t.ID)
	}
	fmt.Println("idle round trip, caller waits:   ", wait)
	fmt.Println("idle round trip, caller polls:   ", poll)
	fmt.Println("idle round trip, done event:     ", event)
	fmt.Println()
}

// ---- Short messages while a long job runs: designs 1, 2 and 3 ----

// probe starts the long job on lm, then sends a short message to sm every 20 ms until the job is done.
// It gives the latencies of the shorts and the wall time of the long job.
func probe(lm, sm *Module, msg []byte, rounds uint64) (dist, time.Duration, int) {
	lt := &Ticket{Kind: long, Rounds: rounds}
	lm.Submit(lt)
	time.Sleep(5 * time.Millisecond)
	var d dist
	var ts []*Ticket
	tick := time.NewTicker(20 * time.Millisecond)
	defer tick.Stop()
loop:
	for {
		select {
		case <-lt.Done:
			break loop
		case <-tick.C:
			t := &Ticket{Kind: short, In: msg}
			sm.Submit(t)
			ts = append(ts, t)
		}
	}
	for _, t := range ts {
		<-t.Done
		d = append(d, t.Ended.Sub(t.Sent))
	}
	return d, lt.Ended.Sub(lt.Sent), lt.Slices
}

func benchDuring(x *rt, msg []byte, rounds, rpm uint64) {
	fmt.Println("== Short messages (one each 20 ms) while a long job runs in the same module ==")
	in := x.inst(ctx, "d")
	defer in.m.Close(ctx)
	m := NewModule(in, 0)
	d, job, _ := probe(m, m, msg, rounds)
	m.Close()
	fmt.Printf("design 1, whole job in one call: short %s; job %s\n", d, us(job))
	base := job
	for _, sl := range []time.Duration{time.Millisecond, 5 * time.Millisecond, 20 * time.Millisecond, 100 * time.Millisecond} {
		in := x.inst(ctx, "d"+sl.String())
		m := NewModule(in, rpm*uint64(sl.Milliseconds()))
		d, job, n := probe(m, m, msg, rounds)
		m.Close()
		in.m.Close(ctx)
		fmt.Printf("design 2, slice %s: short %s; job %s (+%.1f%%, %d slices)\n", sl, d, us(job),
			100*(float64(job)/float64(base)-1), n)
	}
	// The cost of one slice boundary: many tiny slices.
	in2 := x.inst(ctx, "tiny")
	m2 := NewModule(in2, 1000)
	t := &Ticket{Kind: long, Rounds: 2_000_000}
	m2.Submit(t)
	<-t.Done
	m2.Close()
	in2.m.Close(ctx)
	el := t.Ended.Sub(t.Sent)
	ideal := time.Duration(float64(2_000_000) / float64(rpm) * float64(time.Millisecond))
	fmt.Printf("design 2, cost per slice (queue round and two calls): %s\n",
		us((el-ideal)/time.Duration(t.Slices)))
	fmt.Println()
}

// ---- Design 3: a second instance for slow work ----

func benchWorker(x *rt, msg []byte, rounds uint64) {
	fmt.Println("== Design 3: a worker instance of the same module for the long job ==")
	main := x.inst(ctx, "main")
	defer main.m.Close(ctx)
	runtime.GC()
	s0, h0 := sys(), heap()
	st := time.Now()
	worker := x.inst(ctx, "worker")
	start := time.Since(st)
	s1, h1 := sys(), heap()
	defer worker.m.Close(ctx)
	mm, wm := NewModule(main, 0), NewModule(worker, 0)
	d, job, _ := probe(wm, mm, msg, rounds)
	mm.Close()
	wm.Close()
	fmt.Printf("short on main while the job runs on the worker: %s; job %s\n", d, us(job))
	fmt.Printf("worker start %s; Go heap +%d MB, process Sys +%d MB; linear memory main %d MB, worker %d MB\n",
		us(start), (h1-h0)>>20, (s1-s0)>>20, main.m.Memory().Size()>>20, worker.m.Memory().Size()>>20)
	a, _ := main.call(ctx, "seen")
	b, _ := worker.call(ctx, "seen")
	fmt.Printf("state: main handled %d messages, the worker sees %d: two instances, two copies of the state\n", a, b)
	fmt.Println()
}

// ---- Probe 4: goroutines inside a wasip1 reactor ----

func probeGoroutines(x *rt) {
	fmt.Println("== Probe 4: goroutines inside the wasip1 reactor ==")
	try := func(what string, f func(i *inst) string) {
		i := x.inst(ctx, "g")
		defer i.m.Close(ctx)
		fmt.Printf("%-62s %s\n", what+":", f(i))
	}
	try("spawn a busy goroutine, wait 50 ms in the host, read count", func(i *inst) string {
		i.call(ctx, "spawn")
		a, _ := i.call(ctx, "bg")
		time.Sleep(50 * time.Millisecond)
		b, _ := i.call(ctx, "bg")
		return fmt.Sprintf("count %d then %d", a, b)
	})
	try("same, then 1000 calls of an empty export", func(i *inst) string {
		i.call(ctx, "spawn")
		for k := 0; k < 1000; k++ {
			i.call(ctx, "noop")
		}
		b, _ := i.call(ctx, "bg")
		return fmt.Sprintf("count %d", b)
	})
	try("same, then one export that yields 1000 times", func(i *inst) string {
		i.call(ctx, "spawn")
		i.call(ctx, "yield", 1000)
		b, _ := i.call(ctx, "bg")
		return fmt.Sprintf("count %d", b)
	})
	try("sleeping goroutine (1 ms ticks), host waits 100 ms", func(i *inst) string {
		i.call(ctx, "spawn_sleeper")
		time.Sleep(100 * time.Millisecond)
		b, err := i.call(ctx, "bg")
		return fmt.Sprintf("count %d, err %v", b, err)
	})
	try("sleeping goroutine, export yields 100 times", func(i *inst) string {
		i.call(ctx, "spawn_sleeper")
		time.Sleep(20 * time.Millisecond)
		_, err := i.call(ctx, "yield", 100)
		b, _ := i.call(ctx, "bg")
		return fmt.Sprintf("count %d, err %v", b, err)
	})
	try("sleeping goroutine, export sleeps 20 ms", func(i *inst) string {
		i.call(ctx, "spawn_sleeper")
		_, err := i.call(ctx, "sleep", 20)
		b, _ := i.call(ctx, "bg")
		return fmt.Sprintf("count %d, err %v", b, err)
	})
	try("export waits on a channel that nobody fills", func(i *inst) string {
		_, err := i.call(ctx, "deadlock")
		_, err2 := i.call(ctx, "noop")
		return fmt.Sprintf("err %v; next call err %v", short1(err), short1(err2))
	})
	try("export waits on a channel that a goroutine fills", func(i *inst) string {
		s := time.Now()
		r, err := i.call(ctx, "chanwait")
		return fmt.Sprintf("result %d, err %v, %s", r, err, us(time.Since(s)))
	})
	try("export calls time.Sleep(10 ms)", func(i *inst) string {
		s := time.Now()
		_, err := i.call(ctx, "sleep", 10)
		_, err2 := i.call(ctx, "noop")
		return fmt.Sprintf("err %v, %s; next call err %v", err, us(time.Since(s)), err2)
	})
	try("export splits 400M rounds over 1 and 4 goroutines", func(i *inst) string {
		s := time.Now()
		i.call(ctx, "parallel", 1, 400_000_000)
		one := time.Since(s)
		s = time.Now()
		_, err := i.call(ctx, "parallel", 4, 400_000_000)
		return fmt.Sprintf("1: %s, 4: %s, err %v", us(one), us(time.Since(s)), err)
	})
	fmt.Println()
}

func short1(err error) string {
	if err == nil {
		return "<nil>"
	}
	s := strings.ReplaceAll(err.Error(), "\n", " ")
	if len(s) > 60 {
		s = s[:60] + "..."
	}
	return s
}
