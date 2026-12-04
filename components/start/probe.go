package start

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

// The start's battery (docs/boot.md "The battery", work issue SE#1835): every registered probe
// measures one capability of the session's environment, all at once and before the report, each
// within its own limit and all within BatteryLimit. The report shows what they found only where
// there is something to do; the record keeps every result for the commands of the session.

// BatteryLimit bounds the whole battery: a probe still running then counts as not answered.
const BatteryLimit = 2 * time.Second

// The states a probe finds; only StateAvailable says nothing in the report.
const (
	StateAvailable = "available" // the capability is there
	StateFallback  = "fallback"  // missing, and the session uses its fallback
	StateDegraded  = "degraded"  // missing, with no fallback: the fix is the person's or the session's
	StateUpdate    = "update"    // a new major release is out: the person decides whether to update
)

// Probe is one registered probe: its name, the capability it measures, the fallback where one
// exists, its time limit, and what measures it.
type Probe struct {
	Name, Capability, Fallback, Fix string
	Limit                           time.Duration
	Measure                         func(ctx context.Context, in ProbeInput) Result
}

// ProbeInput is what a probe reads: the start's report so far, SE's root and the project.
type ProbeInput struct {
	Report   Report
	SE, Root string
	World    World
	Binary   string // the session's se binary, "" for none
}

// Result is what a probe measured: its state, the evidence and the fix where it is missing.
type Result struct{ State, Evidence, Fix string }

// Capability is one probe's line of the record: the probe, its capability, what it found and
// when.
type Capability struct {
	Name       string  `json:"name"`
	Capability string  `json:"capability"`
	State      string  `json:"state"`
	Evidence   string  `json:"evidence"`
	Fallback   string  `json:"fallback,omitempty"`
	Fix        string  `json:"fix,omitempty"`
	At         float64 `json:"at"`
}

var (
	registryMu sync.Mutex
	registry   []Probe
)

// Register adds a probe to the battery: a new probe is its registration alone, with no edit to
// the battery or the report.
func Register(p Probe) {
	registryMu.Lock()
	defer registryMu.Unlock()
	registry = append(registry, p)
}

// Probes are the registered probes in name order.
func Probes() []Probe {
	registryMu.Lock()
	defer registryMu.Unlock()
	out := append([]Probe(nil), registry...)
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Battery runs every probe at once, each within its limit and all within BatteryLimit, and
// answers their capabilities in the probes' order.
func Battery(ctx context.Context, probes []Probe, in ProbeInput, now float64) []Capability {
	ctx, cancel := context.WithTimeout(ctx, BatteryLimit)
	defer cancel()
	out := make([]Capability, len(probes))
	var wg sync.WaitGroup
	for i, p := range probes {
		wg.Add(1)
		go func(i int, p Probe) {
			defer wg.Done()
			limit := p.Limit
			if limit <= 0 || limit > BatteryLimit {
				limit = BatteryLimit
			}
			pctx, pcancel := context.WithTimeout(ctx, limit)
			defer pcancel()
			done := make(chan Result, 1)
			go func() { done <- p.Measure(pctx, in) }()
			var r Result
			select {
			case r = <-done:
			case <-pctx.Done():
				r = Result{State: StateDegraded, Evidence: "did not answer within " + limit.String(), Fix: p.Fix}
			}
			if r.State == "" {
				r.State = StateAvailable
			}
			fallback := ""
			if r.State == StateFallback || r.State == StateDegraded {
				fallback = p.Fallback
				if fallback != "" && r.State == StateDegraded {
					r.State = StateFallback
				}
			}
			out[i] = Capability{Name: p.Name, Capability: p.Capability, State: r.State, Evidence: r.Evidence,
				Fallback: fallback, Fix: r.Fix, At: now}
		}(i, p)
	}
	wg.Wait()
	return out
}

// RecordPath is where the start keeps the battery's record: the runtime folder of the checkout
// the core stands for (kernRoot), so the session's commands read it there.
func RecordPath(se, root string) string {
	return filepath.Join(kernRoot(se, root), ".se", ".runtime", "capabilities.json")
}

// WriteRecord keeps the battery's capabilities at path; a failure to write it fails no start.
func WriteRecord(path string, caps []Capability) error {
	data, err := json.MarshalIndent(map[string]any{"capabilities": caps}, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

// ReadRecord is the record the session's start kept at path, nil where there is none: a command
// asks it for a capability instead of probing again.
func ReadRecord(path string) []Capability {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var record struct {
		Capabilities []Capability `json:"capabilities"`
	}
	if json.Unmarshal(data, &record) != nil {
		return nil
	}
	return record.Capabilities
}

// CapabilityOf is the named probe's capability in the record at path; ok false where the record
// holds none.
func CapabilityOf(path, name string) (Capability, bool) {
	for _, c := range ReadRecord(path) {
		if c.Name == name {
			return c, true
		}
	}
	return Capability{}, false
}

// Finding is what the report says of a capability that is not available: its evidence and its
// fallback, or that it has none and the fix; or a new major release and the question whether to
// update. "" for one that is available.
func Finding(c Capability) string {
	switch c.State {
	case StateAvailable:
		return ""
	case StateUpdate:
		return c.Evidence + ". Update now? " + c.Fix
	case StateFallback:
		return "degraded, " + c.Evidence + "; fallback in use: " + c.Fallback + withFix(c.Fix)
	}
	return "degraded, " + c.Evidence + "; no fallback" + withFix(c.Fix)
}

func withFix(fix string) string {
	if fix == "" {
		return ""
	}
	return "; fix: " + fix
}
