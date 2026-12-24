package line

import (
	"regexp"
	"strings"

	"se/internal/sentinel/shell"
)

// FromPwsh gives a line of PowerShell as bash would have it, as far as the reader needs it: slashes for backslashes, a backslash for the
// backtick, ${NAME} for $env:NAME, $(...) for a value in brackets, cd for Set-Location, rm for Remove-Item and mv for Move-Item. The rest stays: a cmdlet that writes a file, such
// as Set-Content, is none that the reader knows, and the look after the call finds what it did to the settings.
func FromPwsh(s string) string {
	s = strings.NewReplacer(`\`, "/", "`", `\`).Replace(s)
	s = pwshEnv.ReplaceAllString(s, "$${$1}")
	s = pwshOption.ReplaceAllStringFunc(s, strings.ToLower)
	s = pwshValue.ReplaceAllStringFunc(s, func(w string) string { // cp a (New-TemporaryFile): a command gives the value
		if shell.OneOf("if elseif while until for foreach switch return param", strings.ToLower(strings.Fields(w)[0])) {
			return w
		}
		return w[:len(w)-1] + "$("
	})
	s = pwshTakes.ReplaceAllStringFunc(s, func(w string) string {
		m := pwshTakes.FindStringSubmatch(w)
		if shell.OneOf("move-item mi move mv", strings.ToLower(m[2])) {
			return m[1] + "mv" + pwshWords.ReplaceAllString(m[3], " ")
		}
		return m[1] + "rm" + m[3]
	})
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
	pwshValue  = regexp.MustCompile(`[^\s;&|(){}=]+[ \t]+\(`)
	pwshTakes  = regexp.MustCompile(`(?i)(^|[\s;&|({])(remove-item|ri|rd|del|erase|rmdir|move-item|mi|move|mv)((?:\s[^;&|\n]*)|$)`)
	pwshWords  = regexp.MustCompile(`(?i)\s-(path|literalpath|destination|force|passthru)\b`)
	pwshMoves  = regexp.MustCompile(`(?i)(^|[\s;&|({])(set-location|push-location|pop-location|sl|chdir|cd|pushd|popd)\b`)
)
