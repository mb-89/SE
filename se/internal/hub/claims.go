package hub

// Claims (HUB1.7, DEC-U85): a claim on the hub is a usage counter only. Any number of holders claim one resource;
// the count is the number of live holders, and a resource is free at zero. A claim never refuses and is never a
// lock. A holder is one connection: when it ends, the hub drops its claims, from the server's own disconnect event
// (real) or the connection's end (fake, static). The count lives in the private state of the hub, in memory: a hub
// stop ends every claim (DEC-U73).

import (
	"encoding/base64"
	"encoding/json"
	"maps"
	"slices"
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

// tally is the count of every resource: resource -> holders. The hub keeps it; one tally per hub. publish sends a count that
// changed to the subscribers of its CountSubject.
type tally struct {
	publish func(subject string, data []byte)
	mu      sync.Mutex
	held    map[string]map[string]bool
}

func newTally(publish func(subject string, data []byte)) *tally {
	return &tally{publish: publish, held: map[string]map[string]bool{}}
}

// set makes holder a holder of resource or none, and gives the count before and after it (t.mu held).
func (t *tally) set(resource, holder string, holds bool) (before, after int) {
	hs := t.held[resource]
	before = len(hs)
	if holds {
		if hs == nil {
			hs = map[string]bool{}
			t.held[resource] = hs
		}
		hs[holder] = true
	} else if delete(hs, holder); len(hs) == 0 {
		delete(t.held, resource)
	}
	return before, len(hs)
}

// answer answers one request of the claims from holder, and publishes the count when it changed.
func (t *tally) answer(subject string, data []byte, holder string) []byte {
	var a claimAsk
	if err := json.Unmarshal(data, &a); err != nil || a.Resource == "" {
		return refusedReply(refused(errid.HubAskInvalid, "the ask on "+subject+" names no resource",
			`an ask {"resource": "<the resource>", "by": "<the instance>"}`, "send the resource that you use"))
	}
	if holder == "" {
		return refusedReply(refused(errid.HubClaimUnknown, "the hub cannot tell who asks on "+subject,
			"a claim comes from a workspace connection, which the hub knows", "claim from a workspace connection"))
	}
	t.mu.Lock()
	n := len(t.held[a.Resource])
	was := n
	if subject != countSubject {
		was, n = t.set(a.Resource, holder, subject == claimSubject)
	}
	t.mu.Unlock()
	if n != was {
		t.tell(a.Resource, n)
	}
	return mustJSON(msg.Reply{Answer: countAnswer{Resource: a.Resource, Count: n}})
}

func (t *tally) tell(resource string, n int) {
	t.publish(CountSubject(resource), mustJSON(countAnswer{Resource: resource, Count: n}))
}

// drop removes every claim of holder, as when its connection ends, and publishes the counts.
func (t *tally) drop(holder string) {
	left := map[string]int{}
	t.mu.Lock()
	for r, hs := range t.held {
		if hs[holder] {
			_, left[r] = t.set(r, holder, false)
		}
	}
	t.mu.Unlock()
	for r, n := range left {
		t.tell(r, n)
	}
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

// reconnecting is a Conn that reports each change to a next hub (lasting).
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
	rs := slices.Sorted(maps.Keys(c.held))
	c.mu.Unlock()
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
