package delivery

import (
	"context"
	"time"
)

var contextBackground = context.Background

// ForgetGh forgets which gh reaches GitHub, as a new process would, for a test that puts its own on
// PATH.
func ForgetGh() {
	ghMu.Lock()
	defer ghMu.Unlock()
	ghChecked = map[string]error{}
}

// DeletedAuthoredSentences is each authored sentence branch removes, as `<path>: <sentence>`.
func DeletedAuthoredSentences(root, branch string) ([]string, error) {
	places, err := deletedAuthoredPlaces(contextBackground(), root, branch)
	var out []string
	for _, p := range places {
		out = append(out, p.path+": "+p.name)
	}
	return out, err
}

// ModuleURL is moduleURL, for its test.
var ModuleURL = moduleURL

// AuthoredText is authoredText, for its test.
var AuthoredText = authoredText

// NoWait makes a poll's wait return at once, noting each, until the returned restore.
func NoWait(waited *[]int) (restore func()) {
	before := wait
	wait = func(d time.Duration) { *waited = append(*waited, int(d.Seconds())) }
	return func() { wait = before }
}
