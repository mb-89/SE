package delegation

import (
	"fmt"
	"sort"
)

// Python's difflib, as refresh reads a body's change: SequenceMatcher over lines (no junk function,
// autojunk on) and unified_diff with lineterm "", so the diff refresh prints is the one
// work_tickets.py printed, line for line.

type match struct{ a, b, size int }

type opcode struct {
	tag            byte // 'r' replace, 'd' delete, 'i' insert, 'e' equal
	i1, i2, j1, j2 int
}

type sequenceMatcher struct {
	a, b     []string
	b2j      map[string][]int
	popular  map[string]bool
	matching []match
}

func newMatcher(a, b []string) *sequenceMatcher {
	m := &sequenceMatcher{a: a, b: b, b2j: map[string][]int{}, popular: map[string]bool{}}
	for i, elt := range b {
		m.b2j[elt] = append(m.b2j[elt], i)
	}
	if n := len(b); n >= 200 {
		ntest := n/100 + 1
		for elt, idxs := range m.b2j {
			if len(idxs) > ntest {
				m.popular[elt] = true
			}
		}
		for elt := range m.popular {
			delete(m.b2j, elt)
		}
	}
	return m
}

func (m *sequenceMatcher) longest(alo, ahi, blo, bhi int) match {
	besti, bestj, bestsize := alo, blo, 0
	j2len := map[int]int{}
	for i := alo; i < ahi; i++ {
		newj2len := map[int]int{}
		for _, j := range m.b2j[m.a[i]] {
			if j < blo {
				continue
			}
			if j >= bhi {
				break
			}
			k := j2len[j-1] + 1
			newj2len[j] = k
			if k > bestsize {
				besti, bestj, bestsize = i-k+1, j-k+1, k
			}
		}
		j2len = newj2len
	}
	// No junk function, so nothing is junk to the extension: a popular element is only left out of
	// b2j (Python's bjunk is empty, its bpopular apart).
	for besti > alo && bestj > blo && m.a[besti-1] == m.b[bestj-1] {
		besti, bestj, bestsize = besti-1, bestj-1, bestsize+1
	}
	for besti+bestsize < ahi && bestj+bestsize < bhi && m.a[besti+bestsize] == m.b[bestj+bestsize] {
		bestsize++
	}
	return match{besti, bestj, bestsize}
}

func (m *sequenceMatcher) matchingBlocks() []match {
	if m.matching != nil {
		return m.matching
	}
	type span struct{ alo, ahi, blo, bhi int }
	queue := []span{{0, len(m.a), 0, len(m.b)}}
	var blocks []match
	for len(queue) > 0 {
		s := queue[len(queue)-1]
		queue = queue[:len(queue)-1]
		x := m.longest(s.alo, s.ahi, s.blo, s.bhi)
		if x.size > 0 {
			blocks = append(blocks, x)
			if s.alo < x.a && s.blo < x.b {
				queue = append(queue, span{s.alo, x.a, s.blo, x.b})
			}
			if x.a+x.size < s.ahi && x.b+x.size < s.bhi {
				queue = append(queue, span{x.a + x.size, s.ahi, x.b + x.size, s.bhi})
			}
		}
	}
	sort.Slice(blocks, func(i, j int) bool {
		if blocks[i].a != blocks[j].a {
			return blocks[i].a < blocks[j].a
		}
		if blocks[i].b != blocks[j].b {
			return blocks[i].b < blocks[j].b
		}
		return blocks[i].size < blocks[j].size
	})
	var merged []match
	i1, j1, k1 := 0, 0, 0
	for _, b := range blocks {
		if i1+k1 == b.a && j1+k1 == b.b {
			k1 += b.size
		} else {
			if k1 > 0 {
				merged = append(merged, match{i1, j1, k1})
			}
			i1, j1, k1 = b.a, b.b, b.size
		}
	}
	if k1 > 0 {
		merged = append(merged, match{i1, j1, k1})
	}
	merged = append(merged, match{len(m.a), len(m.b), 0})
	m.matching = merged
	return merged
}

func (m *sequenceMatcher) opcodes() []opcode {
	i, j := 0, 0
	var codes []opcode
	for _, b := range m.matchingBlocks() {
		var tag byte
		switch {
		case i < b.a && j < b.b:
			tag = 'r'
		case i < b.a:
			tag = 'd'
		case j < b.b:
			tag = 'i'
		}
		if tag != 0 {
			codes = append(codes, opcode{tag, i, b.a, j, b.b})
		}
		i, j = b.a+b.size, b.b+b.size
		if b.size > 0 {
			codes = append(codes, opcode{'e', b.a, i, b.b, j})
		}
	}
	return codes
}

func (m *sequenceMatcher) groupedOpcodes(n int) [][]opcode {
	codes := m.opcodes()
	if len(codes) == 0 {
		codes = []opcode{{'e', 0, 1, 0, 1}}
	}
	if codes[0].tag == 'e' {
		c := codes[0]
		codes[0] = opcode{'e', max(c.i1, c.i2-n), c.i2, max(c.j1, c.j2-n), c.j2}
	}
	if last := len(codes) - 1; codes[last].tag == 'e' {
		c := codes[last]
		codes[last] = opcode{'e', c.i1, min(c.i2, c.i1+n), c.j1, min(c.j2, c.j1+n)}
	}
	nn := n + n
	var groups [][]opcode
	var group []opcode
	for _, c := range codes {
		if c.tag == 'e' && c.i2-c.i1 > nn {
			group = append(group, opcode{'e', c.i1, min(c.i2, c.i1+n), c.j1, min(c.j2, c.j1+n)})
			groups = append(groups, group)
			group = nil
			c = opcode{'e', max(c.i1, c.i2-n), c.i2, max(c.j1, c.j2-n), c.j2}
		}
		group = append(group, c)
	}
	if len(group) > 0 && !(len(group) == 1 && group[0].tag == 'e') {
		groups = append(groups, group)
	}
	return groups
}

func formatRange(start, stop int) string {
	beginning := start + 1
	length := stop - start
	if length == 1 {
		return fmt.Sprint(beginning)
	}
	if length == 0 {
		beginning--
	}
	return fmt.Sprintf("%d,%d", beginning, length)
}

// unifiedDiff is difflib.unified_diff(a, b, from, to, lineterm="", n=n).
func unifiedDiff(a, b []string, from, to string, n int) []string {
	var lines []string
	started := false
	for _, group := range newMatcher(a, b).groupedOpcodes(n) {
		if !started {
			started = true
			lines = append(lines, "--- "+from, "+++ "+to)
		}
		first, last := group[0], group[len(group)-1]
		lines = append(lines, fmt.Sprintf("@@ -%s +%s @@", formatRange(first.i1, last.i2), formatRange(first.j1, last.j2)))
		for _, c := range group {
			if c.tag == 'e' {
				for _, line := range a[c.i1:c.i2] {
					lines = append(lines, " "+line)
				}
				continue
			}
			if c.tag == 'r' || c.tag == 'd' {
				for _, line := range a[c.i1:c.i2] {
					lines = append(lines, "-"+line)
				}
			}
			if c.tag == 'r' || c.tag == 'i' {
				for _, line := range b[c.j1:c.j2] {
					lines = append(lines, "+"+line)
				}
			}
		}
	}
	return lines
}
