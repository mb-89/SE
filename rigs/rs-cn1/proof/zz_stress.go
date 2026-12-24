package hub

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"sort"
	"sync"
	"sync/atomic"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/module"
	"se/internal/msg"
)

// Stress runs many clients against hubs that crash, and hosts and modules that crash.
func Stress(store string, dur time.Duration) {
	c := clock.Real{}
	m := NewLocal(c, store)
	procs := NewFakeProcs(m)
	m.Procs = procs
	m.Record = "/se/modules/" + RecordFile
	rec := Record{Components: []Component{{Name: "echo", Version: "1.0.0+aaaaaaaa", Program: "/e", Hub: true, Names: []string{"echo/ask"}, Enabled: true},
		{Name: "twin", Version: "1.0.0+bbbbbbbb", Program: "/t", Hub: true, Names: []string{"twin/ask"}, Enabled: true}}}
	if err := m.Disk("/se/modules", nil).Seed(RecordFile, mustJSON(rec)); err != nil {
		panic(err)
	}
	if err := m.Disk("/own", nil).Seed(RecordFile, mustJSON(Record{Components: []Component{{Name: "echo", Version: "1.0.0+cccccccc", Program: "/e", Hub: true, Names: []string{"echo/ask"}, Enabled: true}}})); err != nil {
		panic(err)
	}
	run := func(names ...string) FakeProgram {
		return func(p *FakeProc) int {
			return module.Run(p.Sys(), names, func(ws, name string, ask []byte) []byte { return mustJSON(msg.Reply{Answer: p.Pid}) })
		}
	}
	procs.Program("/e", run("echo/ask"))
	procs.Program("/t", run("twin/ask"))
	var mu sync.Mutex
	H := map[string]int{}
	note := func(op string, err error) {
		mu.Lock()
		defer mu.Unlock()
		s := "ok"
		if err != nil {
			s = err.Error()
			if len(s) > 110 {
				s = s[:110]
			}
		}
		H[op+": "+s]++
	}
	var end atomic.Bool
	probe := func(h module.Host) (func(), error) {
		h.Each(func(top string, hb sio.Hub) func() {
			cl, _ := hb.Port("clock")
			vc, _ := hb.Port("vc")
			ag, _ := hb.Port("sentinel")
			stopW, _ := ag.Watch(clock.Name, func(v sio.Value) {})
			stopA, err := vc.Answer("ids/take", func(msg.Message) ([]msg.Message, error) {
				time.Sleep(time.Millisecond)
				return []msg.Message{&msg.Answer{Lines: []string{"REQ-1"}}}, nil
			})
			note("part answers", err)
			done := make(chan struct{})
			go func() {
				for i := 0; ; i++ {
					select {
					case <-done:
						return
					case <-time.After(5 * time.Millisecond):
						_ = cl.Write(clock.Name, clock.Message(time.Unix(int64(i)*60, 0)))
						_ = ag.Change(findingsSetX, []string{"a.md"}, func(now []msg.Message) ([]msg.Message, error) { return nil, nil })
					}
				}
			}()
			var once sync.Once
			return func() {
				once.Do(func() { close(done) })
				if stopW != nil {
					stopW()
				}
				if stopA != nil {
					stopA()
				}
			}
		})
		return func() {}, nil
	}
	parts := map[string]module.Part{"probe": probe, "clock": probe0, "vc": probe0, "sentinel": probe0, "agent": probe0}
	m.ModuleHost = []string{"/host", "modules", "probe", "clock", "vc", "sentinel", "agent"}
	procs.Program("/host", func(p *FakeProc) int { return module.RunHost(p.Sys(), parts, p.Args[1:], func([]byte) {}) })
	k, err := Embedded()
	if err != nil {
		panic(err)
	}
	var wg sync.WaitGroup
	for i := range 9 {
		wg.Go(func() {
			top := fmt.Sprintf("/work/p%d", i%3)
			ws := Workspace(top)
			for !end.Load() {
				b, err := open(m, c, ws, top, k, Options{Wait: 2 * time.Second})
				note("open", err)
				if err != nil {
					continue
				}
				cl := NewClaims(b.conn, fmt.Sprint(i), time.Second)
				stopC, err := cl.Watch("r", func(int) {})
				note("claims watch", err)
				p, _ := b.Port("agent")
				s, _ := b.Port("sentinel")
				var seen atomic.Int64
				stopW, werr := s.Watch(clock.Name, func(sio.Value) { seen.Add(1) })
				note("watch", werr)
				for n := 0; n < 40 && !end.Load(); n++ {
					_, err := p.Call("ids/take", &msg.Request{Kind: "ids/take", Args: map[string]any{"prefix": "REQ"}, Actor: "agent", Session: "s-1"})
					note("call", err)
					_, err = s.Read(clock.Name)
					note("read", err)
					_, err = cl.Claim("r")
					note("claim", err)
					_, err = cl.Release("r")
					note("release", err)
					sub, _ := Subject(ws, []string{"echo/ask", "twin/ask"}[n%2])
					raw, err := b.conn.Request(sub, []byte(`"x"`), 2*time.Second)
					var r msg.Reply
					_ = json.Unmarshal(raw, &r)
					if err == nil && r.Refused != nil {
						err = r.Refused
					}
					note("echo", err)
					_ = b.ChildEnv()
				}
				if stopW != nil {
					stopW()
				}
				if stopC != nil {
					stopC()
				}
				b.Close()
			}
		})
	}
	wg.Go(func() { // a workspace that changes between its own builds and none
		for i := 0; !end.Load(); i++ {
			conn, _, err := StartModules(m, c, "ws-own", []string{"", "/own"}[i%2])
			note("own", err)
			if err == nil {
				sub, _ := Subject("ws-own", "echo/ask")
				_, _ = conn.Request(sub, []byte(`"x"`), time.Second)
				conn.Close()
			}
		}
	})
	wg.Go(func() {
		for !end.Load() {
			time.Sleep(300 * time.Millisecond)
			_, up := m.running()
			if up != nil {
				if conn, err := m.into(accountOf(Workspace("/work/p0"))); err == nil {
					conn.Close()
				}
			}
			if rand.Intn(45) == 0 {
				m.Kill()
			}
			switch rand.Intn(8) {
			case 0, 1:
				if p := procs.Last("/host"); p != nil {
					p.Crash(2, "host crash")
				}
			case 2, 3:
				if p := procs.Last("/e"); p != nil {
					p.Crash(2, "crash")
				}
			case 4:
				if p := procs.Last("/t"); p != nil {
					p.Kill()
				}
			case 5+100:
				m.Kill()
			}
		}
	})
	time.Sleep(dur)
	end.Store(true)
	gone := make(chan struct{})
	go func() { wg.Wait(); m.Close(); close(gone) }()
	select {
	case <-gone:
	case <-time.After(60 * time.Second):
		panic("HANG: the clients or the hub do not come back")
	}
	var ks []string
	for k := range H {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	for _, k := range ks {
		fmt.Println(H[k], k)
	}
	fmt.Println("hubs", m.Spawns(), "procs", procs.Started(""), "live", procs.Live(""))
}

const findingsSetX = "findings/sentinel"

func probe0(h module.Host) (func(), error) { return func() {}, nil }
