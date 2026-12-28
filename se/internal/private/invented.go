package private

import (
	"path"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/net/publicsuffix"
)

// This file tells an invented value from one that can be real, for a check that stops a send (Send). A guard that stops for
// invented names gets switched off. A report loses nothing when an invented name goes too, so Scrub does not ask here.

// judge says whether a match counts. Its groups are those of the match, and soft is a text of a test or an example.
type judge func(groups []string, soft bool) bool

// testFile matches the path of a test, of its data and of an example.
var testFile = regexp.MustCompile(`(?:^|/)(?:(?:tests?|__tests__|testdata|specs?|fixtures?|examples?|golden)/|(?:test|example)s?[_.-][^/]*$|conftest\.py$)|(?i:[_.-](?:tests?|spec|golden|examples?)\.[^/]+$)|[A-Za-z0-9]Tests?\.[a-z]+$`)

// Mild says whether the file p is a test, its data or an example: its names and passwords are made up.
func Mild(p string) bool { return testFile.MatchString(path.Clean(p)) }

// reserved matches a domain that nobody can own (RFC 2606). localNet is an end that a company or a home uses for its own net:
// those of RFC 6762, appendix G. Each other end must be one of the Internet, or it is a file or a piece of code.
var (
	reserved = regexp.MustCompile(`(?:^|\.)(?:test|example|invalid|localhost|example\.[a-z]+)$`)
	localNet = regexp.MustCompile(`\.(?:local|intranet|internal|private|corp|home|lan)$`)
)

// nobody matches the name of an address of an office, and of no person. madeUp matches a value that stands for one.
var (
	nobody = regexp.MustCompile(`(?i)^(?:abuse|admin|contact|hello|info|no-?reply|postmaster|security|support|webmaster)$`)
	madeUp = regexp.MustCompile(`(?i)^(?:admin|change_?me|dummy|example|password|postgres|root|secret|test|xxx+)[0-9!]*$|^(?:your|my|some)[_-]|[_-]here$`)
)

// realEmail counts an address that a person can have.
func realEmail(g []string, soft bool) bool {
	local, domain := g[1], strings.ToLower(g[2])
	if soft || len(local) == 1 || nobody.MatchString(local) || strings.HasPrefix(local, "-") || reserved.MatchString(domain) {
		return false
	}
	end, known := publicsuffix.PublicSuffix(domain)
	return known || strings.Contains(end, ".") || localNet.MatchString(domain)
}

// realUser counts the folder of a person: no single letter, and no dot at its start. In a test it counts only the person of this
// computer, whose name me gives.
func realUser(group int, me string) judge {
	return func(g []string, soft bool) bool {
		name := g[group]
		if len(name) == 1 || strings.HasPrefix(name, ".") {
			return false
		}
		return !soft || strings.EqualFold(name, me)
	}
}

// notInTest counts each match but those of a test.
func notInTest(_ []string, soft bool) bool { return !soft }

// realKey counts a token of a known form in each file, unless its signs are not random.
func realKey(g []string, _ bool) bool {
	key := g[0]
	if i := strings.IndexAny(key, "_-"); i > 0 && i < longPrefix {
		return random(key[i+1:])
	}
	return random(key[min(4, len(key)):])
}

// longPrefix is longer than each start of a known form (github_): a _ or - further on is a sign of the token itself.
const longPrefix = 8

// keyBody is a line of a key block.
var keyBody = regexp.MustCompile(`[A-Za-z0-9+/=]{32,}`)

// realBlock counts a key block with a key in it.
func realBlock(g []string, _ bool) bool {
	return slices.ContainsFunc(keyBody.FindAllString(g[0], -1), func(s string) bool { return strings.ContainsAny(s, "0123456789") && random(s) })
}

// The values that are code and no secret: the name of a place in the data (options.password), a call or another piece with a bracket, and a name that says what
// it holds (access_token).
var (
	codePlace = regexp.MustCompile(`^[A-Za-z_]+(?:\[\w*\])?(?:\??\.(?:[A-Za-z_]+|\d{1,4})(?:-(?:[A-Za-z_]+|\d{1,4}))*(?:\[\w*\])?)+[,;)\]}]*$`)
	codeCall  = regexp.MustCompile(`^[&*\[\]]*[A-Za-z_][\w.]*[({\[]`)
	codeName  = regexp.MustCompile(`^[A-Za-z_]*(?:(?i:pass|passwd|password|pwd|secret|token)|(?:^|_)(?i:key)|Key)[,;)\]}]*$`)
)

// longToken is the length from which a random value counts in a test too: no person thinks up one.
const longToken = 20

// realValue counts the value of a password or a token, in group g. A long one must be random; in a test a short one is made up.
func realValue(group int) judge {
	return func(g []string, soft bool) bool {
		v := g[group]
		if madeUp.MatchString(v) || codePlace.MatchString(v) || codeCall.MatchString(v) || codeName.MatchString(v) {
			return false
		}
		if len(v) >= longToken {
			return random(v) && (!soft || strings.ContainsAny(v, "0123456789"))
		}
		return !soft
	}
}

// realHeader is realValue for a field. A field that is called key alone, as in the cache of a build, holds a secret only when its value
// is a long random one.
func realHeader(g []string, soft bool) bool {
	field := strings.ToLower(g[0])
	if g[1] == "" && strings.HasPrefix(field, "key") && len(g[2]) < longToken {
		return false
	}
	return realValue(2)(g, soft)
}

// random says whether the signs of s can be random: it holds enough different ones, it repeats no piece from its start to its
// end, its signs do not follow each other as in abc or 123, and it does not call itself an example.
func random(s string) bool {
	if strings.Contains(strings.ToLower(s), "example") {
		return false
	}
	var signs []byte
	seen := map[byte]bool{}
	steps := 0
	for i := range len(s) {
		c := s[i]
		if !strings.ContainsRune(letters(), rune(c)) {
			continue
		}
		if n := len(signs); n > 0 && (c == signs[n-1] || c == signs[n-1]+1) {
			steps++
		}
		signs = append(signs, c)
		seen[c] = true
	}
	if len(seen) < min(7, (len(signs)+1)/2+1) || 2*steps >= len(signs) {
		return false
	}
	for piece := 1; piece <= len(signs)/3; piece++ {
		if string(signs[piece:]) == string(signs[:len(signs)-piece]) {
			return false
		}
	}
	return true
}
