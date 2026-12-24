package app

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"se/internal/api"
	"se/internal/checks/store"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/msg"
	"se/internal/msg/contract"
	"se/internal/process"
	"se/internal/testkit/hubkit"
	"se/internal/work"
)

// cost is what a step takes from the hub: the records of the values it reads, each of which it decodes, the writes,
// and the records it checks with the contracts.
type cost struct{ records, writes, checked int }

// meter is a connection to the hub that counts the records and the writes of its buckets.
type meter struct {
	hub.Conn
	c *cost
}

func (m meter) Bucket(name string, st hub.Storage) (hub.Bucket, error) {
	b, err := m.Conn.Bucket(name, st)
	return meterBucket{b, m.c}, err
}

type meterBucket struct {
	hub.Bucket
	c *cost
}

// take counts the records of an entry: a value is a list of records, or one.
func (b meterBucket) take(data []byte) {
	var list []json.RawMessage
	if json.Unmarshal(data, &list) == nil {
		b.c.records += len(list)
	} else {
		b.c.records++
	}
}

func (b meterBucket) Get(key string) ([]byte, uint64, error) {
	data, rev, err := b.Bucket.Get(key)
	b.take(data)
	return data, rev, err
}

func (b meterBucket) Under(key string) (map[string][]byte, error) {
	all, err := b.Bucket.Under(key)
	for _, data := range all {
		b.take(data)
	}
	return all, err
}

func (b meterBucket) Watch(key string, fn func([]byte)) (func(), error) {
	return b.Bucket.Watch(key, func(data []byte) { b.take(data); fn(data) })
}

func (b meterBucket) Put(key string, data []byte) (uint64, error) {
	b.c.writes++
	return b.Bucket.Put(key, data)
}

func (b meterBucket) Swap(key string, data []byte, rev uint64) (uint64, error) {
	b.c.writes++
	return b.Bucket.Swap(key, data, rev)
}

// The cost of a step grows with its change, not with the open findings of the project: each step reads as many
// records, writes as many entries and checks as many records with 1,000 open findings as with 10. Before this test,
// the check of one file read, checked and wrote every finding.
func TestAStepCostsItsChange(t *testing.T) {
	steps := []struct {
		name string
		do   func(t *testing.T, x sio.IO)
	}{
		{"se check of one file", func(t *testing.T, x sio.IO) {
			if code, out, errs := run(x, "", "check", "notes/a.md"); code != 0 {
				t.Fatalf("exit %d: %s %s", code, out, errs)
			}
		}},
		{"se mode", func(t *testing.T, x sio.IO) { run(x, "", "mode") }},
		{"se state", func(t *testing.T, x sio.IO) { run(x, "", "state") }},
		{"se status", func(t *testing.T, x sio.IO) { run(x, "", "status") }},
		{"a new finding, up to work/state", func(t *testing.T, x sio.IO) {
			f := api.Finding{Rule: "chk-030", Path: "notes/a.md", Line: 3, Severity: "error", Cause: "c", Remedy: "r"}
			if err := store.Apply(x, []api.Finding{f}); err != nil {
				t.Fatal(err)
			}
		}},
		{"a finding closed, up to work/state", func(t *testing.T, x sio.IO) {
			if err := store.Resolve(x, "chk-030", "notes/a.md"); err != nil {
				t.Fatal(err)
			}
		}},
	}
	costs := func(open int) []cost {
		x, tree := world(t, true)
		_ = tree.Seed("notes/a.md", []byte("# A\n\nWe leverage it. See [b](b.md).\n"))
		c, ck := &cost{}, checker(t)
		con := hubkit.Contracts(t)
		con.Checker = ck
		clk, router := clock.NewFake(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)), hub.NewStatic(clock.Real{})
		bus := func() (*hub.Bus, error) { return hub.NewBus(meter{router.Conn(), c}, clk, "test", con, hub.Options{}) }
		x.Hub = hub.NewLazy(bus) // each command closes its bus
		stays, err := bus()
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(stays.Close)
		seed(t, stays, open)
		p, err := stays.Port(work.ModuleName)
		if err != nil {
			t.Fatal(err)
		}
		stop, err := work.New(p, x.Files, process.Source{}, work.NoMerges{}).Run()
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(stop)
		var out []cost
		for _, s := range steps {
			*c = cost{}
			before := ck.Runs()
			s.do(t, x)
			c.checked = int(ck.Runs() - before)
			out = append(out, *c)
		}
		v, err := p.Count("findings/*")
		if err != nil || v.Counts["info"] != open { // the steps ran beside the open findings
			t.Fatalf("the counts at the end: %v %v; want %d of info", v.Counts, err, open)
		}
		return out
	}
	few, lots := costs(10), costs(1000)
	for i, s := range steps {
		t.Logf("%s: %+v with 10 open findings, %+v with 1,000", s.name, few[i], lots[i])
		if few[i] != lots[i] {
			t.Errorf("%s costs %+v with 10 open findings and %+v with 1,000; want the same: read, count or change the "+
				"findings of the paths the step needs", s.name, few[i], lots[i])
		}
	}
	if few[4].checked == 0 || few[4].writes < 3 { // the new finding is checked; its group, the counts and work/state are written
		t.Errorf("the new finding cost %+v; the meter does not count it", few[4])
	}
}

// checker gives a compiled checker of its own, so that its runs are those of one test.
func checker(t *testing.T) *contract.Checker {
	t.Helper()
	ck, err := contract.New()
	if err != nil {
		t.Fatal(err)
	}
	return ck
}

// seed writes n open findings as findings/sentinel, five for each file.
func seed(t *testing.T, b *hub.Bus, n int) {
	t.Helper()
	p, err := b.Port(store.Instance)
	if err != nil {
		t.Fatal(err)
	}
	ms := make([]msg.Message, n)
	for i := range ms {
		f := store.New("chk-031", "info", fmt.Sprintf("docs/%d.md", i/5), i+1, "", "c", "e", "r")
		ms[i] = &f
	}
	if err := p.Write(store.FindingsName, ms...); err != nil {
		t.Fatal(err)
	}
}
