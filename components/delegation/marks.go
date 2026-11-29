package delegation

import (
	"strings"

	reviewdue "se/components/review-due"
	"se/components/template"
)

// checkFailureMark refuses a failure mark SE's review trigger does not count (components/review-due
// FailureMarks, which owns the list): the one reach of the review door here (scripts/doors/review.toml).
func checkFailureMark(failure string) error {
	for _, m := range reviewdue.FailureMarks {
		if m == failure {
			return nil
		}
	}
	return refuse("%s is no failure mark; the review trigger counts %s", template.ReprString(failure), strings.Join(reviewdue.FailureMarks, ", "))
}
