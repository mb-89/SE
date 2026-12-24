package items

// ModuleName is the module's own name, the element of its module.yaml (MOD1.8). Its packages open their hub port by it
// and write as it; no other package names it.
const ModuleName = "items"

// The requests of the element that a program outside asks by name; what answers them is the package index.
const (
	PutName   = "items/put"
	QueryName = "items/query" // the items that a filter matches
)
