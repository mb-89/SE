// se:template se/go-package 1.0.0

package delivery

import (
	"context"
	"flag"
	"fmt"
)

// identity sets the checkout's commit identity as sync does, without fetching or merging:
// scripts/se_bootstrap.py (the session's start), setup.sh and setup.ps1 run it.
func init() {
	add("identity", command{
		usage: "--worktree WORKTREE",
		doc: "set the checkout's commit identity (machine-local public_identity, else se.toml project.identity) as sync does, " +
			"without fetching or merging; scripts/setup.sh, setup.ps1 and the session's start (bootstrap.sh --hook) run it",
		flags: func(fs *flag.FlagSet) { worktreeFlag(fs, true) },
		run: func(ctx context.Context, c *call) error {
			root, err := c.root("identity")
			if err != nil {
				return err
			}
			id, ok, err := SetCommitIdentity(ctx, root, "identity")
			if err != nil {
				return err
			}
			if !ok {
				fmt.Fprintf(c.stdout, "No commit identity configured for %s; git's own user.name and user.email stay\n", root)
			} else {
				fmt.Fprintf(c.stdout, "Commit identity of %s set to %s from %s\n", root, id.Name, id.Source)
			}
			return nil
		},
	})
}
