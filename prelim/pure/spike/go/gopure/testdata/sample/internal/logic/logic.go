// Package logic holds one function for each answer of gopure, and four ways to change its number without better code.
package logic

import (
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"sample/internal/io"
)

type box struct{ n []int }

func pureSum(l []int) int { // pure
	s := 0
	for _, x := range l {
		s += x
	}
	return s
}

func pureLocal(l []int) []int { // pure: it sorts its own copy
	c := slices.Clone(l)
	slices.Sort(c)
	b := &box{n: c}
	b.n[0]++
	return b.n
}

func pureLiteral(l []string) string { // pure: the literal writes a variable of the function
	var b strings.Builder
	add := func(s string) { b.WriteString(s) }
	for s := range slices.Values(l) {
		add(s)
	}
	return b.String()
}

func ownSort(l []int)       { slices.Sort(l) }           // own: writes its argument
func (b *box) ownSet(i int) { b.n[i] = 1 }               // own: writes its receiver
func ownNow() int64         { return time.Now().Unix() } // own: time
func ownDoor(f io.Files) int { // own: io
	b, _ := f.Read("x")
	return len(b)
}

func callsSort(l []int) int { ownSort(l); return l[0] } // calls: hands its own argument on
func callsOwnCopy(l []int) int { // pure: hands a copy to a function that writes it
	c := slices.Clone(l)
	ownSort(c)
	return c[0]
}
func callsDoor(f io.Files) int { return ownDoor(f) + 1 } // calls: io

func undecided(f func() int) int { return f() } // undecided: as pure as f

func pureGiven() int { return undecided(func() int { return 1 }) } // pure: f is known here

// The way 1: a memo makes a pure function impure for the count (a lock), and also each caller.
var (
	mu   sync.Mutex
	memo = map[string]int{}
)

func ownMemo(s string) int {
	mu.Lock()
	defer mu.Unlock()
	if n, ok := memo[s]; ok {
		return n
	}
	memo[s] = len(strings.Fields(s))
	return memo[s]
}
func callsMemo(s string) int { return ownMemo(s) }

// The way 2: the same read, handed in as a function, is undecided in place of impure.
func hidden(read func(string) ([]byte, error)) int { b, _ := read("x"); return len(b) }
func ownReal() int                                 { return hidden(os.ReadFile) }

// The way 3: a function cut into small pure ones raises the share by count, not by lines.
func one() int   { return 1 }
func two() int   { return 2 }
func three() int { return 3 }
