// Package known is what the other parts of SE read of the work: the queue of the person that se-flow saved, an issue with its yes,
// and what no requirement needs any more. The module itself, which derives and answers, is se/internal/work.
package known

// ModuleName is the module's own name, the element of its module.yaml (MOD1.8). Its packages open their hub port by it
// and write as it; no other package names it.
const ModuleName = "work"
