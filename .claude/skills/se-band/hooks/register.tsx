// SE's status band (DEC-U61): one band above the prompt, always two lines, every slot reserved.
//   line 1  SE<major><*> Q.. N.. S.. I.. W.. E.. C..                        [+]
//   line 2  STATE <state text>
//   [+]     one separator line, then one line per item: what it is and the slash command for more.
// It reads .se/status.json, which .claude/se-status.sh writes at session start. With no file, it draws ?? in every
// slot, so the band shows from session start. Nothing opens on hover; no badge; no row under the prompt.
import { atom, read, update } from 'claude-code'
import type { Register } from 'claude-code'

import type { Status } from '../types'

const FILE = '.se/status.json'
const status = atom({ plugin: 'se-band', key: 'status' } as const, {} as Status)
const isOpen = atom({ plugin: 'se-band', key: 'isOpen' } as const, false)

const KEYS = ['Q', 'N', 'S', 'I', 'W', 'E', 'C'] as const
// The same words as `se status <letter>` (kinds() in se/internal/cli/line.go).
const MEANING: Record<(typeof KEYS)[number], string> = {
  Q: 'items wait for you',
  N: 'open notes',
  S: 'specification issues: trace errors, suspects, unneeded items',
  I: 'open findings: info',
  W: 'open findings: warnings',
  E: 'open findings: errors',
  C: 'open findings: critical',
}
const COLOR: Record<string, string> = { W: 'warning', E: 'error', C: 'error' }

// Two digits per count: 99 means 99 or more, ?? means not known.
const two = (v: unknown) =>
  typeof v === 'number' ? (v >= 99 ? '99' : String(Math.max(0, Math.floor(v))).padStart(2, '0')) : '??'
const live = (v: unknown) => typeof v === 'number' && v > 0

const parts = (v?: string) => (v ?? '').split('.').map(n => parseInt(n, 10) || 0)
const newer = (s: Status) => {
  if (!s.version || !s.newest) return false
  const a = parts(s.newest), b = parts(s.version)
  for (let i = 0; i < 3; i++) if ((a[i] ?? 0) !== (b[i] ?? 0)) return (a[i] ?? 0) > (b[i] ?? 0)
  return false
}
const major = (s: Status) => (s.version && /^\d+/.test(s.version) ? s.version.split('.')[0] : '??')
// "SE7  ", "SE13*": the major version and the star cell, always five cells.
const head = (s: Status) => `SE${major(s)}${newer(s) ? '*' : ' '}`.padEnd(5).slice(0, 5)

// parse reads the words file; a file that is missing or not JSON gives {}: every slot ??.
export const parse = (raw: string): Status => {
  try {
    const v = JSON.parse(raw)
    return v && typeof v === 'object' && !Array.isArray(v) ? (v as Status) : {}
  } catch {
    return {}
  }
}

export const register: Register = on => {
  on('session.start', async ($, e, next) => {
    let last: string | null = null
    const load = async () => {
      let raw = ''
      try { raw = await $.fs.read(FILE) } catch { raw = '' }
      if (raw === last) return
      last = raw
      await update($, status, () => parse(raw))
    }
    await load()
    $.clock.every(2000, load) // the SessionStart hook can write the file after this hook ran
    return next(e)
  })

  on('ui.render', { component: 'AbovePrompt' }, async ($, e, next) => {
    if (e.props.hasSurvey) return next(e) // a survey holds the band
    const s = await read($, status)
    const open = await read($, isOpen)
    const { Box, Text, Button } = $.ui.resolve(e) as any

    // One count: its letter and two digits, grey at 0 or unknown, else plain or its colour.
    const count = (k: string) => {
      const v = s.counts?.[k]
      const text = k + two(v)
      if (!live(v)) return <Text key={`n${k}`} dimColor>{text}</Text>
      return COLOR[k] ? <Text key={`n${k}`} color={COLOR[k]}>{text}</Text> : <Text key={`n${k}`}>{text}</Text>
    }
    const countsLine = KEYS.flatMap((k, i) => (i ? [<Text key={`g${k}`}> </Text>, count(k)] : [count(k)]))
    const step = s.step && s.step.trim() ? s.step : '??'

    // One dashboard line: a label in the six-cell column, what it is, and the slash command on the right.
    const row = (k: string, label: any, what: string, cmd: string) => (
      <Box key={k} flexDirection="row">
        <Box width={6}>{typeof label === 'string' ? <Text weight="semibold">{label}</Text> : label}</Box>
        <Box flexGrow={1}><Text dimColor wrap="truncate-end">{what}</Text></Box>
        <Text>{cmd}</Text>
      </Box>
    )
    const version = s.version
      ? `SE ${s.version}${s.newest ? `, newest ${s.newest}` : ''}`
      : 'SE version not known'

    return (
      <Box key="se-band" mono flexDirection="column">
        <Box flexDirection="row">
          <Box flexGrow={1}>
            <Text wrap="truncate-end"><Text weight="semibold">{head(s)}</Text> {countsLine}</Text>
          </Box>
          <Button key="more" plain label={open ? '[-]' : '[+]'} onPress={() => update($, isOpen, v => !v)} />
        </Box>
        <Box flexDirection="row">
          <Box width={6}><Text weight="semibold">STATE</Text></Box>
          <Box flexGrow={1}><Text wrap="truncate-end">{step}</Text></Box>
        </Box>
        {open ? (
          <Box flexDirection="column">
            <Text dimColor wrap="clip">{'─'.repeat(240)}</Text>
            {row('v', head(s).trimEnd(), version, '')}
            {row('st', 'STATE', step, '/se:status')}
            {KEYS.map(k => row(`c${k}`, count(k), MEANING[k], `/se:status ${k}`))}
          </Box>
        ) : null}
      </Box>
    )
  })
}
