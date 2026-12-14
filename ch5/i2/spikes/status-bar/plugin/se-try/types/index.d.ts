export type Status = {
  row: string
  step: string
  lines: string[]
  link: string
  case: string
  tick: number
  // From .se/status-mock.json: sample values, as nothing produces them yet.
  version?: string
  newest?: string
  counts?: Record<string, number | string>
}

declare module 'claude-code' {
  interface PluginState {
    'se-try': { status: Status | null; isOpen: boolean }
  }
}
