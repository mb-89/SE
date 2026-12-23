// Package again counts the starts of a hub that starts again by itself, in its environment.
package again

import (
	"slices"
	"strconv"
	"strings"
	"time"
)

// The variables of a hub that starts again by itself.
const (
	// WhyEnv says why; the hub tells it as a finding.
	WhyEnv = "SE_HUB_WHY"
	// TimesEnv holds the times of the last starts of this kind, as Unix seconds.
	TimesEnv = "SE_HUB_AGAIN"
)

// Window is the time in which Most starts or faults are too many.
const (
	Window = time.Minute
	Most   = 3
)

// Env gives the environment of a hub that starts again by itself at now because of why. false: it did so three
// times within a minute, so another start would not help.
func Env(env []string, why string, now time.Time) ([]string, bool) {
	var past []string
	out := slices.DeleteFunc(slices.Clone(env), func(kv string) bool {
		if v, ok := strings.CutPrefix(kv, TimesEnv+"="); ok {
			for _, at := range strings.Split(v, ",") {
				if n, err := strconv.ParseInt(at, 10, 64); err == nil && now.Sub(time.Unix(n, 0)) < Window {
					past = append(past, at)
				}
			}
			return true
		}
		return strings.HasPrefix(kv, WhyEnv+"=")
	})
	if len(past) >= Most {
		return env, false
	}
	past = append(past, strconv.FormatInt(now.Unix(), 10))
	return append(out, WhyEnv+"="+why, TimesEnv+"="+strings.Join(past, ",")), true
}
