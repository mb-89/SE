// The feed .se/status.json, as statusbar.Writer.Refresh writes it (statusbar.Feed). A value that is not known is absent.
export type Status = {
  version?: string // the full SE version, for example 1.2.3
  date?: string // the day of the commit that SE was installed from
  counts?: Record<string, number | string>
  step?: string // the state text of line 2
  part?: boolean // the findings are not of the whole tree with every rule: + after the counts
  projects?: { name: string; counts?: Record<string, number>; step?: string }[] // below a folder that is none itself (statusbar.Above)
  door?: number // the port of SE's local door, which says whether the hub runs (AB5.4)
}

declare module 'claude-code' {
  interface PluginState {
    se: { status: Status; isOpen: boolean; hubDown: boolean; theirs: boolean; updates: string[]; turn: number }
  }
}
