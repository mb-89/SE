package route

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"runtime/debug"
	"sync"
	"time"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
)

// Call is one command as its caller gave it.
type Call struct {
	Words    []string
	Dir      string
	Env      map[string]string
	Terminal bool // In is the terminal of a person
	In       io.Reader
	Out, Err io.Writer
	// Program runs a program in the caller's terminal and gives its exit code.
	Program func(name string, args []string, dir string) (int, error)
	// Cut closes when the caller ended the command or is gone.
	Cut <-chan struct{}
}

// Runs are the commands that run in this process.
type Runs struct {
	Clock sio.Clock
	// Do runs a command and gives its exit code.
	Do func(c Call) int
	// Stays says whether a command runs until its caller leaves, and can start again: no new version of SE waits for it.
	Stays func(words []string) bool

	mu     sync.Mutex
	jobs   map[string]*job
	closed time.Time // a new version of SE comes: until then no command starts here
}

// restFor is how long no command starts after May said yes: the hub ends in that time.
const restFor = 5 * time.Second

// May says whether SE may end now: no command runs that would end with it. After a yes no command starts for a moment.
func (r *Runs) May() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, j := range r.jobs {
		if !j.stays {
			return false
		}
	}
	r.closed = r.Clock.Now().Add(restFor)
	return true
}

// Serve answers shell/run on the port p until its stop, which ends the commands that still run.
func (r *Runs) Serve(p sio.HubPort) (stop func(), err error) {
	mine := map[string]bool{} // the jobs that came through p
	var mu sync.Mutex
	end, err := p.Answer(Name, func(m msg.Message) ([]msg.Message, error) {
		q, ok := m.(*msg.Request)
		if !ok {
			return nil, msg.Refuse(errid.MsgType, Name+" got a "+msg.NameOf(m), "a request", "send a request on "+Name)
		}
		id, _ := q.Args["run"].(string)
		if id == "" {
			j := r.start(q.Args)
			if j == nil { // the caller asks the next hub
				return nil, msg.Refuse(errid.HubLeaves, "the hub leaves its place to a new one", "the new hub answers in a moment", "run the command again")
			}
			mu.Lock()
			mine[j.id] = true
			mu.Unlock()
			return []msg.Message{r.step(j)}, nil
		}
		r.mu.Lock()
		j := r.jobs[id]
		r.mu.Unlock()
		if j == nil {
			return nil, msg.Refuse(errid.CliRunGone, "no command "+id+" runs here", "a command of SE runs until it ends",
				"look what the command did, then run it again")
		}
		if j.take(q.Args) {
			return []msg.Message{&msg.Run{Run: id}}, nil // the steps come to the ask that waits for them
		}
		return []msg.Message{r.step(j)}, nil
	})
	if err != nil {
		return nil, err
	}
	return func() {
		end()
		r.mu.Lock()
		defer r.mu.Unlock()
		for id := range mine {
			if j := r.jobs[id]; j != nil {
				j.cut()
			}
		}
	}, nil
}

// job is one command that runs.
type job struct {
	id    string
	stays bool
	clock sio.Clock
	gone  chan struct{} // closed when the caller ended the command or left
	ends  sync.Once

	mu       sync.Mutex
	out, err []byte // written since the last step
	news     chan struct{}
	room     chan struct{} // closed when a step took what was written
	asks     *msg.Run      // what the command needs and the caller does not know yet
	input    []byte
	noMore   bool
	came     chan struct{} // closed when input came
	exits    chan ended
	done     bool
	exit     int
	waiting  int       // the steps that wait
	heard    chan bool // a step came or ended
}

type ended struct {
	code int
	err  error
}

// start runs the command of args in a goroutine of its own. nil: SE ends in this moment.
func (r *Runs) start(args map[string]any) *job {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	j := &job{id: hex.EncodeToString(b), clock: r.Clock, gone: make(chan struct{}), news: make(chan struct{}), room: make(chan struct{}),
		came: make(chan struct{}), exits: make(chan ended, 1), heard: make(chan bool, 1)}
	c := Call{Env: map[string]string{}, In: reader{j}, Out: writer{j, &j.out}, Err: writer{j, &j.err}, Program: j.program, Cut: j.gone}
	words, _ := args["words"].([]any)
	for _, w := range words {
		c.Words = append(c.Words, fmt.Sprint(w))
	}
	c.Dir, _ = args["dir"].(string)
	env, _ := args["env"].(map[string]any)
	for k, v := range env {
		c.Env[k] = fmt.Sprint(v)
	}
	c.Terminal, _ = args["terminal"].(bool)
	r.mu.Lock()
	if r.Clock.Now().Before(r.closed) {
		r.mu.Unlock()
		return nil
	}
	j.stays = r.Stays != nil && r.Stays(c.Words)
	if r.jobs == nil {
		r.jobs = map[string]*job{}
	}
	r.jobs[j.id] = j
	r.mu.Unlock()
	go func() {
		code := 1
		defer func() { // a command that breaks ends alone: the parts of the modules run in this process too
			if p := recover(); p != nil {
				fmt.Fprintf(c.Err, "se: panic: %v\n%s", p, debug.Stack())
			}
			j.mu.Lock()
			j.done, j.exit = true, code
			j.wake()
			j.mu.Unlock()
		}()
		code = r.Do(c)
	}()
	go j.watch()
	return j
}

// step gives the next step of j, once there is one or after Hold.
func (r *Runs) step(j *job) *msg.Run {
	s := j.next()
	if s.Done {
		j.cut() // nothing watches it any more
		r.mu.Lock()
		delete(r.jobs, j.id)
		r.mu.Unlock()
	}
	return s
}

// wake says that there is something for a step (j.mu held).
func (j *job) wake() { close(j.news); j.news = make(chan struct{}) }

// cut ends the command: its programs end, and its reads and writes give an error.
func (j *job) cut() { j.ends.Do(func() { close(j.gone) }) }

// watch ends the command when nobody asks for its steps any more.
func (j *job) watch() {
	for {
		select {
		case <-j.gone:
			return
		case <-j.heard:
		case <-j.clock.After(away):
			j.mu.Lock()
			alone := j.waiting == 0
			j.mu.Unlock()
			if alone {
				j.cut()
				return
			}
		}
	}
}

func (j *job) hear() {
	select {
	case j.heard <- true:
	default:
	}
}

// next waits for something to say, at most Hold, and gives it.
func (j *job) next() *msg.Run {
	j.mu.Lock()
	j.waiting++
	defer func() { j.waiting--; j.mu.Unlock(); j.hear() }()
	late := j.clock.After(Hold)
	for len(j.out)+len(j.err) == 0 && j.asks == nil && !j.done {
		news := j.news
		j.mu.Unlock()
		over := false
		select {
		case <-news:
		case <-j.gone:
			over = true
		case <-late:
			over = true
		}
		j.mu.Lock()
		if over {
			break
		}
	}
	s := &msg.Run{Run: j.id, Out: pack(j.out), Err: pack(j.err)}
	j.out, j.err = nil, nil
	close(j.room)
	j.room = make(chan struct{})
	select {
	case <-j.gone: // its end is not waited for: the caller wants its prompt back
		if !j.done {
			j.done, j.exit = true, Cut
		}
	default:
	}
	if j.asks != nil && !j.done {
		s.Needs, s.Program, s.Words, s.Dir = j.asks.Needs, j.asks.Program, j.asks.Words, j.asks.Dir
		j.asks = nil
	}
	s.Done = j.done
	if s.Done {
		s.Exit = j.exit
	}
	return s
}

// take takes what the caller brings; false: it brings nothing, and asks for the next step.
func (j *job) take(args map[string]any) bool {
	brings := false
	if s, ok := args["input"].(string); ok {
		brings = true
		j.mu.Lock()
		j.input = append(j.input, unpack(s)...)
		j.noMore = j.noMore || args["end"] == true
		close(j.came)
		j.came = make(chan struct{})
		j.mu.Unlock()
	}
	if code, ok := number(args["exit"]); ok {
		brings = true
		e := ended{code: code}
		if f, _ := args["fault"].(string); f != "" {
			e.err = errors.New(f)
		}
		select {
		case j.exits <- e:
		default: // nobody waits for it
		}
	}
	if args["stop"] == true {
		brings = true
		j.cut()
	}
	return brings
}

func number(v any) (int, bool) {
	switch n := v.(type) {
	case float64:
		return int(n), true
	case int:
		return n, true
	}
	return 0, false
}

// errCut is what a command gets that writes or runs a program for a caller who is gone.
var errCut = errors.New("the caller ended the command")

// program asks the caller to run a program in its terminal.
func (j *job) program(name string, args []string, dir string) (int, error) {
	j.mu.Lock()
	j.asks = &msg.Run{Needs: needsProgram, Program: name, Words: args, Dir: dir}
	j.wake()
	j.mu.Unlock()
	select {
	case e := <-j.exits:
		return e.code, e.err
	case <-j.gone:
		return Cut, errCut
	}
}

// reader is the standard input of the caller. It asks for more only when the command reads.
type reader struct{ j *job }

func (r reader) Read(b []byte) (int, error) {
	j := r.j
	j.mu.Lock()
	defer j.mu.Unlock()
	for asked := false; len(j.input) == 0; {
		if j.noMore {
			return 0, io.EOF
		}
		if !asked {
			asked, j.asks = true, &msg.Run{Needs: needsInput}
			j.wake()
		}
		came := j.came
		j.mu.Unlock()
		select {
		case <-came:
			asked = false
		case <-j.gone:
			j.mu.Lock()
			return 0, io.EOF
		}
		j.mu.Lock()
	}
	n := copy(b, j.input)
	j.input = j.input[n:]
	return n, nil
}

// writer is a stream to the caller.
type writer struct {
	j  *job
	to *[]byte
}

func (w writer) Write(b []byte) (int, error) {
	j := w.j
	for rest := b; len(rest) > 0; {
		j.mu.Lock()
		n := min(len(rest), piece-len(*w.to))
		if n > 0 {
			*w.to = append(*w.to, rest[:n]...)
			rest = rest[n:]
			j.wake()
		}
		room := j.room
		j.mu.Unlock()
		if len(rest) == 0 {
			break
		}
		select {
		case <-room:
		case <-j.gone:
			return len(b) - len(rest), errCut
		}
	}
	return len(b), nil
}
