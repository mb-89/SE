// The feed .se/status.json, as statusbar.Refresh writes it (statusbar.Feed). A value that is not known is absent.
export type Status = {
  version?: string // the full SE version, for example 7.2.0
  update?: boolean // a newer SE is out (install/record): the band shows *
  counts?: Record<string, number | string>
  step?: string // the state text of line 2
  beat?: number // the daemon's time of the write, Unix ms (AB5.4)
}

declare module 'claude-code' {
  interface PluginState {
    se: { status: Status; isOpen: boolean; hubDown: boolean }
  }
}
