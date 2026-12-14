//go:build !amd64

package cost

func request(*[6]uint64) uint64 { return 0 }

// requests says whether this build can issue client requests: only amd64 has the preamble here.
const requests = false
