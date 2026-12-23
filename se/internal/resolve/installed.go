package resolve

import (
	"errors"
	"fmt"
	"maps"
	"slices"

	"se/internal/errid"
	"se/internal/msg"
)

// WithInstalled gives registry/manifests of a project that uses installed modules: the manifests built into SE, and those of
// the modules, each by the name that se.yaml has for it. An installed module can add settings and help. Its commands and its
// guard rules are left out, for nothing runs them yet. A manifest that breaks a rule, or declares what another one has, is
// left out alone, and refused says why, by the name of its module.
func WithInstalled(manifests map[string][]byte) (items []*msg.Item, refused map[string]error, err error) {
	ms, err := Load(Builtin())
	if err != nil {
		return nil, nil, err
	}
	refused = map[string]error{}
	for _, name := range slices.Sorted(maps.Keys(manifests)) {
		m, err := Parse("modules/"+name+"/module.yaml", manifests[name])
		if err == nil && m.Element != name {
			err = msg.Refuse(errid.ResolveManifest, fmt.Sprintf("%s: it is the manifest of %q", m.path, m.Element),
				"an installed module has the name that se.yaml has for it", "correct the name under components in se.yaml")
		}
		if err == nil {
			err = errors.Join(together(append(slices.Clone(ms), m))...)
		}
		if err != nil {
			refused[name] = err
			continue
		}
		own := *m
		own.Commands, own.Sentinel = nil, nil
		ms = append(ms, &own)
	}
	return Items(ms), refused, nil
}
