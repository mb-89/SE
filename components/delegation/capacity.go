package delegation

import (
	"context"
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"se/components/hosts"
)

// capacity: how many more workers may start now, the worker limit ([workers] in se.toml), on a local
// device also its cores and memory, less those running (docs/settings.md "Workers").

func init() { startHandlers["capacity"] = runCapacity }

const (
	localWorkers            = 4    // [workers] local, unset
	localCoresPerWorker     = 2    // a worker's share of a local device's cores
	localMemoryMiBPerWorker = 4096 // and of its memory, read on Windows
	queueLimitBuiltIn       = 10   // [workers] queue_limit, unset
)

// inCloud is whether the command runs in a cloud the host table marks (a Claude Code cloud
// session, a CI runner), as scripts/hosts.py `clouds` reads it.
func (env Env) inCloud() (bool, error) {
	table, err := hosts.Read(filepath.Join(env.SE, "scripts", "hosts.sh"))
	if err != nil {
		return false, refuse("starts: cannot read SE's host table: %v", err)
	}
	return len(table.Marked("SE_CLOUD_MARKS", func(name string) (string, bool) {
		value := env.getenv(name)
		return value, value != ""
	})) > 0, nil
}

// wholeNumber is v as a whole number of at least least, false where it is none (a bool, a float,
// a string).
func wholeNumber(v any, least int64) (int64, bool) {
	n, ok := v.(int64)
	return n, ok && n >= least
}

// workerLimit is at most this many working agents at once: [workers] local on a local device,
// built in localWorkers; cloud in the cloud, unset no limit (false).
func workerLimit(root string, cloud bool) (int, bool, error) {
	table, err := SeTable(root, "workers")
	if err != nil {
		return 0, false, err
	}
	var unknown []string
	for key := range table {
		switch key {
		case "local", "cloud", "claim_timeout_hours", "queue_limit":
		default:
			unknown = append(unknown, key)
		}
	}
	if len(unknown) > 0 {
		sort.Strings(unknown)
		return 0, false, refuse("[workers] in %s holds unknown keys %s; it holds local, cloud, claim_timeout_hours and queue_limit", seToml(root), strings.Join(unknown, ", "))
	}
	key := "local"
	if cloud {
		key = "cloud"
	}
	v, set := table[key]
	if !set {
		if cloud {
			return 0, false, nil
		}
		return localWorkers, true, nil
	}
	n, ok := wholeNumber(v, 1)
	if !ok {
		remedy := ""
		if cloud {
			remedy = "; remove it to leave the cloud open"
		}
		return 0, false, refuse("[workers] %s in %s must be a whole number of at least 1, not %s%s", key, seToml(root), pyValue(v), remedy)
	}
	return int(n), true, nil
}

// queueLimit is at most this many delivered pull requests wait while a worker starts: [workers]
// queue_limit, built in queueLimitBuiltIn.
func queueLimit(root string) (int, error) {
	table, err := SeTable(root, "workers")
	if err != nil {
		return 0, err
	}
	v, set := table["queue_limit"]
	if !set {
		return queueLimitBuiltIn, nil
	}
	n, ok := wholeNumber(v, 0)
	if !ok {
		return 0, refuse("[workers] queue_limit in %s must be a whole number of at least 0, not %s", seToml(root), pyValue(v))
	}
	return int(n), nil
}

// runningWorkers counts the open work issues labelled in-progress.
func (env Env) runningWorkers(ctx context.Context, repo Repo, allRepos bool) (int, error) {
	found, err := gitHub{env.Door, repo, ctx}.issueList("open", scoped(ctx, env.Root, allRepos, "work", InProgressLabel), 200, "")
	return len(found), err
}

// capacity is how many more workers may start now; unlimited (false) where nothing limits them, the
// cloud with no [workers] cloud. cloud is the caller's verdict, else inCloud's.
func (env Env) capacity(ctx context.Context, repo Repo, allRepos bool, cloud *bool) (int, bool, error) {
	inCloud := false
	if cloud != nil {
		inCloud = *cloud
	} else {
		var err error
		if inCloud, err = env.inCloud(); err != nil {
			return 0, false, err
		}
	}
	limit, limited, err := workerLimit(env.Root, inCloud)
	if err != nil {
		return 0, false, err
	}
	if inCloud && !limited {
		return 0, false, nil
	}
	active, err := env.runningWorkers(ctx, repo, allRepos)
	if err != nil {
		return 0, false, err
	}
	if inCloud {
		return max(0, limit-active), true, nil
	}
	slots := max(1, env.cores()/localCoresPerWorker)
	memorySlots := slots
	if mib, ok := physicalMemoryMiB(); ok {
		memorySlots = max(1, mib/localMemoryMiBPerWorker)
	} else if windows {
		return 0, false, refuse("Cannot determine physical memory for local capacity")
	}
	return max(0, min(slots, memorySlots, limit)-active), true, nil
}

// capacityLine names the capacity as queue, turn-start and capacity print it.
func capacityLine(slots int, limited bool) string {
	if !limited {
		return "Capacity: unlimited (cloud)"
	}
	return fmt.Sprintf("Capacity: %d", slots)
}

func runCapacity(ctx context.Context, env Env, a Args) (int, error) {
	repo, err := ResolveRepo(ctx, env.Root, a.Str("repo"))
	if err != nil {
		return 0, err
	}
	slots, limited, err := env.capacity(ctx, repo, a.On("all-repos"), nil)
	if err != nil {
		return 0, err
	}
	if a.On("json") { // for a Python caller: null where nothing limits the workers
		var answer any
		if limited {
			answer = slots
		}
		fmt.Fprintln(env.Stdout, Dumps(O("capacity", answer), false))
		return 0, nil
	}
	fmt.Fprintln(env.Stdout, capacityLine(slots, limited))
	return 0, nil
}
