package voice

import (
	"fmt"
	"regexp"
	"strings"

	"se/internal/errid"
	"se/internal/msg"
)

var (
	// sentenceEnd ends a sentence of a line.
	sentenceEnd = regexp.MustCompile(`[.!?]+(?:[*_)\]]*)(?:\s+|$)`)
	// opens is what stands before the first word of a line: a list mark, bold marks, a mark of a done task.
	opens = regexp.MustCompile(`^(?:\s|[-*+>#_✅✓☑]|\d+[.)]\s)+`)
	// The ways to say that something is done, green or live now.
	saysDone = regexp.MustCompile(`(?i)^(?:all |it is |it's |that is |that's |everything is |everything's |i'm |we're )?(?:now )?(?:done|finished)\b(?: now)?(?:$|[:,;!]| and | with )`) // the sentence begins with it
	isDone   = regexp.MustCompile(`(?i)\b(?:is|are) (?:now |all |also )*(?:done|finished)(?: now)?(?:$|[:,;]| and )`)                                                                    // a thing is done
	isGreen  = regexp.MustCompile(`(?i)\b(?:tests?|checks?|suite|build|CI|pipeline|linter|run|everything|all)\b[^,;:]{0,30}\b(?:is|are) (?:now |all |also |still )*green\b`)             // the tests, a check or a run are green
	isLive   = regexp.MustCompile(`(?i)(?:\b(?:is|are)|'s) (?:now |all |also |already )*live(?:$|[:,;!]| now| and | on | at | in production)`)                                           // a thing is live
	pass     = regexp.MustCompile(`(?i)\b(?:all|the|both|\d+)\s(?:\w+\s){0,2}(?:tests|checks) (?:now |all |still )*pass(?:ed)?\b`)                                                       // the tests pass
	labelled = regexp.MustCompile(`(?i)^[^:]+: (?:done|finished|green|live)$`)                                                                                                           // a thing, a colon and the word
	// open is a sentence that claims nothing: a plan, a condition, or the word of somebody else.
	open = regexp.MustCompile(`(?i)\b(?:if|when|once|until|unless|whether|after|before|as soon as|as far as|should|will|would|could|can|may|must|shall|` +
		`what|which|was|were|says?|said|claims?|according|expected|goal|wish|want|you)\b`)
	// denies takes a claim back that comes after it in the sentence.
	denies = regexp.MustCompile(`(?i)\b(?:not|no|never|nothing|none|isn't|aren't|almost|nearly|half|partly|only)\b`)
	// admits is a message that says what nobody looked at.
	admits = regexp.MustCompile(`(?i)\b(?:not|never|n't)\s+(?:\w+\s+){0,2}(?:checked?|test(?:ed)?|verif(?:y|ied)|run|ran|looked?|tried|try|seen)\b|` +
		`\b(?:un(?:checked|tested|verified)|(?:did|have|has|had|could|was|were)n't\s+(?:\w+\s+){0,2}(?:check|test|verif|run|look|tr(?:y|ied)|seen?))`)
)

// claims are the ways to say that something is done, green or live now.
func claims() []*regexp.Regexp {
	return []*regexp.Regexp{saysDone, isDone, isGreen, isLive, pass, labelled}
}

// claimed gives the first sentence of the lines that says that something is done, green or live, "" for none. A message that says what
// is not checked claims nothing.
func claimed(lines []string) string {
	if admits.MatchString(strings.ReplaceAll(strings.Join(lines, "\n"), "’", "'")) {
		return ""
	}
	for _, l := range lines {
		l = strings.NewReplacer("**", "", "__", "", "’", "'").Replace(opens.ReplaceAllString(l, ""))
		from := 0
		ends := append(sentenceEnd.FindAllStringIndex(l, -1), []int{len(l), len(l)})
		for _, e := range ends {
			s, mark := strings.TrimSpace(l[from:e[0]]), l[e[0]:e[1]]
			from = e[1]
			if s == "" || strings.HasPrefix(mark, "?") || open.MatchString(s) {
				continue
			}
			for _, re := range claims() {
				if m := re.FindStringIndex(s); m != nil && !denies.MatchString(s[:m[1]]) {
					return s
				}
			}
		}
	}
	return ""
}

// Unchecked gives the finding of a message that says done, green or live although nothing was looked at since the last change.
func Unchecked(text string) []msg.Finding {
	s := claimed(said(text))
	if s == "" {
		return nil
	}
	return []msg.Finding{finding(string(errid.VoiceUnchecked), 1, fmt.Sprintf("the message says %q, and no test, check or look ran since the last change", clip(s)),
		`look first, or write "not checked" in the message`)}
}
