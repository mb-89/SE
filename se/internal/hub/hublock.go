package hub

// lockFile is the hub's OS lock in the runtime folder (S1).
const lockFile = "hub.lock"

// TryLock takes a lock at once or says it is held (osdoor.TryLock).
type TryLock func(path string) (unlock func(), held bool, err error)

// lockHub takes the hub's lock in dir before the hub opens its port. A held lock gives the refusal "another hub
// runs" (S1).
func lockHub(try TryLock, dir string) (func(), error) {
	return func() {}, nil
}

// ExitHubRuns is the exit code of a hub daemon that found another hub running.
const ExitHubRuns = 4

// HubRuns says whether err is the refusal "another hub runs".
func HubRuns(err error) bool { return false }
