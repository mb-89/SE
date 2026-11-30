// se:template se/go-package 1.0.0

package delivery

import (
	"context"
	"io"
	"time"

	publiccheck "se/components/public-check"
)

// ForgetGh forgets which gh reaches GitHub, as a new process would, for a test that puts its own on
// PATH.
func ForgetGh() {
	ghMu.Lock()
	defer ghMu.Unlock()
	ghChecked = map[string]error{}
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

// UseStep makes step the GitHub step of every call deliver runs in (nil: none), until the returned
// restore.
func UseStep(step Step) (restore func()) {
	before := stepFor
	stepFor = func(context.Context, string) Step { return step }
	return func() { stepFor = before }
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
