package hub

// Claims (HUB1.7, DEC-U85): a claim on the hub is a usage counter only. Any number of holders claim one resource;
// the count is the number of live holders, and a resource is free at zero. A claim never refuses and is never a
// lock. A holder is one connection: when it ends, the hub drops its claims, from the server's own disconnect event
// (real) or the connection's end (fake, static). The count lives in the private state of the hub, in memory: a hub
// stop ends every claim (DEC-U73).

import (
	"encoding/base64"
	"encoding/json"
	"slices"
	"sort"
	"sync"
	"time"

	"se/internal/errid"
	"se/internal/msg"
)

// The subjects of the claims. The three requests go to the hub; the count of a resource after each change is
// published on countPrefix and the resource as one token.
const (
	claimSubject   = "hub.claim"
	releaseSubject = "hub.release"
	countSubject   = "hub.count"
	countPrefix    = "hub.claims."
)

// claimSubjects are the requests the hub answers for the claims.
func claimSubjects() []string { return []string{claimSubject, releaseSubject, countSubject} }

// isClaim says whether subject is a request of the claims.
func isClaim(subject string) bool { return slices.Contains(claimSubjects(), subject) }

// CountSubject gives the subject on which the hub publishes the count of resource after each change.
func CountSubject(resource string) string {
	return countPrefix + base64.RawURLEncoding.EncodeToString([]byte(resource))
}

// claimAsk is the ask of the three requests. By names the instance that claims, for a reader of the count; the
// holder is the connection, which the hub knows, never By.
type claimAsk struct {
	Resource string `json:"resource"`
	By       string `json:"by,omitempty"`
}

// countAnswer is the answer of the three requests, and the message on CountSubject.
type countAnswer struct {
	Resource string `json:"resource"`
	Count    int    `json:"count"`
}

// tally is the count of every resource: resource -> holders. The hub keeps it; one tally per hub.
type tally struct {
	mu   sync.Mutex
	held map[string]map[string]bool
}

func newTally() *tally { return &tally{held: map[string]map[string]bool{}} }

// counted is a count to publish: the resource's CountSubject and the message on it.
type counted struct {
	subject string
	data    []byte
}

// countOf gives the count c to publish on its resource's CountSubject.
func countOf(c countAnswer) counted { return counted{CountSubject(c.Resource), mustJSON(c)} }

// answer answers one request of the claims from holder. It gives the reply and, when the count changed, the count
// to publish.
func (t *tally) answer(subject string, data []byte, holder string) (reply []byte, changed *counted) {
	var a claimAsk
	if err := json.Unmarshal(data, &a); err != nil || a.Resource == "" {
		return mustJSON(msg.Reply{Refused: refused(errid.HubAskInvalid, "the ask on "+subject+" names no resource",
			`an ask {"resource": "<the resource>", "by": "<the instance>"}`, "send the resource that you use")}), nil
	}
	if holder == "" {
		return mustJSON(msg.Reply{Refused: refused(errid.HubClaimUnknown, "the hub cannot tell who asks on "+subject,
			"a claim comes from a workspace connection, which the hub knows", "claim from a workspace connection")}), nil
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	hs := t.held[a.Resource]
	before := len(hs)
	switch subject {
	case claimSubject:
		if hs == nil {
			hs = map[string]bool{}
			t.held[a.Resource] = hs
		}
		hs[holder] = true
	case releaseSubject:
		delete(hs, holder)
		if len(hs) == 0 {
			delete(t.held, a.Resource)
		}
	}
	c := countAnswer{Resource: a.Resource, Count: len(t.held[a.Resource])}
	reply = mustJSON(msg.Reply{Answer: c})
	if c.Count != before {
		x := countOf(c)
		changed = &x
	}
	return reply, changed
}

// drop removes every claim of holder, as when its connection ends. It gives the counts to publish.
func (t *tally) drop(holder string) []counted {
	t.mu.Lock()
	defer t.mu.Unlock()
	var out []counted
	for r, hs := range t.held {
		if !hs[holder] {
			continue
		}
		delete(hs, holder)
		if len(hs) == 0 {
			delete(t.held, r)
		}
		out = append(out, countOf(countAnswer{Resource: r, Count: len(hs)}))
	}
	return out
}

// Claims is the claims client of one connection. It keeps the resources it holds, so that it can claim them again
// after its connection followed a restarted hub (C10).
type Claims struct {
	conn Conn
	wait time.Duration
	by   string
	mu   sync.Mutex
	held map[string]bool
}

// reconnecting is a Conn that reports each reconnect to a new hub (Real with Follow).
type reconnecting interface {
	onReconnect(fn func())
}

// NewClaims gives the claims client of conn; by names the instance that claims. The caller keeps it while it holds
// claims.
func NewClaims(conn Conn, by string, wait time.Duration) *Claims {
	if wait == 0 {
		wait = defaultWait
	}
	c := &Claims{conn: conn, wait: wait, by: by, held: map[string]bool{}}
	if r, ok := conn.(reconnecting); ok {
		r.onReconnect(c.again)
	}
	return c
}

// defaultWait is how long a claim waits for the hub's answer.
const defaultWait = 5 * time.Second

// Claims gives the claims client of the bus's connection, for the instance by.
func (b *Bus) Claims(by string) *Claims { return NewClaims(b.conn, by, b.o.Wait) }

// Claim says that this connection uses resource. It never refuses; it gives the count after it.
func (c *Claims) Claim(resource string) (int, error) {
	n, err := c.ask(claimSubject, resource)
	if err == nil {
		c.mu.Lock()
		c.held[resource] = true
		c.mu.Unlock()
	}
	return n, err
}

// Release says that this connection no longer uses resource. It gives the count after it.
func (c *Claims) Release(resource string) (int, error) {
	c.mu.Lock()
	delete(c.held, resource)
	c.mu.Unlock()
	return c.ask(releaseSubject, resource)
}

// Count gives the number of live holders of resource; 0 is free.
func (c *Claims) Count(resource string) (int, error) { return c.ask(countSubject, resource) }

// Watch calls fn with the count of resource after each change, until stop. A watcher that waits for "free" waits
// for 0 (HUB1.4's drain of an old module version).
func (c *Claims) Watch(resource string, fn func(count int)) (stop func(), err error) {
	stop, err = c.conn.Subscribe(CountSubject(resource), func(data []byte) []byte {
		var a countAnswer
		if json.Unmarshal(data, &a) == nil && a.Resource == resource {
			fn(a.Count)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if err := c.conn.Flush(); err != nil { // the hub knows the watch before the next change
		stop()
		return nil, err
	}
	return stop, nil
}

// again claims again every resource the client holds: after a reconnect, the new hub knows no claim.
func (c *Claims) again() {
	c.mu.Lock()
	rs := make([]string, 0, len(c.held))
	for r := range c.held {
		rs = append(rs, r)
	}
	c.mu.Unlock()
	sort.Strings(rs)
	for _, r := range rs {
		_, _ = c.ask(claimSubject, r)
	}
}

// ask sends one request of the claims and reads the count.
func (c *Claims) ask(subject, resource string) (int, error) {
	data, err := c.conn.Request(subject, mustJSON(claimAsk{Resource: resource, By: c.by}), c.wait)
	if err != nil {
		return 0, refused(errid.HubClaimUnanswered, "the hub did not answer "+subject+" for "+resource+": "+err.Error(),
			"the machine's hub counts the users of each resource while se runs", "run the command again: se starts a new hub")
	}
	var r struct {
		Answer  countAnswer  `json:"answer"`
		Refused *msg.Refusal `json:"refused"`
	}
	if err := json.Unmarshal(data, &r); err != nil {
		return 0, brokenReply(subject, err)
	}
	if r.Refused != nil {
		return 0, r.Refused
	}
	return r.Answer.Count, nil
}
