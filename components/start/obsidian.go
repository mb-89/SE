package start

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

// The Obsidian probe (SE#1835, the person's rider of 29 Nov): obs declares, in its clone's
// obsidian.toml, the project's one vault folder and the Obsidian core and community plugins its
// notes rely on; where that vault exists, the probe compares its .obsidian configuration with the
// declaration and names each gap with the step that closes it. It reads files only.

// ObsidianDeclaration is obs's obsidian.toml: the vault folder, relative to the project, and the
// plugins obs's features need, each id with the feature it serves.
type ObsidianDeclaration struct {
	Vault            string            `toml:"vault"`
	CorePlugins      map[string]string `toml:"core_plugins"`
	CommunityPlugins map[string]string `toml:"community_plugins"`
}

// obsidianFile is obs's declaration in its clone.
const obsidianFile = "obsidian.toml"

func probeObsidian(_ context.Context, in ProbeInput) Result {
	obs := filepath.Join(in.SE, ".se", "modules", "obs")
	data, err := os.ReadFile(filepath.Join(obs, obsidianFile))
	if err != nil || in.Root == "" {
		return Result{Evidence: "obs declares no vault"}
	}
	var d ObsidianDeclaration
	if toml.Unmarshal(data, &d) != nil || d.Vault == "" {
		return Result{Evidence: "obs declares no vault"}
	}
	config := filepath.Join(in.Root, filepath.FromSlash(d.Vault), ".obsidian")
	if info, err := os.Stat(config); err != nil || !info.IsDir() {
		return Result{Evidence: "no Obsidian vault at " + d.Vault}
	}
	gaps := ObsidianGaps(config, d)
	if len(gaps) == 0 {
		return Result{Evidence: "the vault at " + d.Vault + " has every plugin obs declares"}
	}
	return Result{State: StateDegraded, Evidence: "the vault at " + d.Vault + " lacks " + strings.Join(gaps, "; "),
		Fix: "enable each in Obsidian: Settings, Core plugins or Community plugins"}
}

// ObsidianGaps are the declared plugins the vault's configuration at config lacks, each as
// `<plugin> (obs's <feature> needs it)`, core plugins first, in id order.
func ObsidianGaps(config string, d ObsidianDeclaration) []string {
	core := enabledCore(filepath.Join(config, "core-plugins.json"))
	var community map[string]bool
	if raw, err := os.ReadFile(filepath.Join(config, "community-plugins.json")); err == nil {
		var ids []string
		json.Unmarshal(raw, &ids)
		community = map[string]bool{}
		for _, id := range ids {
			community[id] = true
		}
	}
	var gaps []string
	for _, set := range []struct {
		declared map[string]string
		has      map[string]bool
	}{{d.CorePlugins, core}, {d.CommunityPlugins, community}} {
		var ids []string
		for id := range set.declared {
			ids = append(ids, id)
		}
		for _, id := range sorted(ids) {
			if !set.has[id] {
				gaps = append(gaps, id+" (obs's "+set.declared[id]+" needs it)")
			}
		}
	}
	return gaps
}

// enabledCore reads Obsidian's core-plugins.json: a list of the enabled ids, or an object of
// each id to whether it is enabled.
func enabledCore(path string) map[string]bool {
	out := map[string]bool{}
	raw, err := os.ReadFile(path)
	if err != nil {
		return out
	}
	var ids []string
	if json.Unmarshal(raw, &ids) == nil {
		for _, id := range ids {
			out[id] = true
		}
		return out
	}
	var flags map[string]bool
	if json.Unmarshal(raw, &flags) == nil {
		for id, on := range flags {
			out[id] = on
		}
	}
	return out
}
