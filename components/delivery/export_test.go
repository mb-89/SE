// se:template se/go-package 1.0.0

package delivery

import (
	"context"
	"io"
	"se/components/start"
	"time"

	"se/components/delegation"
	publiccheck "se/components/public-check"
)

// ParseLease is the godmode lease line parseLease reads from a lease ref's commit.
var ParseLease = parseLease

// ForgetGh forgets which gh reaches GitHub, as a new process would, for a test that puts its own on
// PATH.
func ForgetGh() {
	ghMu.Lock()
	ghChecked = map[string]error{}
	ghMu.Unlock()
	stopGhMu.Lock()
	stopGhUnusableAt = time.Time{}
	stopGhMu.Unlock()
}

// StopClock makes now the stop check's clock, until the returned restore.
func StopClock(now func() time.Time) (restore func()) {
	before := stopClock
	stopClock = now
	return func() { stopClock = before }
}

// StopGhUsable is the stop check's word on gh: a refusal held a minute, a pass for the process.
func StopGhUsable() bool { return stopGhUsable(context.Background(), nil) }

// StopGhUnusableFor is how long the stop check trusts a gh it found unusable.
const StopGhUnusableFor = stopGhUnusableFor

// ClaimedFilesFail makes the stop check's check of the claimed files fail with err, until the
// returned restore.
func ClaimedFilesFail(err error) (restore func()) {
	before := claimedFiles
	claimedFiles = func(context.Context, string) (string, error) { return "", err }
	return func() { claimedFiles = before }
}

// StopCount is the refusals in a row the stop check counted in the checkout root.
func StopCount(root string) int { return stopCount(root) }

// StopRefusals is se.toml `[stop] refusals` of root.
func StopRefusals(root string) (int, error) { return stopRefusals(root) }

// TranscriptCheckout is the checkout the transcript at path says a worker sub-agent works in.
func TranscriptCheckout(path string) string {
	return subagentCheckout(context.Background(), delegation.O("agent_transcript_path", path))
}

// NoWait makes a poll's wait return at once, noting each, until the returned restore.
func NoWait(waited *[]int) (restore func()) {
	before := wait
	wait = func(d time.Duration) { *waited = append(*waited, int(d.Seconds())) }
	return func() { wait = before }
}

// AnswerREST answers the issue rule's GETs of GitHub's REST API with get, until the returned
// restore.
func AnswerREST(get RESTGet) (restore func()) {
	before := restGet
	restGet = get
	return func() { restGet = before }
}

// UseRelay makes r kern's relay of every checkout (nil: none), until the returned restore.
func UseRelay(r Relay) (restore func()) {
	before := relayFor
	relayFor = func(context.Context, string) Relay { return r }
	return func() { relayFor = before }
}

// StartCoreWith makes start how deliver starts the core of a checkout where none runs, until the
// returned restore.
func StartCoreWith(start func(root string) error) (restore func()) {
	before := startCore
	startCore = start
	return func() { startCore = before }
}

// realCoreFor is the core of a checkout as deliver finds or starts it, before any test sets one.
var realCoreFor = coreFor

// UseRealCore makes deliver find or start the core of a checkout as it does outside tests, until
// the returned restore.
func UseRealCore() (restore func()) {
	before := coreFor
	coreFor = realCoreFor
	return func() { coreFor = before }
}

// UseCore makes core the core that serves every checkout (nil: none), until the returned restore.
func UseCore(core Core) (restore func()) {
	before := coreFor
	coreFor = func(context.Context, string) Core { return core }
	return func() { coreFor = before }
}

// DefaultReleaseKind is the release kind field-report --draft proposes.
func DefaultReleaseKind(branch, issueBody string, version *[3]int) string {
	return defaultReleaseKind(branch, issueBody, version)
}

// PlatformLegs are the kern-platforms legs the CI of the checkout at root runs.
func PlatformLegs(root string) []string { return platformLegs(root) }

// PlatformScripts are SE's start and hook scripts with their tests, which kern-platforms runs.
func PlatformScripts() []string { return platformScripts }

// CheckPublic answers the public check with check, until the returned restore.
func CheckPublic(check func(o *publiccheck.Options, out io.Writer) int) (restore func()) {
	before := publicCheck
	publicCheck = check
	return func() { publicCheck = before }
}

// SuitePassedFirst has deliver's suite check see a passing suite verdict that record writes on
// the tree it judges, the merged one, until the returned restore.
func SuitePassedFirst(record func()) (restore func()) {
	before := requireSuite
	requireSuite = func(ctx context.Context, root string) error {
		record()
		return RequireSuiteVerdict(ctx, root)
	}
	return func() { requireSuite = before }
}

// SuiteUnrecorded has deliver's suite check see only the verdicts recorded, until the returned
// restore.
func SuiteUnrecorded() (restore func()) {
	before := requireSuite
	requireSuite = RequireSuiteVerdict
	return func() { requireSuite = before }
}

// VerdictKey is a verdict's file name without .json (verdicts.py `key`).
var VerdictKey = verdictKey

// In every test the SE that runs is the newest release, unless the test answers otherwise
// (UseLanding): the comparison reads the remote's tags, which no test reaches.
func init() {
	landingOf = func(context.Context, string, string) start.Landing {
		v := start.Version{24, 0, 0}
		return start.Landing{Installed: &v, Newest: &v}
	}
}

// UseLanding answers the comparison of the SE that runs with its newest release by landing.
func UseLanding(landing func(ctx context.Context, se, root string) start.Landing) func() {
	before := landingOf
	landingOf = landing
	return func() { landingOf = before }
}

// Guard is the landing's guard: the names the field report names, or its refusal.
func Guard(ctx context.Context, root, branch, report string) ([]string, error) {
	return guard(ctx, root, branch, report)
}

// DeletedAuthoredSentences is each authored sentence branch removes, as `<path>: <sentence>`.
func DeletedAuthoredSentences(root, branch string) ([]string, error) {
	places, err := deletedAuthoredPlaces(context.Background(), root, branch)
	var out []string
	for _, p := range places {
		out = append(out, p.path+": "+p.name)
	}
	return out, err
}

// AuthoredSentences are the sentences of authored text, as the guard splits them.
var AuthoredSentences = authoredSentences

// ModuleURL is moduleURL, for its test.
var ModuleURL = moduleURL

// AuthoredText is authoredText, for its test.
var AuthoredText = authoredText
