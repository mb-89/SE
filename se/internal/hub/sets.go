package hub

// Sets in groups: a set that can hold thousands of records is kept as one entry per group, so a change of a group
// costs that group and not the set. contracts.cue names the field that groups the members (group) and the field
// whose values are counted (count). The entry of the value's own name, its head, holds the counts: who needs only
// the numbers reads no member.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"

	"se/internal/errid"
	sio "se/internal/io/port"
	"se/internal/msg"
	"se/internal/msg/wiring"
)

// many is the number of groups from which one read of the whole set replaces a read of each group.
const many = 64

// head is the entry of a set in groups. Counts is nil in a seed entry: no writer wrote the set yet. Open says that a
// change of the groups began: while it stands, the counts may not fit the groups. A writer that ended in its change
// leaves it, so a reader then counts the members, and the next change closes it. Whole says that a writer gave the
// whole set, not only some groups.
type head struct {
	Counts map[string]int `json:"counts"`
	Open   bool           `json:"open,omitempty"`
	Whole  bool           `json:"whole,omitempty"`
}

// groupKey gives the key of the entry of a group: the name and a hash of the group, because a key takes fewer
// characters than a path.
func groupKey(name, group string) string {
	sum := sha256.Sum256([]byte(group))
	return name + "." + hex.EncodeToString(sum[:16])
}

// grouped refuses a name that is no set in groups.
func grouped(name string, n wiring.Name) error {
	if n.Group != "" {
		return nil
	}
	return refused(errid.HubSetWhole, name+" is no set in groups", "a set whose contract in "+msg.Contracts+" names a group",
		"read or write the whole value")
}

func (p *port) Change(name string, groups []string, fn func([]msg.Message) ([]msg.Message, error)) error {
	n, _, err := p.role(name, wiring.KindValue, true)
	if err == nil {
		err = grouped(name, n)
	}
	if err != nil {
		return err
	}
	return p.change(name, n, groups, fn)
}

// change makes the members that fn gives the members of the groups of the set name; no groups stand for the whole
// set. A change that changes nothing writes nothing.
//
// Several processes may change one set at once. Each writes the head only while it is as the process read it. So the
// counts are the old ones and the difference only when no other change ran between; else the members are counted.
func (p *port) change(name string, n wiring.Name, groups []string, fn func([]msg.Message) ([]msg.Message, error)) error {
	p.b.changing.Lock()
	defer p.b.changing.Unlock()
	return p.untilWritten(name, func(h head, rev uint64) error { return p.changeOnce(name, n, groups, fn, h, rev) })
}

// sameTries is how often a write of a head may be refused while the head keeps its revision. One more can come from a hub
// that changed in between, where a revision says something else.
const sameTries = 3

// untilWritten gives write the head of the set name as it is now, again while another writer comes first (ErrMoved). Each
// writer that comes first gives the head another revision. A head that keeps its revision has no such writer: the hub
// refuses the write for another reason, and a loop would go on for ever.
func (p *port) untilWritten(name string, write func(h head, rev uint64) error) error {
	var last uint64
	for same := 0; ; {
		h, rev, err := p.head(name)
		if err != nil {
			return err
		}
		if err := write(h, rev); !errors.Is(err, ErrMoved) {
			return err
		}
		if same++; rev != last {
			last, same = rev, 1
		}
		if same == sameTries {
			return refused(errid.HubValuesWrite, "the hub refuses each write of "+name+", which nobody else writes",
				"the hub takes a write of a set that is as its writer read it",
				"run the command again; if the refusal stays, report this text as a fault of SE")
		}
	}
}

// changeOnce is change for the head h of the revision rev; it gives ErrMoved, and wrote nothing, when another process
// wrote the head after it was read.
func (p *port) changeOnce(name string, n wiring.Name, groups []string, fn func([]msg.Message) ([]msg.Message, error), h head, rev uint64) error {
	old, err := p.members(name, n, groups)
	if err != nil {
		return err
	}
	ms, err := fn(flat(old))
	if err != nil {
		return err
	}
	next := map[string][]msg.Message{}
	for _, m := range ms {
		g := msg.Field(m, n.Group)
		if len(next[g]) == 0 && len(groups) > 0 && !slices.Contains(groups, g) {
			return refused(errid.HubSetGroup, fmt.Sprintf("a change of %s gives a member of the group %q, which it did not name", name, g),
				"a change gives members of the groups it names only", "name the group in the change")
		}
		next[g] = append(next[g], m)
	}
	puts := map[string][]byte{} // each entry is checked before the first is written: a refused change writes nothing
	for g, ms := range next {
		data, err := p.entry(name, n, old[g], ms)
		if err != nil {
			return err
		}
		if data != nil {
			puts[g] = data
		}
	}
	var gone []string // the groups that have no member any more
	for g := range old {
		if len(next[g]) == 0 {
			gone = append(gone, g)
		}
	}
	whole := h.Whole || len(groups) == 0
	if len(puts)+len(gone) == 0 && !h.Open && h.Whole == whole {
		return nil
	}
	now := head{Counts: maps.Clone(h.Counts), Whole: whole}
	if now.Counts == nil {
		now.Counts = map[string]int{}
	}
	if len(puts)+len(gone) > 0 {
		if rev, err = p.putHead(name, head{Counts: now.Counts, Open: true, Whole: h.Whole}, rev); err != nil {
			return err
		}
	}
	for _, g := range slices.Sorted(maps.Keys(puts)) {
		if _, err := p.b.values.Put(groupKey(name, g), puts[g]); err != nil {
			return p.lost(err)
		}
		add(now.Counts, n, old[g], -1)
		add(now.Counts, n, next[g], 1)
	}
	slices.Sort(gone)
	for _, g := range gone {
		if err := p.b.values.Delete(groupKey(name, g)); err != nil {
			return p.lost(err)
		}
		add(now.Counts, n, old[g], -1)
	}
	if !h.Open { // else another change was open: it ended early, or it still writes
		if _, err = p.putHead(name, now, rev); !errors.Is(err, ErrMoved) {
			return err
		}
	}
	return p.closeCounted(name, n, whole)
}

// closeCounted writes the head of the set name with the counts of its members now, again until no other change ran
// between.
func (p *port) closeCounted(name string, n wiring.Name, whole bool) error {
	return p.untilWritten(name, func(h head, rev uint64) error {
		counts, err := p.tally(name, n)
		if err != nil {
			return err
		}
		_, err = p.putHead(name, head{Counts: counts, Whole: whole || h.Whole}, rev)
		return err
	})
}

// head gives the head of the set name and its revision; one with no counts for a seed entry.
func (p *port) head(name string) (head, uint64, error) {
	data, rev, err := p.b.values.Get(name)
	if err != nil && !errors.Is(err, sio.ErrNoKey) {
		return head{}, 0, p.lost(err)
	}
	return headIn(data), rev, nil
}

// putHead writes the head of the set name while it has the revision rev; else it gives ErrMoved.
func (p *port) putHead(name string, h head, rev uint64) (uint64, error) {
	data, err := json.Marshal(h)
	if err != nil {
		return 0, err
	}
	now, err := p.b.values.Swap(name, data, rev)
	if err != nil && !errors.Is(err, ErrMoved) {
		return 0, p.lost(err)
	}
	return now, err
}

func (p *port) Count(name string) (sio.Value, error) {
	n, _, err := p.role(name, wiring.KindValue, false)
	if err == nil {
		err = grouped(name, n)
	}
	if err != nil {
		return sio.Value{}, err
	}
	return p.count(name, n)
}

// count gives the value name with its counts and no member.
func (p *port) count(name string, n wiring.Name) (sio.Value, error) {
	return p.each(name, func(m string) (sio.Value, error) {
		h, _, err := p.head(m)
		if err != nil {
			return sio.Value{}, err
		}
		if h.Counts == nil {
			return p.value(m, n)
		}
		if h.Open {
			if h.Counts, err = p.tally(m, n); err != nil {
				return sio.Value{}, err
			}
		}
		v := p.setValue(m, h)
		v.Counts = h.Counts
		return v, nil
	})
}

// setValue gives the value of the set name with the head h, with no member and no count. A set whose default is
// unknown is known once a writer gave the whole set: some groups say nothing about the others.
func (p *port) setValue(name string, h head) sio.Value {
	known := h.Whole || !unknown(p.b.defaults[name])
	return sio.Value{Name: name, Provided: known, Unknown: !known}
}

// tally counts the members of the set name.
func (p *port) tally(name string, n wiring.Name) (map[string]int, error) {
	all, err := p.members(name, n, nil)
	if err != nil {
		return nil, err
	}
	out := map[string]int{}
	for _, ms := range all {
		add(out, n, ms, 1)
	}
	return out, nil
}

// headIn gives the head in the entry data; one with no counts for a seed entry.
func headIn(data []byte) head {
	var h head
	_ = json.Unmarshal(data, &h) // no head: no writer
	return h
}

// members gives the members of the set name by group: of the groups given, or of every group for none.
func (p *port) members(name string, n wiring.Name, groups []string) (map[string][]msg.Message, error) {
	if len(groups) > many {
		all, err := p.members(name, n, nil)
		mine := map[string][]msg.Message{}
		for _, g := range groups {
			if ms, ok := all[g]; ok {
				mine[g] = ms
			}
		}
		return mine, err
	}
	entries := map[string][]byte{}
	if len(groups) == 0 {
		var err error
		if entries, err = p.b.values.Under(name); err != nil {
			return nil, p.lost(err)
		}
	}
	for _, g := range groups {
		data, _, err := p.b.values.Get(groupKey(name, g))
		if errors.Is(err, sio.ErrNoKey) {
			continue
		}
		if err != nil {
			return nil, p.lost(err)
		}
		entries[g] = data
	}
	out := make(map[string][]msg.Message, len(entries))
	check := p.b.again()
	for _, data := range entries {
		ms, err := decode(data, n.Type, check)
		if err != nil {
			return nil, causedBy("the value "+name+": ", err)
		}
		if len(ms) > 0 {
			out[msg.Field(ms[0], n.Group)] = ms
		}
	}
	return out, nil
}

// flat gives the members of each group, in the order of the group names.
func flat(groups map[string][]msg.Message) []msg.Message {
	out := []msg.Message{}
	for _, g := range slices.Sorted(maps.Keys(groups)) {
		out = append(out, groups[g]...)
	}
	return out
}

// add adds by to the count of each of ms. A count that falls to 0 is left out.
func add(counts map[string]int, n wiring.Name, ms []msg.Message, by int) {
	for _, m := range ms {
		k := msg.Field(m, n.Count)
		if counts[k] += by; counts[k] <= 0 {
			delete(counts, k)
		}
	}
}
