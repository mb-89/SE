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
	return []string{"all", "default", "example", "me", "name", "public", "shared", "user", "username", "you",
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
		for _, s := range placeholderStarts() {
			if strings.HasPrefix(name, s) {
				return false
			}
		}
		return !slices.Contains(generic, strings.ToLower(name))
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
	unixProfile = regexp.MustCompile(`/(?:home|Users)/([^\\/\s"'` + "`" + `<>|:;,()\[\]]+)`)
	email       = regexp.MustCompile(`(?i)([a-z0-9._%+-]+)@([a-z0-9-]+(?:\.[a-z0-9-]+)*\.[a-z]{2,})\b`)
	gheHost     = regexp.MustCompile(`(?i)(?:[a-z0-9-]+\.)+ghe\.com\b`)
	uncMachine  = regexp.MustCompile(`(?i)\\\\([a-z0-9][\w.$-]+)\\[\w$.-]`)
)

// publicPatterns gives the patterns of the public list, in its order.
func publicPatterns() []pattern {
	return []pattern{
		{label: "user-profile-path", re: winProfile, accept: notPlaceholder(1, genericUsers())},
		{label: "user-profile-path", re: unixProfile, before: "_.~:-" + letters(), accept: notPlaceholder(1, genericUsers())},
		{label: "email-address", re: email, before: "_.%+-" + letters(), accept: personalEmail},
		{label: "enterprise-github-host", re: gheHost, before: "_.-" + letters()},
		{label: "unc-machine-name", re: uncMachine, before: `\:/_` + letters(), accept: notPlaceholder(1, genericMachines())},
	}
}

// letters are the word runes of the old lookbehinds (\w).
func letters() string {
	return "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
}
