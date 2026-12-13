package clock_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"
	"time"

	"se/internal/hub/fakehub"
	sio "se/internal/io"
	. "se/internal/io/clock"
	"se/internal/msg"
	"se/internal/msg/kit"
)

// minuteSuite is the contract suite of clock/minute (verification.md, CL1: 3 tests). It runs on the fake clock
// always and on the real clock with SE_REAL=1. advance moves the clock; nil for the real clock, which skips the
// parts that need the minute to turn.
func minuteSuite(t *testing.T, c sio.Clock, advance func(time.Duration)) {
	t.Run("writes example 09:12", func(t *testing.T) {
		h := fakehub.New(t, "clock")
		before := Minute(c.Now())
		w, err := Start(c, h.Port())
		if err != nil {
			t.Fatalf("Start: %v", err)
		}
		defer w.Stop()
		after := Minute(c.Now())
		v := h.Read(Name)
		if !v.Provided || len(v.Messages) != 1 {
			t.Fatalf("the value after Start: provided %v, %d messages; want provided, 1 message", v.Provided, len(v.Messages))
		}
		s, ok := v.Messages[0].(*msg.State)
		if !ok {
			t.Fatalf("the value holds a %T, want *msg.State", v.Messages[0])
		}
		if got := s.Values["minute"]; s.Kind != "clock" || (got != before && got != after) {
			t.Fatalf("the value is kind %q, minute %v; want kind clock, minute %s", s.Kind, got, before)
		}
		kit.Sends(t, s, "state/09-12.yaml")
		h.Done()
	})
	t.Run("writes the default", func(t *testing.T) {
		h := fakehub.New(t, "clock")
		v := h.Read(Name)
		if v.Provided || len(v.Messages) != 0 {
			t.Fatalf("with no clock started: provided %v, %d messages; want the default, empty and not provided",
				v.Provided, len(v.Messages))
		}
		h.Done()
	})
	t.Run("writes within the invariant", func(t *testing.T) {
		h := fakehub.New(t, "clock")
		ready := make(chan string, 8)
		w, err := StartReady(c, h.Port(), func(m string) { ready <- m })
		if err != nil {
			t.Fatalf("Start: %v", err)
		}
		defer w.Stop()
		turns := 3
		if advance == nil {
			turns = 0
		}
		for i := 0; ; i++ {
			waitReady(t, ready)
			v := h.Read(Name)
			if len(v.Messages) != 1 {
				t.Fatalf("write %d: %d messages, want 1", i, len(v.Messages))
			}
			if err := Check(v.Messages[0]); err != nil {
				t.Fatalf("write %d breaks the invariant: %v", i, err)
			}
			if i == turns {
				break
			}
			advance(time.Minute)
		}
		h.Done()
	})
}

// waitReady waits for the writer to wait again; it fails the test after 5 s of real time.
func waitReady(t *testing.T, ready <-chan string) string {
	t.Helper()
	select {
	case m := <-ready:
		return m
	case <-time.After(5 * time.Second):
		t.Fatal("the writer did not wait again within 5 s")
		return ""
	}
}

// M5: the fake and the real clock pass the same contract suite.
func TestMinuteContractFake(t *testing.T) {
	f := NewFake(time.Date(2026, 12, 14, 9, 12, 41, 0, time.UTC))
	minuteSuite(t, f, f.Advance)
}

func TestMinuteContractReal(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	minuteSuite(t, Real{}, nil)
}

// M1 on the fake with the exact example value.
func TestMinuteExample(t *testing.T) {
	h := fakehub.New(t, "clock")
	w, err := Start(NewFake(time.Date(2026, 12, 14, 9, 12, 41, 0, time.UTC)), h.Port())
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	defer w.Stop()
	v := h.Read(Name)
	if len(v.Messages) != 1 {
		t.Fatalf("%d messages, want 1", len(v.Messages))
	}
	if s := v.Messages[0].(*msg.State); s.Values["minute"] != "2026-12-14T09:12Z" {
		t.Fatalf("minute %v, want 2026-12-14T09:12Z", s.Values["minute"])
	}
	h.Done()
}

// M6
func TestMinute(t *testing.T) {
	cet := time.FixedZone("CET", 3600)
	for _, c := range []struct {
		at   time.Time
		want string
	}{
		{time.Date(2026, 12, 14, 9, 12, 41, 0, time.UTC), "2026-12-14T09:12Z"},
		{time.Date(2026, 12, 14, 9, 12, 59, 999999999, time.UTC), "2026-12-14T09:12Z"},
		{time.Date(2026, 12, 14, 9, 13, 0, 0, time.UTC), "2026-12-14T09:13Z"},
		{time.Date(2026, 12, 14, 10, 12, 41, 0, cet), "2026-12-14T09:12Z"},
		{time.Date(2027, 1, 1, 0, 30, 0, 0, cet), "2026-12-31T23:30Z"},
	} {
		if got := Minute(c.at); got != c.want {
			t.Errorf("Minute(%v) = %q, want %q", c.at, got, c.want)
		}
		m := Message(c.at)
		if m.Type != "state" || m.V != 1 || m.Kind != "clock" || m.Values["minute"] != c.want {
			t.Errorf("Message(%v) = %+v, want a clock state with minute %s", c.at, m, c.want)
		}
	}
}

// M7
func TestMinutePushesAsItTurns(t *testing.T) {
	h := fakehub.New(t, "clock")
	f := NewFake(time.Date(2026, 12, 14, 9, 12, 41, 0, time.UTC))
	ready := make(chan string, 8)
	w, err := StartReady(f, h.Port(), func(m string) { ready <- m })
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	minute := func() any { return h.Read(Name).Messages[0].(*msg.State).Values["minute"] }
	if m := waitReady(t, ready); m != "2026-12-14T09:12Z" {
		t.Fatalf("first write %q", m)
	}
	f.Advance(18 * time.Second) // 09:12:59: no turn
	if got := minute(); got != "2026-12-14T09:12Z" {
		t.Fatalf("within the minute the value is %v", got)
	}
	select {
	case m := <-ready:
		t.Fatalf("a write within the minute: %s", m)
	default:
	}
	f.Advance(time.Second) // 09:13:00
	if m := waitReady(t, ready); m != "2026-12-14T09:13Z" || minute() != "2026-12-14T09:13Z" {
		t.Fatalf("after the turn: ready %s, value %v; want 2026-12-14T09:13Z", m, minute())
	}
	f.Advance(5 * time.Minute) // a jump: the next write carries the minute of now
	if m := waitReady(t, ready); m != "2026-12-14T09:18Z" {
		t.Fatalf("after a jump of 5 minutes: %s", m)
	}
	w.Stop()
	f.Advance(time.Minute)
	if got := minute(); got != "2026-12-14T09:18Z" {
		t.Fatalf("a stopped clock wrote %v", got)
	}
	h.Done()
}

// M8
func TestCheck(t *testing.T) {
	good := Message(time.Date(2026, 12, 14, 9, 12, 41, 0, time.UTC))
	if err := Check(good); err != nil {
		t.Fatalf("a right message fails: %v", err)
	}
	for name, m := range map[string]msg.Message{
		"another kind":     &msg.State{Stamp: good.Stamp, Kind: "status", Values: map[string]any{"minute": "2026-12-14T09:12Z"}},
		"no minute":        &msg.State{Stamp: good.Stamp, Kind: "clock", Values: map[string]any{}},
		"seconds":          &msg.State{Stamp: good.Stamp, Kind: "clock", Values: map[string]any{"minute": "2026-12-14T09:12:41Z"}},
		"another zone":     &msg.State{Stamp: good.Stamp, Kind: "clock", Values: map[string]any{"minute": "2026-12-14T09:12+01:00"}},
		"not text":         &msg.State{Stamp: good.Stamp, Kind: "clock", Values: map[string]any{"minute": 1}},
		"another type":     &msg.Answer{},
		"a broken message": &msg.State{Stamp: good.Stamp, Kind: "clock"},
	} {
		if err := Check(m); err == nil {
			t.Errorf("%s: Check passed", name)
		}
	}
}

// wallClock are the calls of package time that read the wall clock or wait.
var wallClock = []string{"Now", "Since", "Until", "Sleep", "After", "Tick", "NewTimer", "NewTicker", "AfterFunc"}

// wallClockCalls gives each call of the file's source that reads the wall clock or waits.
func wallClockCalls(t *testing.T, name string, src any) []string {
	t.Helper()
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, name, src, 0)
	if err != nil {
		t.Fatalf("parse %s: %v", name, err)
	}
	timePkg := ""
	for _, im := range f.Imports {
		if strings.Trim(im.Path.Value, `"`) == "time" {
			timePkg = "time"
			if im.Name != nil {
				timePkg = im.Name.Name
			}
		}
	}
	var got []string
	ast.Inspect(f, func(n ast.Node) bool {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		if id, ok := sel.X.(*ast.Ident); ok && timePkg != "" && id.Name == timePkg {
			for _, w := range wallClock {
				if sel.Sel.Name == w {
					got = append(got, fs.Position(sel.Pos()).String()+" time."+w)
				}
			}
		}
		return true
	})
	return got
}

// M4: the card's "the pure core reads no wall clock".
func TestCoreReadsNoWallClock(t *testing.T) {
	if got := wallClockCalls(t, "minute.go", nil); len(got) > 0 {
		t.Fatalf("the pure core reads the wall clock: %v", got)
	}
	planted := "package clock\nimport t2 \"time\"\nfunc x() string { return t2.Now().String() }\n"
	if got := wallClockCalls(t, "planted.go", planted); len(got) != 1 {
		t.Fatalf("the scan missed a planted call: %v", got)
	}
}
