// Package quote writes a text as a shell reads it.
package quote

import (
	"regexp"
	"strings"
)

// Word gives s as one word of a shell: as it is when it has only safe characters, else in single quotes.
func Word(s string) string {
	if s != "" && strings.Trim(s, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_./{}") == "" {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

var (
	webLogin = regexp.MustCompile(`(?i)(https?://)[^/@\s'"]+@`)
	password = regexp.MustCompile(`(://[^/@:\s'"]*):[^/@\s'"]*@`)
)

// NoLogin takes the sign-in out of the addresses in s: all of it for the web, where the name can be a token, and the password of any other.
func NoLogin(s string) string {
	return password.ReplaceAllString(webLogin.ReplaceAllString(s, "$1"), "$1@")
}
