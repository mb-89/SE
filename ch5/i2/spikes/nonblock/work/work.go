package work

import (
	"encoding/json"
	"sort"
	"strings"
)

// Msg is a typical bus message: an item with fields.
type Msg struct {
	ID     string            `json:"id"`
	Kind   string            `json:"kind"`
	Title  string            `json:"title"`
	Fields map[string]string `json:"fields"`
	Links  []string          `json:"links"`
}

// Handle decodes a request, does some element work, encodes an answer.
func Handle(in []byte) []byte {
	var m Msg
	if err := json.Unmarshal(in, &m); err != nil {
		return []byte(`{"error":"bad"}`)
	}
	keys := make([]string, 0, len(m.Fields))
	for k := range m.Fields {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for _, k := range keys {
		b.WriteString(strings.ToUpper(k))
		b.WriteString("=")
		b.WriteString(m.Fields[k])
		b.WriteString(";")
	}
	m.Title = b.String()
	sort.Strings(m.Links)
	out, _ := json.Marshal(m)
	return out
}

// Compute is pure CPU work: a sieve.
func Compute(n int) int {
	s := make([]bool, n)
	c := 0
	for i := 2; i < n; i++ {
		if !s[i] {
			c++
			for j := i * 2; j < n; j += i {
				s[j] = true
			}
		}
	}
	return c
}

func Sample() []byte {
	m := Msg{ID: "IT-0042", Kind: "requirement", Title: "x", Fields: map[string]string{}, Links: nil}
	for i := 0; i < 20; i++ {
		m.Fields["field"+string(rune('a'+i))] = strings.Repeat("value ", 5)
		m.Links = append(m.Links, "IT-"+string(rune('z'-i)))
	}
	b, _ := json.Marshal(m)
	return b
}

// Spin is pure CPU work in small steps: n rounds of a mix function. It gives the new state.
// A long job is Spin over many rounds; a chunked job calls Spin with a slice of the rounds.
func Spin(state uint64, n uint64) uint64 {
	for i := uint64(0); i < n; i++ {
		state ^= state << 13
		state ^= state >> 7
		state ^= state << 17
		state += i
	}
	return state
}
