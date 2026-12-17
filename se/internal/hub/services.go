package hub

// Modules as micro services (HUB1.6, DEC-U57): every responder is an endpoint of the micro service of its element
// instance. The hub lists the services ($SRV.INFO) and counts each request ($SRV.STATS). A second responder of one
// name is refused, also in another process: the bus looks the name up in $SRV.INFO before it serves it.

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/nats-io/nats.go/micro"
)

// queueGroup is the queue group of every endpoint (M2): the processes of one module share its requests (HUB1.4).
const queueGroup = "se"

// The kinds of a gather of the services' answers (M5, M6).
const (
	kindInfo  = "INFO"
	kindStats = "STATS"
)

// gatherQuiet is how long a gather waits for one more answer (M9): NATS gives no "all answered" signal.
const gatherQuiet = 50 * time.Millisecond

// Service is one micro service on the hub: an element instance that answers requests (M5).
type Service struct {
	Name, Version string
	// Protocol is the hash of the contracts.json the module was built with (M3).
	Protocol string
	Instance string
	// Endpoints are the request names it answers, sorted.
	Endpoints []string
}

// EndpointStats are the counts of one endpoint of a service (M6): requests, refusals among them, and the time.
type EndpointStats struct {
	Service, Endpoint string
	Requests, Errors  int
	Total, Average    time.Duration
}

// ServiceSpec is a micro service as a Conn serves it.
type ServiceSpec struct {
	Name, Version string
	Metadata      map[string]string
	Endpoints     []EndpointSpec
}

// EndpointSpec is one endpoint of a ServiceSpec. Fn gives the reply, and true when the reply is a refusal: the stats
// count it as an error (M7).
type EndpointSpec struct {
	Name, Subject string
	Metadata      map[string]string
	Fn            func(data []byte) (reply []byte, refused bool)
}

// endpointName gives the micro name of a request name: micro allows letters, digits, - and _ only. A standard
// name has no _, so the / becomes _ and comes back.
func endpointName(name string) string { return strings.ReplaceAll(name, "/", "_") }

// requestName gives the request name of a micro endpoint name.
func requestName(endpoint string) string { return strings.ReplaceAll(endpoint, "_", "/") }

// served is the service of one element instance of this bus: the endpoints by request name, and the stop of the
// service that serves them now.
type served struct {
	endpoints map[string]EndpointSpec
	stop      func()
}

// serve serves the endpoints of instance again as one service. Micro cannot stop one endpoint, so the bus starts the
// new service first, then stops the old one: a caller always finds a responder. With no endpoint left, the service
// ends. The caller holds b.mu.
func (b *Bus) serve(instance string) error {
	s := b.services[instance]
	if s == nil {
		return nil
	}
	old := s.stop
	s.stop = nil
	if len(s.endpoints) > 0 {
		spec := ServiceSpec{Name: instance, Version: b.o.Version, Metadata: map[string]string{
			"protocol": b.protocol, "instance": instance, "workspace": b.workspace}}
		for _, name := range slices.Sorted(func(yield func(string) bool) {
			for n := range s.endpoints {
				if !yield(n) {
					return
				}
			}
		}) {
			spec.Endpoints = append(spec.Endpoints, s.endpoints[name])
		}
		stop, err := b.conn.Serve(spec)
		if err != nil {
			s.stop = old
			return err
		}
		s.stop = stop
	} else {
		delete(b.services, instance)
	}
	if old != nil {
		old()
	}
	return nil
}

// infos gives the $SRV.INFO answers of the services of this bus's workspace.
func (b *Bus) infos() ([]micro.Info, error) {
	raws, err := b.conn.Gather(kindInfo)
	if err != nil {
		return nil, err
	}
	var out []micro.Info
	for _, raw := range raws {
		var i micro.Info
		if json.Unmarshal(raw, &i) == nil && i.Metadata["workspace"] == b.workspace {
			out = append(out, i)
		}
	}
	return out, nil
}

// answerer gives the instance whose service answers name in the workspace, or "" (M4).
func (b *Bus) answerer(name string) (string, error) {
	infos, err := b.infos()
	if err != nil {
		return "", err
	}
	for _, i := range infos {
		for _, e := range i.Endpoints {
			if e.Metadata["name"] == name {
				return i.Metadata["instance"], nil
			}
		}
	}
	return "", nil
}

// Services gives every service of the workspace (M5), sorted by instance. It is the start handshake: a service built
// for other contracts (another protocol) gives a refusal, with the list.
func (b *Bus) Services() ([]Service, error) {
	infos, err := b.infos()
	if err != nil {
		return nil, refused("the hub does not list its services: "+err.Error(),
			"the hub answers $SRV.INFO while se runs", "run the command again: se starts or joins the hub")
	}
	var out []Service
	var other []string
	for _, i := range infos {
		s := Service{Name: i.Name, Version: i.Version, Protocol: i.Metadata["protocol"], Instance: i.Metadata["instance"]}
		for _, e := range i.Endpoints {
			s.Endpoints = append(s.Endpoints, e.Metadata["name"])
		}
		slices.Sort(s.Endpoints)
		out = append(out, s)
		if s.Protocol != b.protocol {
			other = append(other, s.Instance)
		}
	}
	slices.SortFunc(out, func(x, y Service) int { return strings.Compare(x.Instance, y.Instance) })
	if len(other) > 0 {
		slices.Sort(other)
		return out, refused("the module "+strings.Join(other, ", ")+" is built for other contracts (another protocol "+
			"than "+short(b.protocol)+")", "every module of a workspace is built with the same contracts.json",
			"stop the module and start it from this se build")
	}
	return out, nil
}

// short gives the first 12 characters of a hash.
func short(h string) string {
	if len(h) > 12 {
		return h[:12]
	}
	return h
}

// Stats gives the counts of each endpoint of the workspace's services (M6), sorted by service and endpoint.
func (b *Bus) Stats() ([]EndpointStats, error) {
	raws, err := b.conn.Gather(kindStats)
	if err != nil {
		return nil, refused("the hub does not count its requests: "+err.Error(),
			"the hub answers $SRV.STATS while se runs", "run the command again: se starts or joins the hub")
	}
	var out []EndpointStats
	for _, raw := range raws {
		var s micro.Stats
		if json.Unmarshal(raw, &s) != nil || s.Metadata["workspace"] != b.workspace {
			continue
		}
		for _, e := range s.Endpoints {
			out = append(out, EndpointStats{Service: s.Name, Endpoint: requestName(e.Name), Requests: e.NumRequests,
				Errors: e.NumErrors, Total: e.ProcessingTime, Average: e.AverageProcessingTime})
		}
	}
	slices.SortFunc(out, func(x, y EndpointStats) int {
		return strings.Compare(x.Service+" "+x.Endpoint, y.Service+" "+y.Endpoint)
	})
	return out, nil
}

// memServices are the micro services of one account in memory: the fake hub keeps one per account, the static
// router one for its process. They answer a gather in the shapes of micro.
type memServices struct {
	mu   sync.Mutex
	now  func() time.Time
	list []*memService
	next int
}

type memService struct {
	owner   any // the connection that serves it: its close ends the service
	id      string
	spec    ServiceSpec
	started time.Time
	stats   []*micro.EndpointStats
}

// serve serves spec for owner: each endpoint subscribes through sub and counts its requests.
func (r *memServices) serve(owner any, sub func(string, func([]byte) []byte) (func(), error), spec ServiceSpec) (func(), error) {
	r.mu.Lock()
	r.next++
	s := &memService{owner: owner, id: fmt.Sprintf("mem-%d", r.next), spec: spec, started: r.now()}
	r.mu.Unlock()
	var stops []func()
	stopAll := func() {
		for _, f := range stops {
			f()
		}
	}
	for _, e := range spec.Endpoints {
		st := &micro.EndpointStats{Name: e.Name, Subject: e.Subject, QueueGroup: queueGroup}
		s.stats = append(s.stats, st)
		fn := e.Fn
		stop, err := sub(e.Subject, func(data []byte) []byte {
			start := r.now()
			out, failed := fn(data)
			d := r.now().Sub(start)
			r.mu.Lock()
			defer r.mu.Unlock()
			st.NumRequests++
			if failed {
				st.NumErrors++
			}
			st.ProcessingTime += d
			st.AverageProcessingTime = st.ProcessingTime / time.Duration(st.NumRequests)
			return out
		})
		if err != nil {
			stopAll()
			return nil, err
		}
		stops = append(stops, stop)
	}
	r.mu.Lock()
	r.list = append(r.list, s)
	r.mu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			stopAll()
			r.drop(func(x *memService) bool { return x == s })
		})
	}, nil
}

// drop removes the services that gone selects.
func (r *memServices) drop(gone func(*memService) bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.list = slices.DeleteFunc(r.list, gone)
}

// gather gives the answer of each service to $SRV.<kind>.
func (r *memServices) gather(kind string) [][]byte {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out [][]byte
	for _, s := range r.list {
		id := micro.ServiceIdentity{Name: s.spec.Name, ID: s.id, Version: s.spec.Version, Metadata: s.spec.Metadata}
		var v any
		switch kind {
		case kindInfo:
			i := micro.Info{ServiceIdentity: id, Type: micro.InfoResponseType, Endpoints: []micro.EndpointInfo{}}
			for _, e := range s.spec.Endpoints {
				i.Endpoints = append(i.Endpoints, micro.EndpointInfo{Name: e.Name, Subject: e.Subject,
					QueueGroup: queueGroup, Metadata: e.Metadata})
			}
			v = i
		case kindStats:
			v = micro.Stats{ServiceIdentity: id, Type: micro.StatsResponseType, Started: s.started, Endpoints: s.stats}
		default:
			continue
		}
		b, _ := json.Marshal(v)
		out = append(out, b)
	}
	return out
}
