package hub

// The modules as micro services (HUB1.6, DEC-U57). A module that answers is one micro service of NATS on the hub's
// connection to the workspace, and each request that it answers is an endpoint. Any client of NATS lists them with
// $SRV.INFO and $SRV.STATS. One module answers a name: the resolver checks the wiring before anything starts, and the
// server lets no client hear a request (auth.Check). So an answer looks nothing up.

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/micro"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
)

// Requests is every request of every workspace (Subject): in the account of a workspace only the hub hears it (MOD1 D15).
const Requests = "se.*.>"

// ServicesName is the request that lists the services of a workspace.
const ServicesName = "hub/services"

// The kinds of Conn.Services: what a service is, and what it did.
const (
	servicesInfo  = "INFO"
	servicesStats = "STATS"
)

// gatherMost is how long Services and Stats wait for a service of the plan that does not answer (M9).
const gatherMost = 200 * time.Millisecond

// answerers is the queue group of the responders: the hub gives each request to one member.
const answerers = "se"

// errNotHeard is the error of AddService when the server does not let the connection hear the subject.
var errNotHeard = errors.New("the hub does not let this connection hear the subject")

// Endpoint is a request that a service answers: the module, the standard name and its subject.
type Endpoint struct {
	Service, Name, Subject string
	Version                string // of the module's program
	Protocol               string // the hash of the contracts that the module was built with; "": not known
	Each                   bool   // each ask runs in a goroutine of its own
	Counts                 *Counts
}

// metadata is what the service of e says of itself besides its name and version (M3).
func (e Endpoint) metadata() map[string]string {
	m := map[string]string{"instance": e.Service}
	if e.Protocol != "" {
		m["protocol"] = e.Protocol
	}
	return m
}

// Counts are the asks that a responder answered. SE counts them itself: an ask of one of the hub's own parts takes no
// way over the server, which would not count it.
type Counts struct {
	mu sync.Mutex
	n  askCounts
}

// askCounts is what $SRV.STATS says of an endpoint, as the data of SE.
type askCounts struct {
	Asks    int           `json:"asks"`
	Refused int           `json:"refused"`
	Open    int           `json:"open,omitempty"` // taken and not answered yet, as when the module hangs
	Took    time.Duration `json:"took_ns"`
	Stopped bool          `json:"stopped,omitempty"` // its responder stopped: nobody answers it
}

// ask gives the reply of answer, and counts the ask: as open until the reply is there, by the clock.
func (c *Counts) ask(clock sio.Clock, answer func() []byte) []byte {
	c.mu.Lock()
	c.n.Open++
	c.mu.Unlock()
	begin := clock.Now()
	reply := answer()
	c.add(clock.Now().Sub(begin), isRefusal(reply))
	return reply
}

// add counts one ask that was open.
func (c *Counts) add(took time.Duration, refused bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.n.Open--
	c.n.Asks++
	c.n.Took += took
	if refused {
		c.n.Refused++
	}
}

// now gives the counts; none for nil.
func (c *Counts) now(stopped bool) askCounts {
	if c == nil {
		return askCounts{Stopped: stopped}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	n := c.n
	n.Stopped = stopped
	return n
}

// services are the micro services of one NATS connection, by module.
type services struct {
	mu sync.Mutex
	of map[string]*service
}

type service struct {
	srv  micro.Service
	ends map[string]*endpoint // by the subject
	ids  sync.Map             // the same by the name in micro, which reads it at any time
}

// endpoint is an endpoint with its responder. Micro takes no single endpoint away. So one whose responder stopped stays,
// and says as the server does that nobody answers.
type endpoint struct {
	Endpoint
	on   atomic.Pointer[responder]
	send func(*nats.Msg) error // over the connection, for an answer that comes after Handle returned
}

// responder answers the asks of an endpoint until it is stopped.
type responder struct {
	fn      func([]byte) []byte
	stopped chan struct{}
}

// add makes fn the responder of e until stop. It waits for one flush: the server's word on the subscription (M11).
func (s *services) add(nc *nats.Conn, e Endpoint, fn func([]byte) []byte) (stop func(), err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, fresh := s.of[e.Service], false
	if v == nil {
		fresh = true
		v = &service{ends: map[string]*endpoint{}}
		// Micro stops a whole service when one of its subscriptions loses a message to a slow responder. The connection's
		// own handler stays, so only the message is lost and the service answers on.
		own := nc.ErrorHandler()
		v.srv, err = micro.AddService(nc, micro.Config{Name: e.Service, Version: semantic(e.Version), Metadata: e.metadata(),
			Description: "a module of SE", QueueGroup: answerers, StatsHandler: v.counted})
		nc.SetErrorHandler(own)
		if err != nil {
			return nil, err
		}
	}
	end := v.ends[e.Subject]
	if end == nil {
		end = &endpoint{Endpoint: e, send: nc.PublishMsg}
		id := strings.ReplaceAll(e.Name, "/", "-")
		v.ids.Store(id, end)
		err = v.srv.AddEndpoint(id, end, micro.WithEndpointSubject(e.Subject),
			micro.WithEndpointMetadata(map[string]string{"name": e.Name}))
		if err == nil {
			err = heard(nc, e.Subject)
		}
		if err != nil {
			if fresh {
				_ = v.srv.Stop()
			}
			return nil, err
		}
		v.ends[e.Subject] = end
	}
	if fresh {
		if s.of == nil {
			s.of = map[string]*service{}
		}
		s.of[e.Service] = v
	}
	mine := &responder{fn: fn, stopped: make(chan struct{})}
	end.on.Store(mine)
	return sync.OnceFunc(func() { end.on.CompareAndSwap(mine, nil); close(mine.stopped) }), nil
}

// heard waits for the server's word on the subscriptions sent until now, and gives errNotHeard when it refused the one on
// subject. The server says that before it answers the flush.
func heard(nc *nats.Conn, subject string) error {
	if err := nc.Flush(); err != nil {
		return err
	}
	if err := nc.LastError(); errors.Is(err, nats.ErrPermissionViolation) && strings.Contains(err.Error(), `"`+subject+`"`) {
		return errNotHeard
	}
	return nil
}

// counted gives what SE counted of an endpoint.
func (v *service) counted(e *micro.Endpoint) any {
	if end, ok := v.ids.Load(e.Name); ok {
		end := end.(*endpoint)
		return end.Counts.now(end.on.Load() == nil)
	}
	return nil
}

// The refusal as the header of micro says it: any client of NATS sees it (M7).
const (
	refusalCode = "refused"
	refusalText = "the module refused the request"
)

// Handle answers a request. The asks come one after the other, but one that the responder still has when it is stopped
// does not hold those of the next responder.
func (e *endpoint) Handle(r micro.Request) {
	on := e.on.Load()
	if on == nil {
		_ = r.Respond(nil, micro.WithHeaders(micro.Headers{"Status": {"503"}})) // the client reads it as no responders
		return
	}
	to, data := r.Reply(), r.Data()
	if e.Each {
		go func() { e.late(to, on.fn(data)) }()
		return
	}
	reply := make(chan []byte, 1)
	go func() { reply <- on.fn(data) }()
	select {
	case b := <-reply:
		switch {
		case b == nil:
		case isRefusal(b):
			_ = r.Error(refusalCode, refusalText, b)
		default:
			_ = r.Respond(b)
		}
	case <-on.stopped:
		go func() { e.late(to, <-reply) }()
	}
}

// late sends the reply b to the subject to after Handle returned. Micro then reads its request, so this leaves it alone.
func (e *endpoint) late(to string, b []byte) {
	if b == nil {
		return
	}
	m := &nats.Msg{Subject: to, Data: b}
	if isRefusal(b) {
		m.Header = nats.Header{micro.ErrorCodeHeader: {refusalCode}, micro.ErrorHeader: {refusalText}}
	}
	_ = e.send(m)
}

// isRefusal says whether the reply b is a refusal (refusedReply).
func isRefusal(b []byte) bool { return strings.HasPrefix(string(b[:min(len(b), 11)]), `{"refused":`) }

// semverForm is a version that micro takes: SE's own, a build of a developer, or a module's with its hash.
var semverForm = regexp.MustCompile(`^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(-[A-Za-z][0-9A-Za-z-]*)?(\+[0-9A-Za-z-]+)?$`)

// semantic gives version as micro takes it; one that is not known is 0.0.0.
func semantic(version string) string {
	if semverForm.MatchString(version) {
		return version
	}
	return "0.0.0"
}

// Service is a module that answers, as it says itself.
type Service struct {
	Name, Version, Protocol, Instance string
	Endpoints                         []string // the standard names of its requests
}

// EndpointStats is what a module did for one request since the hub started.
type EndpointStats struct {
	Service, Endpoint string
	Requests, Errors  int
	Open              int // taken and not answered yet, as when the module hangs
	Total, Average    time.Duration
	Stopped           bool // its responder stopped: nobody answers it
}

// Services gives each module that answers in the workspace, by name. A module that was built for other contracts than
// this bus is a refusal (M5).
func (b *Bus) Services() ([]Service, error) {
	var out []Service
	err := b.gather(servicesInfo, func(data []byte) (string, error) {
		var i micro.Info
		if err := json.Unmarshal(data, &i); err != nil {
			return "", err
		}
		s := Service{Name: i.Name, Version: i.Version, Protocol: i.Metadata["protocol"], Instance: i.Metadata["instance"]}
		for _, e := range i.Endpoints {
			s.Endpoints = append(s.Endpoints, b.nameOf(e.Subject))
		}
		slices.Sort(s.Endpoints)
		out = append(out, s)
		return i.Name, nil
	})
	if err != nil {
		return nil, err
	}
	slices.SortFunc(out, func(x, y Service) int { return strings.Compare(x.Name, y.Name) })
	for _, s := range out {
		if s.Protocol != "" && s.Protocol != b.checker.Hash() {
			return nil, refused(errid.HubModuleContracts, "module built for other contracts: "+s.Name+" "+s.Version,
				"every part of SE is built with the same contracts", "run RUNME setup install, which gives all parts one version")
		}
	}
	return out, nil
}

// Stats gives what each module did for each request, by module and name.
func (b *Bus) Stats() ([]EndpointStats, error) {
	var out []EndpointStats
	err := b.gather(servicesStats, func(data []byte) (string, error) {
		var s micro.Stats
		if err := json.Unmarshal(data, &s); err != nil {
			return "", err
		}
		for _, e := range s.Endpoints {
			n := askCounts{Asks: e.NumRequests, Refused: e.NumErrors, Took: e.ProcessingTime}
			if len(e.Data) > 0 {
				n = askCounts{}
				if err := json.Unmarshal(e.Data, &n); err != nil {
					return "", err
				}
			}
			out = append(out, EndpointStats{Service: s.Name, Endpoint: b.nameOf(e.Subject), Requests: n.Asks, Errors: n.Refused, Open: n.Open,
				Total: n.Took, Average: n.Took / time.Duration(max(n.Asks, 1)), Stopped: n.Stopped})
		}
		return s.Name, nil
	})
	slices.SortFunc(out, func(x, y EndpointStats) int {
		return strings.Compare(x.Service+" "+x.Endpoint, y.Service+" "+y.Endpoint)
	})
	return out, err
}

// nameOf gives the standard name of a request's subject in the workspace of b (Subject).
func (b *Bus) nameOf(subject string) string {
	return strings.Replace(strings.TrimPrefix(subject, "se."+b.workspace+"."), ".", "/", 1)
}

// planned gives the modules that answer a request in the resolver's plan, and the module programs of the workspace.
func (b *Bus) planned() map[string]bool {
	out := map[string]bool{}
	for name, n := range b.names {
		if l, ok := b.wiring.Lead(name); ok && n.Kind == msg.KindRequest {
			out[l.Instance] = true
		}
	}
	if b.o.Programs != nil {
		for _, name := range b.o.Programs() {
			out[name] = true
		}
	}
	return out
}

// gather asks every service of the workspace for kind and gives each answer to read, which gives the name of the
// service. It ends once every service of the plan answered, or after gatherMost (M9). It is on the way of no answer and
// no call.
func (b *Bus) gather(kind string, read func([]byte) (string, error)) error {
	var mu sync.Mutex
	var docs [][]byte
	came := make(chan struct{}, 1)
	most := b.clock.After(gatherMost)
	stop, err := b.conn.Services(kind, func(data []byte) {
		mu.Lock()
		docs = append(docs, slices.Clone(data))
		mu.Unlock()
		select {
		case came <- struct{}{}:
		default:
		}
	})
	if err != nil {
		return (&port{b: b, instance: ModuleName}).lost(err)
	}
	defer stop()
	missing := b.planned()
	for late := false; ; {
		mu.Lock()
		now := docs
		docs = nil
		mu.Unlock()
		for _, d := range now {
			name, err := read(d)
			if err != nil {
				return brokenReply("$SRV."+kind, err)
			}
			delete(missing, name)
		}
		if late || len(missing) == 0 {
			return nil
		}
		select {
		case <-came:
		case <-most:
			late = true
		}
	}
}

// ServeServices answers ServicesName on the bus b of a workspace.
func ServeServices(b *Bus) (stop func(), err error) {
	p, err := b.Port(ModuleName)
	if err != nil {
		return nil, err
	}
	return p.Answer(ServicesName, func(msg.Message) ([]msg.Message, error) {
		var stats []EndpointStats
		var statsErr error
		done := make(chan struct{})
		go func() { defer close(done); stats, statsErr = b.Stats() }() // beside the other: a module that is not there costs the wait once
		_, err := b.Services()
		<-done
		if err = errors.Join(err, statsErr); err != nil {
			return nil, err
		}
		for i := range stats {
			if stats[i].Endpoint == ServicesName { // this ask itself
				stats[i].Open = max(0, stats[i].Open-1)
			}
		}
		text := servicesText(stats, b.o.Version) + b.silentText(stats)
		return []msg.Message{&msg.Answer{Text: text}}, nil
	})
}

// silentText names the modules of the plan that answer nothing: first those that no program has yet, then apart from them
// those that should answer.
func (b *Bus) silentText(ss []EndpointStats) string {
	unbuilt, silent := map[string]bool{}, b.planned()
	for _, m := range b.o.Unbuilt {
		if silent[m] {
			unbuilt[m] = true
		}
	}
	live := map[string]bool{}
	for _, s := range ss {
		delete(unbuilt, s.Service) // it answered once
		silent[s.Service] = true
		live[s.Service] = live[s.Service] || !s.Stopped
	}
	maps.DeleteFunc(silent, func(m string, _ bool) bool { return live[m] || unbuilt[m] })
	text := ""
	if len(unbuilt) > 0 {
		text += "\nnot built yet: " + strings.Join(slices.Sorted(maps.Keys(unbuilt)), ", ")
	}
	if len(silent) > 0 {
		text += "\nno answer from: " + strings.Join(slices.Sorted(maps.Keys(silent)), ", ") +
			" (it did not start, it stopped, or it runs only in an SE project)"
	}
	return text
}

// servicesPart answers ServicesName in each workspace of the daemon.
func servicesPart(_ string, h sio.Hub) func() {
	if k, ok := h.(keptBus); ok {
		if stop, err := ServeServices(k.b); err == nil {
			return stop
		}
	}
	return nil
}

// servicesText is the list of the services for a person.
func servicesText(ss []EndpointStats, version string) string {
	modules, live, last := map[string]bool{}, 0, "" // the modules and the requests that somebody answers now
	var lines []string
	for _, s := range ss {
		if s.Service != last {
			last = s.Service
			lines = append(lines, s.Service)
		}
		if !s.Stopped {
			modules[s.Service] = true
			live++
		}
		l := fmt.Sprintf("  %-18s", s.Endpoint)
		switch {
		case s.Requests == 0 && s.Open == 0:
			l += " not asked yet"
		case s.Requests == 0:
		case s.Requests == 1:
			l += " 1 ask, " + short(s.Average) + ","
		default:
			l += fmt.Sprintf(" %d asks, %s on average,", s.Requests, short(s.Average))
		}
		if s.Errors > 0 {
			l += fmt.Sprintf(" %d refused,", s.Errors)
		}
		if s.Open > 0 {
			l += fmt.Sprintf(" %d taken and not answered yet", s.Open)
		}
		l = strings.TrimSuffix(l, ",")
		if s.Stopped {
			l += "; nobody answers it now"
		}
		lines = append(lines, l)
	}
	if version != "" {
		version = " of SE " + version
	}
	return fmt.Sprintf("%d modules%s answer %d requests, since the hub started:\n%s", len(modules),
		version, live, strings.Join(lines, "\n"))
}

// short gives a time with no more digits than a person reads.
func short(d time.Duration) string {
	switch {
	case d >= time.Second:
		return d.Round(100 * time.Millisecond).String()
	case d >= time.Millisecond:
		return d.Round(time.Millisecond).String()
	}
	return "under 1ms"
}
