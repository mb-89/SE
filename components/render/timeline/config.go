package timeline

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	toml "github.com/pelletier/go-toml/v2"

	"kern/v4/home"
)

// SetupError is a setting the command cannot run with, as timeline.py names it.
type SetupError struct{ Message string }

func (e *SetupError) Error() string { return e.Message }

func setup(format string, args ...any) error { return &SetupError{fmt.Sprintf(format, args...)} }

// repositoryName is one entry of `[work] repositories`, `<repo>` or `<owner>/<repo>`, each part
// of re's \w, dots and dashes.
var repositoryName = regexp.MustCompile(`^(?:[\pL\pN_.-]+/)?[\pL\pN_.-]+$`)

// Repositories is se.toml's `[work] repositories` in the file config: the work root where no host
// opens one, as where CI builds the page (components/work-queue Roots), and the repositories the
// page shows, each `<owner>/<repo>`; a bare `<repo>` lies beside the home of the config's
// checkout, read from its origin through kern's git door where h is nil.
func Repositories(ctx context.Context, config string, h *home.Home) ([]string, error) {
	data, err := os.ReadFile(config)
	var parsed map[string]any
	if err == nil {
		err = toml.Unmarshal(data, &parsed)
	}
	var entries any
	if err == nil {
		section, ok := parsed["work"]
		switch table, isTable := section.(map[string]any); {
		case !ok:
			err = fmt.Errorf("'work'")
		case !isTable:
			err = fmt.Errorf("the work entry is no table")
		default:
			if entries, ok = table["repositories"]; !ok {
				err = fmt.Errorf("'repositories'")
			}
		}
	}
	if err != nil {
		return nil, setup("timeline: %s has no [work] repositories (%v)", config, err)
	}
	list, _ := entries.([]any)
	var names []string
	for _, entry := range list {
		name, ok := entry.(string)
		if !ok || !repositoryName.MatchString(name) {
			names = nil
			break
		}
		names = append(names, name)
	}
	if len(names) == 0 {
		return nil, setup("timeline: [work] repositories in %s must be <repo> or <owner>/<repo> strings", config)
	}
	bare := false
	for _, name := range names {
		bare = bare || !strings.Contains(name, "/")
	}
	if !bare {
		return names, nil
	}
	if h == nil {
		found, err := checkoutHome(ctx, filepath.Dir(config))
		if err != nil {
			return nil, setup("timeline: [work] repositories in %s names a bare repository: %v", config, err)
		}
		h = &found
	}
	for i, name := range names {
		if !strings.Contains(name, "/") {
			names[i] = h.Owner + "/" + name
		}
	}
	return names, nil
}

// checkoutHome is the home of the checkout at dir, as SE's scripts/se_home.py `home` answers it,
// with its reasons where it cannot be known.
func checkoutHome(ctx context.Context, dir string) (home.Home, error) {
	origin := home.Origin(ctx, dir)
	if origin == "" {
		return home.Home{}, fmt.Errorf("%s has no origin remote, so SE's home cannot be known", dir)
	}
	found, ok := home.Parse(origin)
	if !ok {
		return home.Home{}, fmt.Errorf("the origin of %s is no https or ssh repository URL, so SE's home cannot be known", dir)
	}
	return found, nil
}

// AgesSetting is se.toml's `[timeline] ages` in the file config: whether the "needs you" marks say
// how long they have waited; off where the file or the setting is absent.
func AgesSetting(config string) (bool, error) {
	data, err := os.ReadFile(config)
	if err != nil {
		return false, nil
	}
	var parsed map[string]any
	if err := toml.Unmarshal(data, &parsed); err != nil {
		return false, setup("timeline: %s does not parse (%v)", config, err)
	}
	section, _ := parsed["timeline"].(map[string]any)
	value, ok := section["ages"]
	if !ok {
		return false, nil
	}
	ages, isBool := value.(bool)
	if !isBool {
		return false, setup("timeline: [timeline] ages in %s must be true or false", config)
	}
	return ages, nil
}
