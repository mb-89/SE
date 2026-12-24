package real

import "strings"

// guards says that file is a lock that a new Git (2.56, not 2.43) takes at each checkout and drops again, with no write.
// Counted as writes, the budgets would hang on the version of Git.
func guards(file string) bool {
	return strings.HasSuffix(file, "/AUTO_MERGE.lock") || strings.HasSuffix(file, "/packed-refs.lock")
}
