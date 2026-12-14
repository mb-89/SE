package filter

import "unicode"

// Box reads the text of a search box: a Bases statement when the text has a Bases operator or call, else the short
// form (design input B4). Quoted texts and /patterns/ are skipped when the form is chosen.
func Box(text string) (Node, error) {
	if looksBases([]rune(text)) {
		return Parse(text)
	}
	return Shorthand(text)
}

// looksBases tells whether the text has ==, !=, <, >, &&, ||, a leading !, or a name directly before (.
func looksBases(rs []rune) bool {
	start := true // at the start of the text, or after a space or a bracket
	for i := 0; i < len(rs); i++ {
		c := rs[i]
		switch {
		case c == '"' || c == '\'':
			if _, n, ok := unquote(rs[i:], c); ok {
				i += n - 1
			}
		case c == '/' && start:
			for j := i + 1; j < len(rs); j++ {
				if rs[j] == '\\' {
					j++
				} else if rs[j] == '/' {
					i = j
					break
				}
			}
		case c == '<' || c == '>':
			return true
		case i+1 < len(rs) && (string(rs[i:i+2]) == "==" || string(rs[i:i+2]) == "!=" ||
			string(rs[i:i+2]) == "&&" || string(rs[i:i+2]) == "||"):
			return true
		case c == '!' && start:
			return true
		case c == '(' && i > 0 && namePart(rs[i-1]):
			return true
		}
		start = unicode.IsSpace(c) || c == '('
	}
	return false
}
