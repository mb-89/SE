package publiccheck

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

// The project's settings the gates read, as scripts/work_tickets.py reads them: se.toml at the
// checkout's root and the machine-local ~/.se/local.toml.

var (
	identityPattern = regexp.MustCompile(`^(.+?)\s*<([^<>\s]+)>$`)
	remoteURL       = regexp.MustCompile(`(?i)^[a-z][a-z0-9+.-]*://(?:[^@/]*@)?([^/:@]+)(?::\d+)?/([^:]+?)(?:\.git)?/?$`)
	scpRemote       = regexp.MustCompile(`^(?:[^@/]+@)?([^/:@]{2,}):([^\\]+?)(?:\.git)?/?$`)
)

func readTOML(path, what string) (map[string]any, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return map[string]any{}, nil
	}
	if err != nil {
		return nil, setup("Cannot read %s %s: %v", what, path, err)
	}
	table := map[string]any{}
	if err := toml.Unmarshal(data, &table); err != nil {
		return nil, setup("Cannot read %s %s: %v", what, path, err)
	}
	return table, nil
}

func seTable(root, name string) (map[string]any, error) {
	config, err := readTOML(filepath.Join(root, "se.toml"), "the project config")
	if err != nil {
		return nil, err
	}
	table, _ := config[name].(map[string]any)
	if table == nil {
		table = map[string]any{}
	}
	return table, nil
}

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

// Owner is the account owning origin on github.com, lower case, "" elsewhere.
func Owner(repo Repo) string {
	host, path, _ := strings.Cut(URLRepo(repo.OriginURL()), "/")
	if strings.ToLower(host) != "github.com" {
		return ""
	}
	owner, _, _ := strings.Cut(path, "/")
	return strings.ToLower(owner)
}

// Home is the folder ~/.se/local.toml lies in; the tests set it.
var Home = func() string {
	home, _ := os.UserHomeDir()
	return home
}

// ProjectIdentity is `Name <email>` every gated commit carries: the machine-local
// public_identity (its `[repos."<repo>"]` table first), else se.toml [project] identity; "" where
// neither is set.
func ProjectIdentity(root string, repo Repo) (string, error) {
	path := filepath.Join(Home(), ".se", "local.toml")
	local, err := readTOML(path, "the machine-local config")
	if err != nil {
		return "", err
	}
	name := URLRepo(repo.OriginURL())
	repos, _ := local["repos"].(map[string]any)
	var override map[string]any
	if name != "" {
		override, _ = repos[name].(map[string]any)
	}
	for _, table := range []map[string]any{override, local} {
		if value, ok := table["public_identity"].(string); ok && value != "" {
			return parsedIdentity(value, "public_identity in "+path)
		}
	}
	project, err := seTable(root, "project")
	if err != nil {
		return "", err
	}
	value, ok := project["identity"]
	if !ok || value == "" {
		return "", nil
	}
	text, _ := value.(string)
	return parsedIdentity(text, "project.identity in "+filepath.Join(root, "se.toml"))
}

func parsedIdentity(value, source string) (string, error) {
	m := identityPattern.FindStringSubmatch(value)
	if m == nil {
		return "", setup(`%s must have the form "Name <email>", for example "mb <mb>"; fix or remove it`, source)
	}
	return m[1] + " <" + m[2] + ">", nil
}

// Strict is whether se.toml [integrate] landing is "fast-forward": every landing is the
// integrator's own commit, so a commit GitHub made is foreign like any other.
func Strict(root string) (bool, error) {
	table, err := seTable(root, "integrate")
	if err != nil {
		return false, err
	}
	value, ok := table["landing"]
	if !ok {
		return false, nil
	}
	switch value {
	case "squash":
		return false, nil
	case "fast-forward":
		return true, nil
	}
	return false, setup(`[integrate] landing in %s is %s; it is one of 'squash', 'fast-forward' (docs/settings.md "Landing on main"); nothing was merged`,
		filepath.Join(root, "se.toml"), pyRepr(value))
}

// IntegrationBranch is se.toml [project] integration_branch, main where unset.
func IntegrationBranch(root string) (string, error) {
	project, err := seTable(root, "project")
	if err != nil {
		return "", err
	}
	value, ok := project["integration_branch"]
	if !ok {
		return "main", nil
	}
	text, _ := value.(string)
	if strings.TrimSpace(text) == "" {
		return "", setup("project.integration_branch in %s must be a non-empty branch name; fix it or remove it to use main",
			filepath.Join(root, "se.toml"))
	}
	return strings.TrimSpace(text), nil
}

func pyRepr(value any) string {
	if text, ok := value.(string); ok {
		return "'" + text + "'"
	}
	return fmt.Sprint(value)
}
