package agent

import "se/internal/agent/agentname"

// ModuleName is the module's own name, the element of its module.yaml (MOD1.8). Its packages open their hub port by it
// and write as it; no other package names it.
const ModuleName = agentname.ModuleName
