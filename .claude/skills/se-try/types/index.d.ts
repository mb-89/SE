export type Status = { row: string; step: string; lines: string[]; link: string; case: string; tick: number }

declare module 'claude-code' {
  interface PluginState {
    'se-try': { status: Status | null; isOpen: boolean }
  }
}
