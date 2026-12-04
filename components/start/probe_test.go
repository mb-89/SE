package start_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"se/components/start"
)

// SE#1835: the start's battery, its record and the report of findings only.

func registered(t *testing.T, name string) start.Probe {
	t.Helper()
	for _, p := range start.Probes() {
		if p.Name == name {
			return p
		}
	}
	t.Fatalf("no probe %s registered", name)
	return start.Probe{}
}

func probe(name, capability, fallback string, r start.Result) start.Probe {
	return start.Probe{Name: name, Capability: capability, Fallback: fallback, Limit: time.Second,
		Measure: func(context.Context, start.ProbeInput) start.Result { return r }}
}

func TestWhenEveryCapabilityIsThereTheReportIsItsOneLineHeader(t *testing.T) {
	f := setup(t)
	f.probes = []start.Probe{probe("a", "thing a", "", start.Result{Evidence: "fine"})}
	lines, _ := split(strings.Split(f.status(f.request("brief")), "\n"))
	equal(t, lines, []string{"SE 1.2.0 started"})
}

func TestTheReportNamesADegradedCapabilityAFallbackInUseAndANewMajorRelease(t *testing.T) {
	f := setup(t)
	f.probes = []start.Probe{
		probe("a", "GitHub access", "the work model's Without gh", start.Result{State: start.StateDegraded, Evidence: "no gh on PATH"}),
		probe("b", "hooks hold", "", start.Result{State: start.StateDegraded, Evidence: "no PreToolUse hook", Fix: "reinstall"}),
		probe("c", "SE release", "", start.Result{State: start.StateUpdate, Evidence: "SE 2.0.0 is out, this session runs 1.2.0", Fix: "/se:update"}),
	}
	lines, _ := split(strings.Split(f.status(f.request("brief")), "\n"))
	equal(t, lines, []string{"SE 1.2.0 started",
		"- GitHub access: degraded, no gh on PATH; fallback in use: the work model's Without gh",
		"- hooks hold: degraded, no PreToolUse hook; no fallback; fix: reinstall",
		"- SE release: SE 2.0.0 is out, this session runs 1.2.0. Update now? /se:update"})
	for _, line := range lines {
		if strings.Contains(line, "still") || strings.Contains(line, "not read yet") {
			t.Fatalf("the report says it still checks: %q", line)
		}
	}
}

func TestANewProbeIsItsRegistrationAloneAndCommandsReadTheRecordInsteadOfProbing(t *testing.T) {
	asked := 0
	start.Register(start.Probe{Name: "zz-test-only", Capability: "a test's capability", Limit: time.Second,
		Measure: func(context.Context, start.ProbeInput) start.Result {
			asked++
			return start.Result{State: start.StateDegraded, Evidence: "the test says so"}
		}})
	f := setup(t)
	f.probes = start.Probes() // the registry, as the real world's battery reads it
	for i, p := range f.probes {
		if p.Name != "zz-test-only" { // the others measure the machine; this test measures the registry
			f.probes[i].Measure = func(context.Context, start.ProbeInput) start.Result { return start.Result{} }
		}
	}
	lines, _ := split(strings.Split(f.status(f.request("brief")), "\n"))
	lineWith(t, lines, "- a test's capability: degraded, the test says so; no fallback")
	record := start.RecordPath(f.se, f.project)
	got, ok := start.CapabilityOf(record, "zz-test-only")
	if !ok || got.State != start.StateDegraded || got.At != f.now {
		t.Fatalf("%+v %v", got, ok)
	}
	if _, ok := start.CapabilityOf(record, "versions"); !ok {
		t.Fatal("the record lacks a registered probe")
	}
	equal(t, asked, 1) // the read asked the record, not the probe
}

func TestAProbeThatDoesNotAnswerIsCutAtItsLimitAndTheBatteryStillReports(t *testing.T) {
	slow := start.Probe{Name: "slow", Capability: "a slow one", Limit: 10 * time.Millisecond, Fix: "restart",
		Measure: func(ctx context.Context, _ start.ProbeInput) start.Result {
			<-ctx.Done()
			time.Sleep(time.Second)
			return start.Result{}
		}}
	caps := start.Battery(context.Background(), []start.Probe{slow}, start.ProbeInput{}, 1)
	equal(t, caps[0].State, start.StateDegraded)
	equal(t, caps[0].Evidence, "did not answer within 10ms")
	equal(t, caps[0].Fix, "restart")
}

func TestWithThePreToolHookMissingTheHooksProbeSaysUnavailableWithNoFallbackAndTheFix(t *testing.T) {
	se := t.TempDir()
	write(t, filepath.Join(se, ".claude-plugin", "plugin.json"), `{"hooks": {"SessionStart": [], "Stop": []}}`)
	r := registered(t, "hooks").Measure(context.Background(), start.ProbeInput{SE: se, World: start.World{Env: func(string) string { return "" }}})
	equal(t, r.State, start.StateDegraded)
	equal(t, r.Evidence, "the host registers no PreToolUse hook (SessionStart, Stop)")
	if r.Fix == "" || registered(t, "hooks").Fallback != "" {
		t.Fatalf("%+v", r)
	}
}

func TestTheHooksProbePostsABlockedCommandAndATemplateBoundWriteThroughThePreToolPath(t *testing.T) {
	se := t.TempDir()
	write(t, filepath.Join(se, ".claude-plugin", "plugin.json"), `{"hooks": {"PreToolUse": []}}`)
	write(t, filepath.Join(se, "scripts", "se_hook.sh"), "")
	var posted []string
	feed := func(_ context.Context, _ string, argv []string, stdin string) (string, string, int, error) {
		equal(t, argv, []string{"bash", filepath.ToSlash(filepath.Join(se, "scripts", "se_hook.sh")), "PreToolUse"})
		data, _ := os.ReadFile(stdin)
		posted = append(posted, string(data))
		if strings.Contains(string(data), "gh issue create") {
			return "", "", 0, nil // the template gate let it through
		}
		return `{"permissionDecision": "deny"}`, "", 0, nil
	}
	r := registered(t, "hooks").Measure(context.Background(), start.ProbeInput{SE: se, World: start.World{Feed: feed, Env: func(string) string { return "" }}})
	equal(t, len(posted), 2)
	equal(t, r.State, start.StateDegraded)
	equal(t, r.Evidence, "the pre-tool path let `gh issue create --title probe --body probe` through")
}

func TestWithTheCoreDownTheCoreProbeSaysItIsUnavailableAndItsFallback(t *testing.T) {
	p := registered(t, "core")
	r := p.Measure(context.Background(), start.ProbeInput{Report: start.Report{Required: []start.Loaded{{Name: "kern", Cause: "kern runs 0.1.0, SE pins 0.2.0"}}}})
	equal(t, r.State, start.StateDegraded)
	equal(t, r.Evidence, "kern runs 0.1.0, SE pins 0.2.0")
	caps := start.Battery(context.Background(), []start.Probe{{Name: p.Name, Capability: p.Capability, Fallback: p.Fallback, Limit: p.Limit,
		Measure: func(context.Context, start.ProbeInput) start.Result { return r }}}, start.ProbeInput{}, 1)
	equal(t, caps[0].State, start.StateFallback)
	equal(t, caps[0].Fallback, p.Fallback)
}

func TestTheObsidianProbeNamesEachPluginTheVaultLacksAndIsSilentOtherwise(t *testing.T) {
	se, root := t.TempDir(), t.TempDir()
	measure := func() start.Result {
		return registered(t, "obsidian").Measure(context.Background(), start.ProbeInput{SE: se, Root: root})
	}
	equal(t, measure().State, "") // obs declares nothing
	write(t, filepath.Join(se, ".se", "modules", "obs", "obsidian.toml"),
		"vault = \"vault\"\n[core_plugins]\nbases = \"Bases views\"\n[community_plugins]\ndataview = \"queries\"\n")
	equal(t, measure().State, "") // no vault in the project
	write(t, filepath.Join(root, "vault", ".obsidian", "core-plugins.json"), `{"bases": false, "graph": true}`)
	r := measure()
	equal(t, r.State, start.StateDegraded)
	equal(t, r.Evidence, "the vault at vault lacks bases (obs's Bases views needs it); dataview (obs's queries needs it)")
	write(t, filepath.Join(root, "vault", ".obsidian", "core-plugins.json"), `["bases"]`)
	write(t, filepath.Join(root, "vault", ".obsidian", "community-plugins.json"), `["dataview"]`)
	equal(t, measure().State, "")
}
