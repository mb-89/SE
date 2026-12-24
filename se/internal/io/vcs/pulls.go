package vcs

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	sio "se/internal/io"
	"se/internal/io/vcs/gitwords"
)

// pullWait is the longest that the remote may take to name its pull requests. Another answer than this one waits for a push of an agent.
const pullWait = 10 * time.Second

// Pulls: see sio.VersionControl. The name of the remote, where it says all, keeps the settings of the person for it, such as a proxy. Git asks
// nobody for a password here: the push has the sign-in already.
func (r *Real) Pulls(remote string) (map[string][]sio.Pull, error) {
	c, err := r.config()
	if err != nil {
		return nil, err
	}
	at := remote
	if len(c.plainURLs(remote)) == 0 {
		addresses, _, err := r.pushAddresses(remote)
		if err != nil {
			return nil, err
		}
		at = addresses[0]
	}
	brief := &Real{Dir: r.Dir, Env: r.Env, alone: r.alone, limit: cmp.Or(r.limit, pullWait)}
	out, err := brief.gitWith([]string{"GIT_TERMINAL_PROMPT=0", "GCM_INTERACTIVE=never"}, "", "ls-remote", "--", at, "refs/pull/*")
	if err != nil {
		return nil, err
	}
	pulls, open := map[string][]sio.Pull{}, map[int]bool{}
	for _, l := range gitwords.Lines(out) {
		id, ref, _ := strings.Cut(l, "\t")
		number, kind, _ := strings.Cut(strings.TrimPrefix(ref, "refs/pull/"), "/")
		n, err := strconv.Atoi(number)
		switch {
		case err != nil:
			return nil, fmt.Errorf("git ls-remote gave the line %q", l)
		case kind == "head":
			pulls[id] = append(pulls[id], sio.Pull{Number: n})
		case kind == "merge":
			open[n] = true
		}
	}
	for _, ps := range pulls {
		for i := range ps {
			ps[i].Open = open[ps[i].Number]
		}
		slices.SortFunc(ps, func(a, b sio.Pull) int { return a.Number - b.Number })
	}
	return pulls, nil
}

// Pulls: see sio.VersionControl.
func (f *Fake) Pulls(remote string) (map[string][]sio.Pull, error) {
	address, isRemote := f.RemoteURL(remote)
	if !isRemote {
		address = remote
	}
	defer f.lock()()
	b := f.bare(address)
	if b == nil {
		return nil, noRepoAt(address)
	}
	return b.Pulls, nil
}
