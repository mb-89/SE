package cost

// request issues one Valgrind client request (request_amd64.s).
//
//go:noescape
func request(args *[6]uint64) uint64

// requests says whether this build can issue client requests.
const requests = true
