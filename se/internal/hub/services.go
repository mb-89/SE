package hub

// The modules as micro services (HUB1.6, DEC-U57). On each of the hub's own connections a module that answers is one
// micro service of NATS, and each request that it answers is an endpoint: any client of NATS lists them with $SRV.INFO
// and $SRV.STATS. One module answers a name: the resolver checks the wiring before anything starts, and the hub lets no
// client hear a request (auth.Check). So an answer looks nothing up.

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/micro"

	sio "se/internal/io"
	"se/internal/module"
	"se/internal/msg"
)

// Requests is every request of every workspace (Subject).
const Requests = "se.*.>"

// ServicesName is the request that lists the services of a workspace.
const ServicesName = "hub/services"

// errNoServer is the error of Answer on a connection of a client.
var errNoServer = errors.New("a client of the hub answers no request")

// Endpoint is a request that a service answers: the module, the standard name and its subject.
type Endpoint struct {
	Service, Name, Subject string
	// Each runs each ask in a goroutine of its own. The service then does not count its time.
	Each bool
	// Stats gives what SE counted, for $SRV.STATS; nil: nothing.
	Stats func() any
}

// services are the micro services of one connection of the hub, by module.
type services struct {
	version string
	mu      sync.Mutex
	of      map[string]*service
}

type service struct {
	srv  micro.Service
	ends map[string]*endpoint // by the subject
	ids  sync.Map             // the same by the name in micro, which reads it at any time
}

// endpoint is an endpoint with its responder. Micro takes no single endpoint away, so one whose responder stopped stays,
// and says as the server does that nobody answers.
type endpoint struct {
	Endpoint
	fn atomic.Pointer[func([]byte) []byte]
}

// answer makes fn the responder of e until stop.
func (s *services) answer(nc *nats.Conn, e Endpoint, fn func([]byte) []byte) (stop func(), err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v := s.of[e.Service]
	if v == nil {
		v = &service{ends: map[string]*endpoint{}}
		// Micro stops a whole service when one of its subscriptions loses a message to a slow responder. The connection's
		// own handler stays, so only the message is lost and the service answers on.
		defer nc.SetErrorHandler(nc.ErrorHandler())
		if v.srv, err = module.AddService(nc, micro.Config{Name: e.Service, Version: semantic(s.version),
			Description: "a module of SE", StatsHandler: v.counted}); err != nil {
			return nil, err
		}
		if s.of == nil {
			s.of = map[string]*service{}
		}
		s.of[e.Service] = v
	}
	end := v.ends[e.Subject]
	if end == nil {
		end = &endpoint{Endpoint: e}
		id := strings.ReplaceAll(e.Name, "/", "-")
		v.ids.Store(id, end)
		if err := v.srv.AddEndpoint(id, end, micro.WithEndpointSubject(e.Subject),
			micro.WithEndpointMetadata(map[string]string{"name": e.Name})); err != nil {
			v.ids.Delete(id)
			return nil, err
		}
		v.ends[e.Subject] = end
	}
	mine := &fn
	end.fn.Store(mine)
	return func() { end.fn.CompareAndSwap(mine, nil) }, nil
}

// counted gives what SE counted of an endpoint.
func (v *service) counted(e *micro.Endpoint) any {
	if end, ok := v.ids.Load(e.Name); ok && end.(*endpoint).Stats != nil {
		return end.(*endpoint).Stats()
	}
	return nil
}

// Handle answers a request.
func (e *endpoint) Handle(r micro.Request) {
	fn := e.fn.Load()
	if fn == nil {
		_ = r.Respond(nil, micro.WithHeaders(micro.Headers{"Status": {"503"}})) // the client reads it as no responders
		return
	}
	if e.Each {
		go func() {
			if b := (*fn)(r.Data()); b != nil {
				_ = r.Respond(b)
			}
		}()
		return
	}
	b := (*fn)(r.Data())
	switch {
	case b == nil:
	case strings.HasPrefix(string(b[:min(len(b), len(refusedStart))]), refusedStart):
		_ = r.Error("refused", "the module refused the request", b) // counted as an error
	default:
		_ = r.Respond(b)
	}
}

// refusedStart begins the reply of a refusal (refusedReply).
const refusedStart = `{"refused":`

// semantic gives version as micro takes it.
func semantic(version string) string {
	if v := strings.Split(version, "."); len(v) == 3 && !strings.ContainsFunc(version, func(r rune) bool { return r != '.' && (r < '0' || r > '9') }) {
		return version
	}
	return "0.0.0"
}

// Served is what a module did for one request since the hub started: the asks it answered, those it refused, and the time
// it took for all. It counts also the asks of the hub's own parts, which take no way over the hub.
type Served struct {
	Module  string        `json:"module"`
	Name    string        `json:"name"`
	Asks    int           `json:"asks"`
	Refused int           `json:"refused"`
	Took    time.Duration `json:"took_ns"`
	Now     bool          `json:"answers"` // a responder answers it now
}

// count counts one ask that the module answered.
func (b *Bus) count(module, name string, took time.Duration, refused bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	countAsk(b.served, module, name, took, refused)
}

// countAsk counts one ask of the request name in served.
func countAsk(served map[string]*Served, module, name string, took time.Duration, refused bool) {
	s := served[name]
	if s == nil {
		s = &Served{Module: module, Name: name}
		served[name] = s
	}
	s.Asks++
	s.Took += took
	if refused {
		s.Refused++
	}
}

func (b *Bus) servedOf(name string) Served {
	b.mu.Lock()
	defer b.mu.Unlock()
	s := Served{Name: name}
	if x := b.served[name]; x != nil {
		s = *x
	}
	s.Now = b.answering[name] != nil
	return s
}

// Services gives each request that a module answers on this bus, or answered, by module and name.
func (b *Bus) Services() []Served {
	b.mu.Lock()
	names := map[string]bool{}
	for n := range b.answering {
		names[n] = true
	}
	for n := range b.served {
		names[n] = true
	}
	b.mu.Unlock()
	out := make([]Served, 0, len(names))
	for _, n := range slices.Sorted(maps.Keys(names)) {
		s := b.servedOf(n)
		l, _ := b.wiring.Lead(n)
		s.Module = l.Instance
		out = append(out, s)
	}
	return byModule(out)
}

// byModule sorts ss, which is in the order of the names, by module.
func byModule(ss []Served) []Served {
	slices.SortStableFunc(ss, func(x, y Served) int { return strings.Compare(x.Module, y.Module) })
	return ss
}

// ServeServices answers ServicesName on the bus b of a workspace, with the services of b and those of the module
// programs (nil: none), which the supervisor answers. version is the version of SE.
func ServeServices(b *Bus, version string, programs func() []Served) (stop func(), err error) {
	p, err := b.Port(ModuleName)
	if err != nil {
		return nil, err
	}
	return p.Answer(ServicesName, func(msg.Message) ([]msg.Message, error) {
		ss := b.Services()
		if programs != nil {
			ss = byModule(append(ss, programs()...))
		}
		var now []string // for a part that has to know whether a request has an answer
		for _, s := range ss {
			if s.Now {
				now = append(now, s.Name)
			}
		}
		return []msg.Message{&msg.Answer{Text: servicesText(ss, version), Lines: now}}, nil
	})
}

// servicesText is the list of the services for a person.
func servicesText(ss []Served, version string) string {
	var modules int
	var lines []string
	last := ""
	for _, s := range ss {
		if s.Module != last {
			modules++
			last = s.Module
			lines = append(lines, s.Module)
		}
		l := fmt.Sprintf("  %-18s", s.Name)
		switch {
		case s.Asks == 0:
			l += " not asked yet"
		default:
			l += fmt.Sprintf(" %s, %s on average", asks(s.Asks), short(s.Took/time.Duration(s.Asks)))
		}
		if s.Refused > 0 {
			l += fmt.Sprintf(", %d refused", s.Refused)
		}
		if !s.Now {
			l += "; nobody answers it now"
		}
		lines = append(lines, l)
	}
	if version != "" {
		version = " of SE " + version
	}
	head := fmt.Sprintf("%d modules%s answer %d requests, since the hub started:", modules, version, len(ss))
	return head + "\n" + strings.Join(lines, "\n")
}

func asks(n int) string {
	if n == 1 {
		return "1 ask"
	}
	return fmt.Sprintf("%d asks", n)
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

// servicesPart answers ServicesName in each workspace of the daemon.
func servicesPart(version string, sup *Supervisor) func(string, sio.Hub) func() {
	return func(_ string, h sio.Hub) func() {
		k, ok := h.(keptBus)
		if !ok {
			return nil
		}
		stop, err := ServeServices(k.b, version, func() []Served { return sup.Services(k.b.workspace) })
		if err != nil {
			return nil
		}
		return stop
	}
}
