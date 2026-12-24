package private

import (
	"regexp"
	"slices"
	"strings"
)

// The public list, ported from components/public-check/terms.toml of old SE. The patterns are written in RE2; a
// lookbehind of the old list is the `before` runes of a pattern.

// placeholderStarts are the starts of a name that is a placeholder, not a name.
func placeholderStarts() []string { return []string{"{", "%", "$", "*", "..."} }

// genericUsers and genericMachines are the generic names a profile path or a UNC path may hold.
func genericUsers() []string {
	return []string{"all", "default", "example", "me", "name", "public", "runner", "shared", "user", "username", "you",
		"yourname"}
}

func genericMachines() []string {
	return []string{"127.0.0.1", "computer", "host", "hostname", "localhost", "machine", "server", "servername",
		"wsl$", "wsl.localhost"}
}

// serviceEmails are the fixed addresses services write themselves; they name no person.
func serviceEmails() []string {
	return []string{"noreply@github.com", "noreply@anthropic.com"}
}

// notPlaceholder accepts a match whose name (group g) is no placeholder and no generic name.
func notPlaceholder(g int, generic []string) func([]string) bool {
	return func(groups []string) bool {
		name := groups[g]
		return !slices.Contains(generic, strings.ToLower(name)) &&
			!slices.ContainsFunc(placeholderStarts(), func(s string) bool { return strings.HasPrefix(name, s) })
	}
}

// exampleDomain is a domain under example.<tld>.
var exampleDomain = regexp.MustCompile(`^(?:[\w-]+\.)*example\.[a-z]+$`)

// personalEmail accepts an address that is no service address, no GitHub noreply address, no example address and
// not the git@ of an SSH remote.
func personalEmail(groups []string) bool {
	local, domain := strings.ToLower(groups[1]), strings.ToLower(groups[2])
	if local == "git" || domain == "users.noreply.github.com" || slices.Contains(serviceEmails(), local+"@"+domain) {
		return false
	}
	return !exampleDomain.MatchString(domain)
}

// The expressions of the public list.
var (
	winProfile  = regexp.MustCompile(`(?i)\b[a-z]:[\\/]+users[\\/]+([^\\/\s"'` + "`" + `<>|:;,()\[\]]+)`)
	unixProfile = regexp.MustCompile(`(?:/(?:home|Users)|(?i:(?:/mnt|/cygdrive)?/[a-z]/users))/([^\\/\s"'` + "`" + `<>|:;,()\[\]]+)`)
	// projectName is a project folder of a harness: the path of the project with a hyphen for each other sign.
	projectName = regexp.MustCompile(`[\\/]((?:[A-Za-z]-)?-(?:home|Users)-([^\\/\s"'` + "`" + `<>|:;,()\[\]-]+)[^\\/\s"'` + "`" + `<>|:;,()\[\]]*)`)
	email       = regexp.MustCompile(`(?i)([a-z0-9._%+-]+)@([a-z0-9-]+(?:\.[a-z0-9-]+)*\.[a-z]{2,})\b`)
	gheHost     = regexp.MustCompile(`(?i)(?:[a-z0-9-]+\.)+ghe\.com\b`)
	uncMachine  = regexp.MustCompile(`(?i)\\\\([a-z0-9][\w.$-]+)\\[\w$.-]`)
)

// The expressions of a secret: a token by its form, a key block, and the value that stands where a password or a token
// goes: in a header, after a flag, an assignment, or in a URL.
var (
	tokenForm = regexp.MustCompile(`\b(?:gh[oprsu]_\w{10,}|github_pat_\w{10,}|glpat-[\w-]{10,}|xox[a-z]-[\w-]{10,}|npm_[A-Za-z0-9]{20,}|hf_[A-Za-z0-9]{20,}|` +
		`(?:AKIA|ASIA)[A-Z0-9]{16}|AIza[\w-]{30,}|eyJ[\w-]{8,}\.[\w-]{8,}\.[\w-]*)`)
	skToken    = regexp.MustCompile(`\bsk-[\w-]{16,}`)
	keyBlock   = regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----(?:[\s\S]*?-----END [A-Z ]*PRIVATE KEY-----|[\s\S]*)`)
	authHeader = regexp.MustCompile(`(?i)\bauthorization["']?\s*[:=]\s*["']?(?:(?:bearer|basic|token|digest)\s+)?(` + value + `{6,})`)
	bearer     = regexp.MustCompile(`(?i)\bbearer\s+([\w.~+/=-]{12,})`)
	keyHeader  = regexp.MustCompile(`(?i)(?:key|token|secret|password)["']?:\s*["']?(` + value + `{12,})`)
	assigned   = regexp.MustCompile(`(?i)(?:password|passwd|secret|token|api[_-]?key|access[_-]?key)["']?=["']?([^\s"'&;|<\x60]{6,})`)
	flagged    = regexp.MustCompile(`(?i)--?(?:password|passwd|token|secret|api-?key)\s+["']?([^\s"'<\x60-]` + value + `{5,})`)
	urlLogin   = regexp.MustCompile(`://[^\s/:@"']*:([^\s/@"'<\x60]{3,})@`)
	userLogin  = regexp.MustCompile(`(?:^|\s)(?:-u|--user)[\s=]+["']?[^\s:"']+:(` + value + `{4,})`)
)

// value is a sign of a secret's value. A back-tick ends it, and so does the label of what is gone already.
const value = `[^\s"'<\x60]`

// withDigit accepts a match whose value (group g) is no placeholder and holds a digit: a word of prose holds none.
func withDigit(g int) func([]string) bool {
	return func(groups []string) bool {
		return strings.ContainsAny(groups[g], "0123456789") && notPlaceholder(g, nil)(groups)
	}
}

// publicPatterns gives the patterns of the public list, in its order.
func publicPatterns() []pattern {
	return []pattern{
		{label: "user-profile-path", re: winProfile, accept: notPlaceholder(1, genericUsers()), real: realUser(1)},
		{label: "user-profile-path", re: unixProfile, before: "_.~-" + letters(), accept: notPlaceholder(1, genericUsers()), real: realUser(1)},
		{label: "user-profile-path", re: projectName, group: 1, accept: notPlaceholder(2, genericUsers()), real: realUser(2)},
		{label: "email-address", re: email, before: "_.%+-" + letters(), accept: personalEmail, real: realEmail},
		{label: "enterprise-github-host", re: gheHost, before: "_.-" + letters(), real: notInTest},
		{label: LabelSecret, re: tokenForm, real: realKey},
		{label: LabelSecret, re: keyBlock, real: realBlock},
		{label: LabelSecret, re: skToken, accept: withDigit(0), real: realKey},
		{label: LabelSecret, re: authHeader, group: 1, accept: notPlaceholder(1, []string{"bearer", "basic", "digest"}), real: realValue(1)},
		{label: LabelSecret, re: bearer, group: 1, accept: withDigit(1), real: realValue(1)},
		{label: LabelSecret, re: keyHeader, group: 1, accept: withDigit(1), real: realValue(1)},
		{label: LabelSecret, re: assigned, group: 1, accept: notPlaceholder(1, nil), real: realValue(1)},
		{label: LabelSecret, re: flagged, before: letters(), group: 1, accept: notPlaceholder(1, nil), real: realValue(1)},
		{label: LabelSecret, re: urlLogin, group: 1, accept: notPlaceholder(1, nil), real: realValue(1)},
		{label: LabelSecret, re: userLogin, group: 1, real: realValue(1), accept: func(g []string) bool { // -u 1000:1000 is no login
			return strings.Trim(g[1], "0123456789") != "" && notPlaceholder(1, nil)(g)
		}},
		{label: "unc-machine-name", re: uncMachine, before: `\:/_` + letters(), accept: notPlaceholder(1, genericMachines()), real: notInTest},
	}
}

// letters are the word runes of the old lookbehinds (\w).
func letters() string {
	return "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
}
