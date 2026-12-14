// Package guards holds the block lists of the process element (PS3, format blocklist/2): one YAML file per module.
// The lists are embedded in the binary; se/internal/guard reads them and checks them against the manifests.
package guards

import "embed"

// Lists holds the block lists, one file <module>.yaml each.
//
//go:embed *.yaml
var Lists embed.FS
