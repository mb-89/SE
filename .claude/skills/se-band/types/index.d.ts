// The words file .se/status.json, as .claude/se-status.sh writes it. A value that is not known is absent or "??".
export type Status = {
  version?: string // the full SE version, for example 7.2.0
  newest?: string // the newest SE release, when known
  counts?: Record<string, number | string>
  step?: string // the state text of line 2
}

declare module 'claude-code' {
  interface PluginState {
    'se-band': { status: Status; isOpen: boolean }
  }
}
