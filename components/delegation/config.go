package delegation

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/pelletier/go-toml/v2"
	"kern/v4/git"
)

// Where a command's repository and settings come from: the checkout's origin, the machine's
// ~/.se/local.toml and the project's se.toml, as work_tickets.py read them.

var (
	remoteURLPattern = regexp.MustCompile(`(?i)^[a-z][a-z0-9+.-]*://(?:[^@/]*@)?(?P<host>[^/:@]+)(?::\d+)?/(?P<path>[^:]+?)(?:\.git)?/?$`)
	scpRemotePattern = regexp.MustCompile(`^(?:[^@/]+@)?(?P<host>[^/:@]{2,}):(?P<path>[^\\]+?)(?:\.git)?/?$`)
)

// URLRepo is `host/owner/name` a remote URL names, without credentials; "" for another form.
func URLRepo(url string) string {
	for _, p := range []*regexp.Regexp{remoteURLPattern, scpRemotePattern} {
		m := p.FindStringSubmatch(url)
		if m == nil {
			continue
		}
		parts := strings.Split(strings.Trim(m[p.SubexpIndex("path")], "/"), "/")
		if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
			return ""
		}
		return m[p.SubexpIndex("host")] + "/" + parts[0] + "/" + parts[1]
	}
	return ""
}

// originURL is the URL of the checkout's origin, "" without one.
func originURL(ctx context.Context, root string) string {
	out, err := git.Run(ctx, root, "remote", "get-url", "origin")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

// RemoteRepo is `host/owner/name` of the checkout's origin, "" without one.
func RemoteRepo(ctx context.Context, root string) string { return URLRepo(originURL(ctx, root)) }

// RepositoryName is the local project's name: origin's repository, else the folder's.
func RepositoryName(ctx context.Context, root string) string {
	if repo := RemoteRepo(ctx, root); repo != "" {
		return repo[strings.LastIndex(repo, "/")+1:]
	}
	return filepath.Base(root)
}

// LocalConfig is the machine's ~/.se/local.toml, empty without one.
func LocalConfig() (map[string]any, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return map[string]any{}, nil
	}
	path := filepath.Join(home, ".se", "local.toml")
	data, err := os.ReadFile(path)
	if err != nil {
		return map[string]any{}, nil
	}
	config := map[string]any{}
	if err := toml.Unmarshal(data, &config); err != nil {
		return nil, refuse("Cannot read the machine-local config %s: %v", path, err)
	}
	return config, nil
}

// trackerRepo is the tracker ~/.se/local.toml configures for the checkout, "" without one.
func trackerRepo(ctx context.Context, root string) (string, error) {
	config, err := LocalConfig()
	if err != nil {
		return "", err
	}
	trackers, ok := config["trackers"].(map[string]any)
	if !ok {
		return "", nil
	}
	keys := []string{filepath.Base(root), RepositoryName(ctx, root)}
	if url := originURL(ctx, root); url != "" {
		keys = append([]string{url}, keys...)
	}
	for _, key := range keys {
		if value, ok := trackers[key].(string); ok && value != "" {
			return value, nil
		}
	}
	return "", nil
}

// ResolveRepo is the repository a command works on: the one named, else the configured tracker,
// else origin's.
func ResolveRepo(ctx context.Context, root, explicit string) (Repo, error) {
	if explicit != "" {
		return Repo(explicit), nil
	}
	repo, err := trackerRepo(ctx, root)
	if err != nil {
		return "", err
	}
	if repo == "" {
		repo = RemoteRepo(ctx, root)
	}
	if repo == "" {
		return "", refuse("No repository: pass --repo [HOST/]OWNER/REPO, configure a tracker, or add a git remote origin")
	}
	return Repo(repo), nil
}

// SeTable is the `[name]` table of the checkout's se.toml, empty without one.
func SeTable(root, name string) (map[string]any, error) {
	path := filepath.Join(root, "se.toml")
	data, err := os.ReadFile(path)
	if err != nil {
		return map[string]any{}, nil
	}
	config := map[string]any{}
	if err := toml.Unmarshal(data, &config); err != nil {
		return nil, refuse("Cannot read the project config %s: %v", path, err)
	}
	table, ok := config[name].(map[string]any)
	if !ok {
		return map[string]any{}, nil
	}
	return table, nil
}

// OutsideSwitch is outsideSwitch, for another component's reader of a work issue's comments
// (work_tickets.py `outside_switch`).
func OutsideSwitch(root string) ([]string, error) { return outsideSwitch(root) }

// outsideSwitch is se.toml's [outside-text] switch: the author associations that count as inside
// where `envelope = true`; nil where the table is absent or `envelope = false`.
func outsideSwitch(root string) ([]string, error) {
	table, err := SeTable(root, "outside-text")
	if err != nil {
		return nil, err
	}
	if len(table) == 0 {
		return nil, nil
	}
	defaults := []string{"OWNER", "MEMBER", "COLLABORATOR"}
	remedy := `write it as [outside-text] envelope = true and inside = ["OWNER", "MEMBER", "COLLABORATOR"] in ` + filepath.Join(root, "se.toml") + ", or remove it"
	var unknown []string
	for k := range table {
		if k != "envelope" && k != "inside" {
			unknown = append(unknown, k)
		}
	}
	envelope, envelopeOK := false, true
	if v, ok := table["envelope"]; ok {
		envelope, envelopeOK = v.(bool)
	}
	inside, insideOK := defaults, true
	if v, ok := table["inside"]; ok {
		list, isList := v.([]any)
		insideOK = isList
		inside = nil
		for _, item := range list {
			s, isText := item.(string)
			if !isText || s == "" {
				insideOK = false
			}
			inside = append(inside, s)
		}
		if inside == nil {
			inside = []string{}
		}
	}
	if len(unknown) > 0 || !envelopeOK || !insideOK {
		named := ""
		if len(unknown) > 0 {
			sort.Strings(unknown)
			named = " (unknown: " + strings.Join(unknown, ", ") + ")"
		}
		return nil, refuse("se.toml [outside-text] is invalid%s; %s", named, remedy)
	}
	if !envelope {
		return nil, nil
	}
	return inside, nil
}
