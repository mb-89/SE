// AB5 try kit (throw-away), second round: the owner's two-line status band.
// It reads .se/status.json (VC2.2's real state words, from sewords, or written by hand where sewords cannot be
// built) and .se/status-mock.json (sample version and counts: nothing produces those yet), and draws one band:
//   line 1  SE<major><*> Q.. N.. S.. I.. W.. E.. C..                        [+]
//   line 2  STATE <state words>
//   [+]     one separator line, then one line per item: what it is and the slash command for more.
// Monospaced, every slot reserved, nothing opens on hover, no badge, no row under the prompt.
// Count colours: 0 or unknown is grey; Q N S I are plain text, W is the warning colour, E and C the error colour.
import { atom, read, update } from 'claude-code'
import type { Register } from 'claude-code'

import type { Status } from '../types'

const FILE = '.se/status.json'
const MOCK = '.se/status-mock.json'
const status = atom({ plugin: 'se-try', key: 'status' } as const, null)
const isOpen = atom({ plugin: 'se-try', key: 'isOpen' } as const, false)

const KEYS = ['Q', 'N', 'S', 'I', 'W', 'E', 'C'] as const
// The same words as `se status <letter>` (kinds() in se/internal/cli/line.go, AB5.2). `/se:status <letter>` lists
// what is behind one count; `/se:status` gives all seven. Both are real commands (plugin/se/skills/status).
const MEANING: Record<string, string> = {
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
// "SE13*": the major version and the star, no gaps, always five cells.
const head = (s: Status) => `SE${s.version ? s.version.split('.')[0] : '??'}${newer(s) ? '*' : ' '}`.padEnd(5).slice(0, 5)

export const register: Register = on => {
  on('session.start', async ($, e, next) => {
    $.ui.status(undefined) // the band is the only drawing; clears a row an older version left
    let last = ''
    $.clock.every(1000, async () => {
      let raw = '', mock = ''
      try { raw = await $.fs.read(FILE) } catch { raw = '' }
      try { mock = await $.fs.read(MOCK) } catch { mock = '' }
      if (raw + '\n' + mock === last) return
      last = raw + '\n' + mock
      let s: Status | null = null
      try { s = JSON.parse(raw) as Status } catch { s = null }
      if (s) { try { s = { ...s, ...(JSON.parse(mock) as Partial<Status>) } } catch { /* no sample values */ } }
      await update($, status, () => s)
    })
    return next(e)
  })

  on('ui.render', { component: 'AbovePrompt' }, async ($, e, next) => {
    const s = await read($, status)
    if (!s) return next(e)
    const open = await read($, isOpen)
    const { Box, Text, Button, Link } = $.ui.resolve(e) as any

    // One count: its letter and two digits, grey at 0 or unknown, else plain or its colour.
    const count = (k: string) => {
      const v = s.counts?.[k]
      const text = k + two(v)
      if (!live(v)) return <Text key={`n${k}`} dimColor>{text}</Text>
      return COLOR[k] ? <Text key={`n${k}`} color={COLOR[k]}>{text}</Text> : <Text key={`n${k}`}>{text}</Text>
    }
    const countsLine = KEYS.flatMap((k, i) => (i ? [<Text key={`g${k}`}> </Text>, count(k)] : [count(k)]))

    // One dashboard line: a label in the six-cell column, what it is, and the slash command on the right.
    const row = (k: string, label: any, what: string, cmd: string) => (
      <Box key={k} flexDirection="row">
        <Box width={6}>{typeof label === 'string' ? <Text weight="semibold">{label}</Text> : label}</Box>
        <Box flexGrow={1}><Text dimColor wrap="truncate-end">{what}</Text></Box>
        <Text>{cmd}</Text>
      </Box>
    )
    const version = s.version
      ? `SE ${s.version}${s.newest ? `, newest ${s.newest}` : ''}${newer(s) ? ': * a newer SE is available' : ''}`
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
          <Box flexGrow={1}><Text wrap="truncate-end">{s.step}</Text></Box>
        </Box>
        {open ? (
          <Box flexDirection="column">
            <Text dimColor wrap="clip">{'─'.repeat(240)}</Text>
            {row('v', head(s).trimEnd(), version, '/se:update')}
            {row('st', 'STATE', s.step, '/se:status')}
            {(s.lines.length ? s.lines : []).map((l, i) => row(`l${i}`, '', l, ''))}
            {KEYS.map(k => row(`c${k}`, count(k), MEANING[k], `/se:status ${k}`))}
            {s.link ? (
              <Box key="lk" flexDirection="row">
                <Box width={6}><Text weight="semibold">PAGE</Text></Box>
                <Box flexGrow={1}><Text dimColor wrap="truncate-end">the branch on its host</Text></Box>
                <Link href={s.link} label="open" />
              </Box>
            ) : null}
          </Box>
        ) : null}
      </Box>
    )
  })
}
