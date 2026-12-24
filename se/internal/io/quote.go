package io

import (
	"regexp"
	"strings"
	"unicode"
)

// Quote gives s as one word of a shell: as it is when it has only safe characters, else in single quotes.
func Quote(s string) string {
	if s != "" && strings.Trim(s, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_./{}") == "" {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// Word gives a name from outside as one word of a line that SE proposes: a branch, a remote, an ID. A usual name stays as it is, also one of a
// test (a_test.go::TestA) and a flag (-count=1), which Quote puts in quotes. It keeps a name that begins with - for what takes no other.
func Word(s string) string {
	usual := func(r rune) bool {
		return unicode.IsLetter(r) || unicode.IsDigit(r) || strings.ContainsRune("-_./:=+@", r)
	}
	if s != "" && s[0] != '@' && s[0] != '=' && !strings.ContainsFunc(s, func(r rune) bool { return !usual(r) }) {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// PathWord is Word for a file or a folder: one that begins with - gets ./, so that no program takes it for a flag.
func PathWord(p string) string {
	if strings.HasPrefix(p, "-") {
		p = "./" + p
	}
	return Word(p)
}

// Words gives each of the names as a Word, with a space between them.
func Words(names []string) string {
	out := make([]string, len(names))
	for i, n := range names {
		out[i] = Word(n)
	}
	return strings.Join(out, " ")
}

var (
	webLogin = regexp.MustCompile(`(?i)(https?://)[^/@\s'"]+@`)
	password = regexp.MustCompile(`(://[^/@:\s'"]*):[^/@\s'"]*@`)
)

// NoLogin takes the sign-in out of the addresses in s: all of it for the web, where the name can be a token, and the password of any other.
func NoLogin(s string) string {
	return password.ReplaceAllString(webLogin.ReplaceAllString(s, "$1"), "$1@")
}
