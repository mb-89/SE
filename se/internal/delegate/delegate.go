// Package delegate is E5 Delegation: only its setting.
package delegate

// Settings are the settings E5 reads, with their defaults (C04): the worker cap (C3).
func Settings() map[string]any { return map[string]any{"work.max_workers": 1} }
