// se:template se/go-package 1.0.0

package delivery

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/pelletier/go-toml/v2"

	"kern/v4/git"
	"se/components/start"
)

// What delivery reads of the checkout's se.toml and the machine-local ~/.se/local.toml: each a
// reader of the fact its file owns (docs/settings.md), as work_tickets.py read it.

// readTOML is the TOML document at path; an empty table where there is no file.
func readTOML(path string) (map[string]any, bool, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return map[string]any{}, false, nil
	}
	if err != nil {
		return nil, true, err
	}
	doc := map[string]any{}
	if err := toml.Unmarshal(data, &doc); err != nil {
		return nil, true, err
	}
	return doc, true, nil
}

// seTable is the `[<name>]` table of the checkout's se.toml, empty without one.
func seTable(root, name string) (map[string]any, error) {
	path := filepath.Join(root, "se.toml")
	doc, _, err := readTOML(path)
	if err != nil {
		return nil, refuse("Cannot read the project config %s: %v", path, err)
	}
	table, _ := doc[name].(map[string]any)
	if table == nil {
		table = map[string]any{}
	}
	return table, nil
}

// LocalConfigPath is the machine-local config, ~/.se/local.toml.
func LocalConfigPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".se", "local.toml")
}

// localConfig is the machine-local config, empty without one.
func localConfig() (map[string]any, error) {
	path := LocalConfigPath()
	doc, _, err := readTOML(path)
	if err != nil {
		return nil, refuse("Cannot read the machine-local config %s: %v", path, err)
	}
	return doc, nil
}

// configValue is the explicit value, else `[repos."<repo>"] <key>` of the machine-local config,
// else its top-level key: "" where none is a non-empty string.
func configValue(key, repo, explicit string) (string, error) {
	if explicit != "" {
		return explicit, nil
	}
	config, err := localConfig()
	if err != nil {
		return "", err
	}
	var tables []map[string]any
	if repos, ok := config["repos"].(map[string]any); ok && repo != "" {
		if override, ok := repos[repo].(map[string]any); ok {
			tables = append(tables, override)
		}
	}
	for _, table := range append(tables, config) {
		if value, ok := table[key].(string); ok && value != "" {
			return value, nil
		}
	}
	return "", nil
}

// IntegrationBranch is se.toml `[project] integration_branch`, main where it names none.
func IntegrationBranch(root string) (string, error) {
	branch, err := start.IntegrationBranch(root)
	if err != nil {
		return "", refuse("%s", err.Error())
	}
	return branch, nil
}

// The remote URLs a repository is named from: a URL with a scheme, or scp's host:path.
var (
	remoteURL = regexp.MustCompile(`(?i)^[a-z][a-z0-9+.-]*://(?:[^@/]*@)?([^/:@]+)(?::\d+)?/([^:]+?)(?:\.git)?/?$`)
	scpRemote = regexp.MustCompile(`^(?:[^@/]+@)?([^/:@]{2,}):([^\\]+?)(?:\.git)?/?$`)
)

// URLRepo is `<host>/<owner>/<repo>` a remote URL names, without credentials; "" for another form.
func URLRepo(url string) string {
	m := remoteURL.FindStringSubmatch(url)
	if m == nil {
		m = scpRemote.FindStringSubmatch(url)
	}
	if m == nil {
		return ""
	}
	parts := strings.Split(strings.Trim(m[2], "/"), "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return ""
	}
	return m[1] + "/" + parts[0] + "/" + parts[1]
}

// originURL is origin's URL as the checkout names it, "" without origin.
func originURL(ctx context.Context, root string) string {
	url, err := git.Run(ctx, root, "remote", "get-url", "origin")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(url)
}

// RemoteRepo is `<host>/<owner>/<repo>` of the checkout's remote name, "" where it has none.
func RemoteRepo(ctx context.Context, root, name string) string {
	url, err := git.Run(ctx, root, "remote", "get-url", name)
	if err != nil {
		return ""
	}
	return URLRepo(strings.TrimSpace(url))
}

// identityForm is a commit identity as se.toml and the machine-local config write it.
var identityForm = regexp.MustCompile(`^(.+?)\s*<([^<>\s]+)>$`)

// Identity is a commit identity and the setting it comes from.
type Identity struct {
	Name, Email, Source string
}

// parsedIdentity reads configured as "Name <email>", refused naming source.
func parsedIdentity(configured any, source string) (Identity, error) {
	text, _ := configured.(string)
	m := identityForm.FindStringSubmatch(text)
	if m == nil {
		return Identity{}, refuse(`%s must have the form "Name <email>", for example "mb <mb>"; fix or remove it`, source)
	}
	return Identity{Name: m[1], Email: m[2], Source: source}, nil
}

// CommitIdentity is the checkout's commit identity: the machine-local `public_identity` (for
// origin's repository, else at the top), else se.toml `project.identity`; false where neither
// sets one.
func CommitIdentity(ctx context.Context, root string) (Identity, bool, error) {
	configured, err := configValue("public_identity", RemoteRepo(ctx, root, "origin"), "")
	if err != nil {
		return Identity{}, false, err
	}
	if configured != "" {
		id, err := parsedIdentity(configured, "public_identity in "+LocalConfigPath())
		return id, err == nil, err
	}
	project, err := seTable(root, "project")
	if err != nil {
		return Identity{}, false, err
	}
	value, has := project["identity"]
	if !has || value == "" {
		return Identity{}, false, nil
	}
	id, err := parsedIdentity(value, "project.identity in "+filepath.Join(root, "se.toml"))
	return id, err == nil, err
}

// RequiredIdentity is the identity every commit `command` makes carries; refused without one.
func RequiredIdentity(ctx context.Context, root, command string) (Identity, error) {
	id, ok, err := CommitIdentity(ctx, root)
	if err != nil {
		return Identity{}, err
	}
	if !ok {
		return Identity{}, refuse(`work_tickets.py %s: no commit identity; set identity = "Name <email>" in [project] of %s (docs/settings.md "Project settings"), run work_tickets.py sync and try again`,
			command, filepath.Join(root, "se.toml"))
	}
	return id, nil
}

// SetCommitIdentity sets the checkout's user.name and user.email to its commit identity, and
// commit.gpgsign false, as sync and the setup scripts do (git_door.py `set_identity`): a host
// that signs globally signs with its own key, which matches no project identity. False where
// neither config sets one, and git's own identity stays.
func SetCommitIdentity(ctx context.Context, root, command string) (Identity, bool, error) {
	id, ok, err := CommitIdentity(ctx, root)
	if err != nil || !ok {
		return id, ok, err
	}
	for _, kv := range [][2]string{{"user.name", id.Name}, {"user.email", id.Email}, {"commit.gpgsign", "false"}} {
		if _, err := git.Run(ctx, root, "config", kv[0], kv[1]); err != nil {
			return id, true, refuse("work_tickets.py %s: cannot set %s from %s: %s", command, kv[0], id.Source, failureDetail(err))
		}
	}
	return id, true, nil
}

// failureDetail is what a failed git command said on stderr, or its exit code where it said
// nothing (work_tickets.py `failure_detail`).
func failureDetail(err error) string {
	var g *git.Error
	if errors.As(err, &g) {
		if s := strings.TrimSpace(g.Stderr); s != "" {
			return s
		}
		return fmt.Sprintf("exit code %d", g.Code)
	}
	return err.Error()
}
