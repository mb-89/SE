package publiccheck

import (
	"flag"
	"fmt"

	"kern/v4/cli"
)

// Verb is the check's command line, `se public-check [flags]`, which the hooks, CI's check job and
// SE's scripts run (scripts/public_check_door.py), and `se public-check text`, the text verbs SE's
// scripts ask with the request's JSON on stdin (text.go).
var Verb = cli.Verb{
	Name: "public-check",
	Args: "[text | rewrite --repo CLONE [--identity 'NAME <EMAIL>']] [--repo DIR] [--se DIR] [--staged | --rev REV | --message-file FILE | --built PATH] [--range REVS | --history REVS | --no-history] [--push BEFORE --branch B --default-branch D] [--remote NAME] [--digests]",
	Doc:  "refuse work-specific or personal content (guidance/project/public-safety.md); `text` answers a text verb, the request's JSON on stdin; `rewrite` rewrites a fresh clone's history once (rewrite.go)",
	Lead: true,
	Flags: func(fs *flag.FlagSet) {
		fs.String("repo", ".", "repository to check; default: the working directory")
		fs.String("se", "", "the se checkout whose commit the verdict names")
		fs.Bool("staged", false, "scan the index instead of the working tree; no history unless --range")
		fs.String("rev", "", "scan the tree of this commit; history defaults to it")
		fs.String("message-file", "", "scan only this commit message and the current author and committer")
		fs.String("built", "", "scan a built page, or every file of a folder of them, with obs's data island decoded, instead of the repository; no history, no allow entries, no verdict recorded")
		fs.String("range", "", "git log revisions whose messages and identities are gated, split on spaces (for example 'A..B' or 'B --not --remotes')")
		fs.String("history", "", "git log revisions whose messages and identities are checked as in a full check, without the gate of --range; default: HEAD")
		fs.Bool("no-history", false, "skip commit messages and identities")
		fs.Bool("own-line", false, "check the history of SE's own line only, as `se hygiene` does: every commit reachable from HEAD whose tree carries this check")
		fs.String("push", "", "gate the commits a push of --rev to --branch brings, BEFORE its old tip (empty or all zeros where unknown)")
		fs.Bool("digests", false, "print the digest of every public-label hit in a tracked file, for a '"+digestForm+"' entry in "+AllowFile)
		fs.String("remote", "", "the remote a push goes to: the local list's 'remote:NAME <regex>' lines apply too, and without --range or --push the gate is the commits of --rev that remote does not hold yet")
		fs.String("branch", "", "with --push: the branch pushed")
		fs.String("default-branch", "", "with --push: the repository's default branch")
		fs.String("identity", "", "with rewrite: 'Name <email>'; default: the project identity (se.toml [project] identity, or public_identity)")
	},
	Exit: "0 passed, 1 hits, 2 usage or setup error",
	Run: func(c *cli.Call) int {
		if c.Lead == "text" {
			if err := ServeText(c.Stdin, c.Stdout); err != nil {
				fmt.Fprintf(c.Stderr, "%s public-check text: %v\n", c.Name, err)
				return 1
			}
			return 0
		}
		if c.Lead == "rewrite" {
			return Rewrite(c.String("repo"), c.String("identity"), c.Stdout, c.Stderr)
		}
		if c.Lead != "" || len(c.Args()) > 0 {
			fmt.Fprintf(c.Stdout, "public-check: error (se commit unknown): unexpected arguments %q\n", append([]string{c.Lead}, c.Args()...))
			return 2
		}
		o := &Options{Repo: c.String("repo"), SE: c.String("se"), Staged: c.Bool("staged"), Rev: c.String("rev"),
			MessageFile: c.String("message-file"), Built: c.String("built"), Range: c.String("range"),
			History: c.String("history"), NoHistory: c.Bool("no-history"), OwnLine: c.Bool("own-line"), Push: c.String("push"),
			Digests: c.Bool("digests"), Remote: c.String("remote"), Branch: c.String("branch"),
			DefaultBranch: c.String("default-branch")}
		c.Flags.Visit(func(f *flag.Flag) { o.HasPush = o.HasPush || f.Name == "push" })
		sources := 0
		for _, set := range []bool{o.Staged, o.Rev != "", o.MessageFile != "", o.Built != ""} {
			if set {
				sources++
			}
		}
		if sources > 1 {
			fmt.Fprintln(c.Stdout, "public-check: error (se commit unknown): --staged, --rev, --message-file and --built exclude each other")
			return 2
		}
		if (o.History != "" && o.NoHistory) || (o.OwnLine && (o.History != "" || o.NoHistory)) {
			fmt.Fprintln(c.Stdout, "public-check: error (se commit unknown): --history, --no-history and --own-line exclude each other")
			return 2
		}
		return Main(o, c.Stdout)
	},
}
