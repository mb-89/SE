package main

import (
	"context"
	"sync"
	"sync/atomic"
	"time"
)

type kind int

const (
	short kind = iota // a 1 KB message
	long              // a long CPU job of Rounds rounds
)

// Ticket is what a caller gets at once. The caller can wait on Done, poll State, or set OnDone (the "done" event).
type Ticket struct {
	ID     uint64
	Kind   kind
	In     []byte
	Rounds uint64
	OnDone func(*Ticket) // runs on the feeder goroutine: it must not block

	Done    chan struct{}
	state   atomic.Int32 // 0 queued, 1 running, 2 done
	Out     []byte
	Result  uint64
	Err     error
	Sent    time.Time
	Ended   time.Time
	Slices  int
	started bool
}

func (t *Ticket) State() int32 { return t.state.Load() }

// Module is the host side of one instance: a FIFO of tickets and one feeder goroutine.
// Slice is the rounds per call of a long job: 0 runs the whole job in one call (design 1); more than 0 runs it in
// slices and puts the job back at the tail of the queue after each slice (design 2, the continue envelope).
type Module struct {
	in    *inst
	Slice uint64

	mu      sync.Mutex
	cond    *sync.Cond
	q       []*Ticket
	head    int
	tickets map[uint64]*Ticket // for poll
	next    atomic.Uint64
	stop    bool

	Busy time.Duration // profile: time inside the instance
	Max  int           // profile: the longest queue seen
}

func NewModule(in *inst, slice uint64) *Module {
	m := &Module{in: in, Slice: slice, tickets: map[uint64]*Ticket{}}
	m.cond = sync.NewCond(&m.mu)
	go m.feed()
	return m
}

// Submit queues t and gives its ticket number at once. It copies nothing: the caller hands the bytes over.
func (m *Module) Submit(t *Ticket) uint64 {
	t.ID = m.next.Add(1)
	t.Done = make(chan struct{})
	t.Sent = time.Now()
	m.mu.Lock()
	m.q = append(m.q, t)
	m.tickets[t.ID] = t
	if n := len(m.q) - m.head; n > m.Max {
		m.Max = n
	}
	m.mu.Unlock()
	m.cond.Signal()
	return t.ID
}

// Poll gives the state of ticket id: 0 queued, 1 running, 2 done, -1 unknown (done and collected).
func (m *Module) Poll(id uint64) int32 {
	m.mu.Lock()
	t := m.tickets[id]
	m.mu.Unlock()
	if t == nil {
		return -1
	}
	return t.State()
}

// Collect forgets a done ticket.
func (m *Module) Collect(id uint64) {
	m.mu.Lock()
	delete(m.tickets, id)
	m.mu.Unlock()
}

func (m *Module) Close() {
	m.mu.Lock()
	m.stop = true
	m.mu.Unlock()
	m.cond.Broadcast()
}

func (m *Module) pop() *Ticket {
	m.mu.Lock()
	defer m.mu.Unlock()
	for m.head == len(m.q) && !m.stop {
		m.cond.Wait()
	}
	if m.stop {
		return nil
	}
	t := m.q[m.head]
	m.q[m.head] = nil
	m.head++
	if m.head > 1024 && m.head*2 > len(m.q) {
		m.q = append([]*Ticket(nil), m.q[m.head:]...)
		m.head = 0
	}
	return t
}

func (m *Module) requeue(t *Ticket) {
	m.mu.Lock()
	m.q = append(m.q, t)
	m.mu.Unlock()
}

func (m *Module) feed() {
	ctx := context.Background()
	for {
		t := m.pop()
		if t == nil {
			return
		}
		t.state.Store(1)
		s := time.Now()
		done := true
		switch t.Kind {
		case short:
			t.Out, t.Err = m.in.handle(ctx, t.In)
		case long:
			if m.Slice == 0 {
				t.Result, t.Err = m.in.call(ctx, "job_all", t.Rounds)
				t.Slices = 1
			} else {
				if !t.started {
					m.in.call(ctx, "job_start", t.Rounds)
					t.started = true
				}
				var r uint64
				r, t.Err = m.in.call(ctx, "job_step", m.Slice)
				t.Slices++
				done = r == 1 || t.Err != nil
				if done {
					t.Result, _ = m.in.call(ctx, "job_result")
				}
			}
		}
		m.Busy += time.Since(s)
		if !done {
			m.requeue(t) // the continue envelope: back to the tail, so queued messages go first
			continue
		}
		t.Ended = time.Now()
		t.state.Store(2)
		close(t.Done)
		if t.OnDone != nil {
			t.OnDone(t)
		}
	}
}
