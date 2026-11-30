package start

import (
	"context"
	"path/filepath"
	"strings"

	"se/components/template"
)

// The SE landings check with (docs/start.md "The SE landings check with"): every landing is judged
// by the newest SE release, the one its integrator runs, so a check a writer runs with an older
// SE passes work the landing refuses. Landing compares the SE a session runs with that release,
// and names the one line that brings it current; the start's update line, `se landings-se` and
// through it work_tickets.py's deliver, field-report --check and push say the same.

// Landing is the SE a session runs against the newest SE release, the version landings check with.
type Landing struct {
	Installed *Version
	Newest    *Version // nil where no release could be read
	Unread    string   // why the newest release could not be read, where it could not
	Remedy    string   // the one line that brings the session's SE current, where it is older
}

// Older says whether the session's SE is older than the newest release.
func (l Landing) Older() bool {
	return l.Newest != nil && (l.Installed == nil || l.Installed.less(*l.Newest))
}

// Line is the one line that says it: the refusal's where the session's SE is older.
func (l Landing) Line() string {
	head := "SE " + vtext(l.Installed) + " runs here"
	switch {
	case l.Newest == nil:
		return head + "; the newest release, which landings check with, could not be read (" + l.Unread + "), so it is not compared"
	case l.Older():
		return head + ", older than " + l.Newest.String() + ", the newest release, which every landing checks with; " +
			"what passes here can be refused at review, so bring it current first: " + l.Remedy
	}
	return head + "; landings check with the newest release, " + l.Newest.String()
}

// LandingOf is the SE at se against its newest release; root is the project, "" for none.
func LandingOf(ctx context.Context, w World, se, root, localConfig string) Landing {
	version := parseVersion(project(se)["version"])
	if localConfig == "" {
		localConfig = template.LocalConfig()
	}
	paths, _ := template.LocalPathsAt(localConfig)
	item := seItem(ctx, se, version, paths, w.Env)
	url := item.URL
	if url == "" {
		url = origin(ctx, se)
	}
	if url == "" {
		return Landing{Installed: version, Unread: "SE at " + filepath.ToSlash(se) + " names no repository it comes from"}
	}
	versions, err := RemoteTags(ctx, se, url)
	if err != nil {
		return Landing{Installed: version, Unread: err.Error()}
	}
	newest := newestOf(versions)
	if newest == nil {
		return Landing{Installed: version, Unread: "no release found at " + url}
	}
	return Landing{Installed: version, Newest: newest, Remedy: landingRemedy(ctx, item, se, root, *newest)}
}

// landingRemedy is the one line that brings the SE at se to newest: a checkout someone works in
// (SE's own, a local path, a branch) merges the newest integration branch; any other git checkout
// takes the release with InstallLine; a copy runs the update.
func landingRemedy(ctx context.Context, item Item, se, root string, newest Version) string {
	switch {
	case !exists(filepath.Join(se, ".git")):
		return "run: " + command(se, "update")
	case item.Kind == "local" || (root != "" && same(root, se)) || Development(ctx, se):
		return "merge the newest integration branch into it, run: " + scriptLine(se, "work_tickets.py", "sync", "--worktree", filepath.ToSlash(se))
	}
	return "run: " + InstallLine(se, newest)
}

// InstallSteps are the commands that place SE's release v at the git checkout se from any older
// SE, 13.x included: only git and the release's own bootstrap.sh run, so nothing of the older SE
// has to know the newer one.
func InstallSteps(se string, v Version) [][]string {
	at, tag := filepath.ToSlash(se), "v"+v.String()
	return [][]string{
		{"git", "-C", at, "fetch", "--depth", "1", "origin", "tag", tag},
		{"git", "-C", at, "checkout", tag},
		{"bash", at + "/scripts/bootstrap.sh", "--binary"},
	}
}

// InstallLine is InstallSteps as the one line a person or a session types.
func InstallLine(se string, v Version) string {
	var parts []string
	for _, step := range InstallSteps(se, v) {
		parts = append(parts, strings.Join(step, " "))
	}
	return strings.Join(parts, " && ")
}
