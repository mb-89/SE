package hub

import (
	"errors"
	"path/filepath"
	"strings"

	"se/internal/msg"
)

// lockFile is the hub's OS lock in the runtime folder (S1).
const lockFile = "hub.lock"

// ExitHubRuns is the exit code of a hub daemon that found another hub running.
const ExitHubRuns = 4

// TryLock takes a lock at once or says it is held (osdoor.TryLock).
type TryLock func(path string) (unlock func(), held bool, err error)

// hubRuns begins the cause of the refusal of a second hub.
const hubRuns = "another hub runs"

// lockHub takes the hub's lock in dir before the hub opens its port, so one hub runs per machine. The OS frees
// the lock at any exit, so it is never stale. A held lock gives the refusal "another hub runs" (S1).
func lockHub(try TryLock, dir string) (func(), error) {
	unlock, held, err := try(filepath.Join(dir, lockFile))
	if held {
		return nil, refused(hubRuns+" in "+dir, "one hub per machine and runtime folder",
			"use the hub that runs; stop its process first to start a new one")
	}
	if err != nil {
		return nil, refused("the hub lock in "+dir+" cannot be taken: "+err.Error(),
			"se can write its runtime folder", "check that the runtime folder of se belongs to you and has room")
	}
	return unlock, nil
}

// HubRuns says whether err is the refusal "another hub runs".
func HubRuns(err error) bool {
	var r *msg.Refusal
	return errors.As(err, &r) && strings.HasPrefix(r.Cause, hubRuns)
}
