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

	sio "se/internal/io"
	"se/internal/msg"
)

// many is the number of groups from which one read of the whole set replaces a read of each group.
const many = 64

// head is the entry of a set in groups. Counts is nil in a seed entry: no writer wrote the set yet.
type head struct {
	Counts map[string]int `json:"counts"`
}

// groupKey gives the key of the entry of a group: the name and a hash of the group, because a key takes fewer
// characters than a path.
func groupKey(name, group string) string {
	sum := sha256.Sum256([]byte(group))
	return name + "." + hex.EncodeToString(sum[:16])
}

// grouped refuses a name that is no set in groups.
func grouped(name string, n msg.Name) error {
	if n.Group != "" {
		return nil
	}
	return refused(name+" is no set in groups", "a set whose contract in "+msg.Contracts+" names a group",
		"read or write the whole value")
}

func (p *port) Change(name string, groups []string, fn func([]msg.Message) ([]msg.Message, error)) error {
	n, _, err := p.role(name, msg.KindValue, true)
	if err == nil {
		err = grouped(name, n)
	}
	if err == nil && len(groups) == 0 {
		err = refused("a change of "+name+" names no group", "a change names the groups it changes",
			"name the groups, or write the whole set")
	}
	if err != nil {
		return err
	}
	return p.change(name, n, groups, fn, false)
}

// change makes the members that fn gives the members of the groups of the set name; no groups stand for the whole
// set. A change that changes nothing writes nothing. With known, the first write of an empty set makes it known: the
// set has no member.
func (p *port) change(name string, n msg.Name, groups []string, fn func([]msg.Message) ([]msg.Message, error),
	known bool) error {
	p.b.changing.Lock()
	defer p.b.changing.Unlock()
	was, err := p.counts(name)
	if err != nil {
		return err
	}
	only := groups // nil: the whole set was read, so it is counted anew
	if len(groups) == 0 || len(groups) > many {
		only = nil
	}
	old, err := p.members(name, n, only)
	if err != nil {
		return err
	}
	now := maps.Clone(was)
	if now == nil || only == nil {
		now = map[string]int{}
		for _, ms := range old {
			add(now, n, ms, 1)
		}
	}
	other := func(string) bool { return false } // whether the change leaves the group alone
	if len(groups) > 0 {
		mine := map[string]bool{}
		for _, g := range groups {
			mine[g] = true
		}
		other = func(g string) bool { return !mine[g] }
	}
	maps.DeleteFunc(old, func(g string, _ []msg.Message) bool { return other(g) })
	ms, err := fn(flat(old))
	if err != nil {
		return err
	}
	next := map[string][]msg.Message{}
	for _, m := range ms {
		g := msg.Field(m, n.Group)
		if other(g) {
			return refused(fmt.Sprintf("a change of %s gives a member of the group %q, which it did not name", name, g),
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
	for _, g := range slices.Sorted(maps.Keys(puts)) {
		if _, err := p.b.values.Put(groupKey(name, g), puts[g]); err != nil {
			return p.lost(err)
		}
		add(now, n, old[g], -1)
		add(now, n, next[g], 1)
	}
	for _, g := range slices.Sorted(maps.Keys(old)) {
		if len(next[g]) > 0 {
			continue
		}
		if err := p.b.values.Delete(groupKey(name, g)); err != nil {
			return p.lost(err)
		}
		add(now, n, old[g], -1)
	}
	if maps.Equal(was, now) && (was != nil || !known) {
		return nil
	}
	data, err := json.Marshal(head{now})
	if err != nil {
		return err
	}
	if _, err := p.b.values.Put(name, data); err != nil {
		return p.lost(err)
	}
	return nil
}

func (p *port) Count(name string) (sio.Value, error) {
	n, _, err := p.role(name, msg.KindValue, false)
	if err == nil {
		err = grouped(name, n)
	}
	if err != nil {
		return sio.Value{}, err
	}
	return p.count(name, n)
}

// count gives the value name with its counts and no member.
func (p *port) count(name string, n msg.Name) (sio.Value, error) {
	return p.each(name, func(m string) (sio.Value, error) {
		counts, err := p.counts(m)
		if err != nil {
			return sio.Value{}, err
		}
		if counts == nil {
			return p.value(m, n)
		}
		return sio.Value{Name: m, Counts: counts, Provided: true}, nil
	})
}

// counts gives the counts in the head of the set name; nil while no writer wrote it.
func (p *port) counts(name string) (map[string]int, error) {
	data, _, err := p.b.values.Get(name)
	if err != nil && !errors.Is(err, ErrNoKey) {
		return nil, p.lost(err)
	}
	return countsIn(data), nil
}

// countsIn gives the counts in the head entry data; nil for a seed entry.
func countsIn(data []byte) map[string]int {
	var h head
	_ = json.Unmarshal(data, &h) // no head: no writer
	return h.Counts
}

// members gives the members of the set name by group: of the groups given, or of every group for none.
func (p *port) members(name string, n msg.Name, groups []string) (map[string][]msg.Message, error) {
	entries := map[string][]byte{}
	if len(groups) == 0 {
		var err error
		if entries, err = p.b.values.Under(name); err != nil {
			return nil, p.lost(err)
		}
	}
	for _, g := range groups {
		data, _, err := p.b.values.Get(groupKey(name, g))
		if errors.Is(err, ErrNoKey) {
			continue
		}
		if err != nil {
			return nil, p.lost(err)
		}
		entries[g] = data
	}
	out := make(map[string][]msg.Message, len(entries))
	for _, data := range entries {
		ms, err := decodeValue(data, n.Type)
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
func add(counts map[string]int, n msg.Name, ms []msg.Message, by int) {
	for _, m := range ms {
		k := msg.Field(m, n.Count)
		if counts[k] += by; counts[k] <= 0 {
			delete(counts, k)
		}
	}
}
