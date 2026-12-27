package line

import (
	"regexp"
	"strings"
)

// FromPwsh gives a line of PowerShell as bash would have it, as far as the folders it works in go: slashes for
// backslashes, a backslash for the backtick, ${NAME} for $env:NAME and cd for Set-Location. The rest stays, so only Where
// and Scripts read it.
func FromPwsh(s string) string {
	s = strings.NewReplacer(`\`, "/", "`", `\`).Replace(s)
	s = pwshEnv.ReplaceAllString(s, "$${$1}")
	s = pwshOption.ReplaceAllStringFunc(s, strings.ToLower)
	return pwshMoves.ReplaceAllStringFunc(s, func(w string) string {
		i := strings.LastIndexAny(w, " \t\n;&|({") + 1
		word := map[string]string{"push-location": "pushd", "pushd": "pushd", "pop-location": "popd", "popd": "popd"}[strings.ToLower(w[i:])]
		if word == "" {
			word = "cd"
		}
		return w[:i] + word
	})
}

var (
	pwshEnv    = regexp.MustCompile(`(?i)\$env:(\w+)`)
	pwshOption = regexp.MustCompile(`(?i)\s-(path|literalpath)\b`)
	pwshMoves  = regexp.MustCompile(`(?i)(^|[\s;&|({])(set-location|push-location|pop-location|sl|chdir|cd|pushd|popd)\b`)
)
