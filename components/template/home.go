// se:template se/go-package 1.0.0

package template

import (
	"os"
	"path/filepath"
)

// The one resolver of SE's own folder and of the pull request template for a checkout a command
// serves: a project checkout keeps neither templates/ nor .github/pull_request_template.md as a
// rule, so neither path is ever taken from the served root alone.

// SEHomeEnv names SE's own folder in a process's environment: scripts/go_door.py `route` sets it
// to the checkout whose scripts a routed command calls out to.
const SEHomeEnv = "SE_ROOT"

// PullTemplate is the pull request template's path in a checkout, the field report's template.
const PullTemplate = ".github/pull_request_template.md"

// ServedHome is the folder the running core's wiring came from, the se install or checkout whose
// launcher started it (kern's `serve --home`); the se binary sets it from its arguments.
var ServedHome string

// SEHome is SE's own folder, the se install or checkout that runs: $SE_ROOT where set, else the
// checkout of SE the working directory lies in, else the home the core was served from
// (ServedHome), else ~/.claude/skills/se.
func SEHome() string {
	if root := os.Getenv(SEHomeEnv); root != "" {
		return root
	}
	if dir, err := os.Getwd(); err == nil {
		for d := dir; ; d = filepath.Dir(d) {
			if IsSECheckout(d) {
				return d
			}
			if filepath.Dir(d) == d {
				break
			}
		}
	}
	if ServedHome != "" {
		return ServedHome
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".claude", "skills", "se")
}

// IsSECheckout says whether root is a checkout of SE: it holds scripts/work_tickets.py.
func IsSECheckout(root string) bool {
	return root != "" && isFile(filepath.Join(root, "scripts", "work_tickets.py"))
}

// SEFor is SE's folder for a command against the checkout at root: root itself where it is a
// checkout of SE, else the se that runs (SEHome).
func SEFor(root string) string {
	if IsSECheckout(root) {
		return root
	}
	return SEHome()
}

// PullTemplateHome is the folder whose PullTemplate a field report of the checkout at root follows:
// root where it keeps its own, else SE's folder se.
func PullTemplateHome(root, se string) string {
	if root != "" && isFile(filepath.Join(root, filepath.FromSlash(PullTemplate))) {
		return root
	}
	return se
}
