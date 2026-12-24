// SE's status band (DEC-U61): one band above the prompt, always two lines, every slot reserved.
//   line 1  SE<major><*> Q.. N.. S.. I.. W.. E.. C..                         [+]
//   line 2  STATE <state text>                                              [?]
//   [+]     one separator line, then one line per item: what it is and the slash command for more.
// It reads the feed .se/status.json, which SE's daemon writes when what it shows changes, from work/state and
// install/record (statusbar.Writer.Refresh), and asks the door that the feed names whether the daemon runs (AB5.4). No answer:
// C!! and the hub down on line 2. A folder that is no SE project has no feed: the band shows the version, ?? in each
// count, and that no project is here yet; above projects it
// shows the sum of their counts, and the state of each in its turn; in a repository, that it found no marker of SE (sio.MarkOf). The sign that SE is there is this band: the agent does
// not introduce itself. [?] puts /se:help in the prompt box, on each surface that has one. Nothing opens on hover; no badge; no row under the prompt. It ships in SE's generated plugin se.
import { atom, read, update } from 'claude-code'
import type { Register } from 'claude-code'

import type { Status } from '../types'

const FILE = '.se/status.json'
const VERSION = '' // the plugin's generator writes SE's version here
const HELP = '/se:help'
const NO_PROJECT = 'no project here yet: say what you want to build'
const NO_MARKER = '' // the plugin's generator writes the sentence here (msg.NoMarker)
const MARKER = '' // the plugin's generator writes the pattern of the line that marks an SE project here (sio.MarkLine)
const UPDATES = '' // the plugin's generator writes the path here: what RUNME would take now (install.UpdatesFile)
const FOLDERS = '' // the plugin's generator writes the path here: the feeds of folders above projects (statusbar.FoldersFile)
const TURN_MS = 10_000 // how long line 2 shows one of several projects
const status = atom({ plugin: 'se', key: 'status' } as const, {} as Status)
const theirs = atom({ plugin: 'se', key: 'theirs' } as const, false) // a repository with no feed of SE
const isOpen = atom({ plugin: 'se', key: 'isOpen' } as const, false)
const updates = atom({ plugin: 'se', key: 'updates' } as const, [] as string[])

const turn = atom({ plugin: 'se', key: 'turn' } as const, 0) // which of several projects line 2 shows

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

// AB5.4: the feed does not say whether the daemon still runs, for each write costs the machine more than a question. So
// the band asks SE's local door every TICK_MS. No answer for SILENT_MS: the hub does not run, and no sentinel checks the
// agent's tool calls (DEC-U84 lets them pass). One question without an answer says little: a daemon hands over to the
// next one, or the machine is busy. A feed with no door says nothing of it, and so does a question that did not reach
// the door: a rule of the harness or a proxy refused it.
const TICK_MS = 2_000
const WAIT_MS = 4_000
const SILENT_MS = 10_000
// The answer has a mark of all files that a band reads (statusbar.Above.Mark). While it stays, the band opens none of them: a
// virus scanner can look at each open. REREAD ticks later it reads them all the same, for what a person changes by hand.
const MARK = 'x-se-mark'
const REREAD = 30
const REREAD_SILENT = 5 // no hub runs, so nobody writes them; a new hub on another port writes the feed
const NO_ANSWER = /ECONNREFUSED|ConnectionRefused|ECONNRESET|no complete answer within/
const DOWN = 'SE hub not running: tool calls are not checked. Remedy: start a new session.'
const asks = async ($: any, door: unknown): Promise<{ silent: boolean; mark?: string }> => {
  if (!Number.isInteger(door)) return { silent: false }
  try {
    const answer = await $.http.fetch(`http://127.0.0.1:${door}/alive`, { timeoutMs: WAIT_MS })
    const mark = Object.entries(answer?.headers ?? {}).find(([k]) => k.toLowerCase() === MARK)?.[1]
    return { silent: false, mark: mark ? String(mark) : undefined }
  } catch (e: any) {
    return { silent: NO_ANSWER.test(String(e?.message)) }
  }
}
const hubDown = atom({ plugin: 'se', key: 'hubDown' } as const, false)

const version = (s: Status) => s.version || VERSION
const major = (s: Status) => (/^\d+/.test(version(s)) ? version(s).split('.')[0] : '??')
const noProject = (s: Status) => !s.projects && Object.keys(s.counts ?? {}).length === 0 && !s.step
// "SE7  ", "SE13*": the major version and the star cell, always five cells.
const head = (s: Status, isOld: boolean) => `SE${major(s)}${isOld ? '*' : ' '}`.padEnd(5).slice(0, 5)

// parse reads the words file; a file that is missing or not JSON gives {}: every slot ??.
export const parse = (raw: string): Status => {
  try {
    const v = JSON.parse(raw)
    return v && typeof v === 'object' && !Array.isArray(v) ? (v as Status) : {}
  } catch {
    return {}
  }
}

// marked says whether se.yaml has the marker of SE. Which project without it is one of SE too, only the program knows: it
// writes the feed there.
const marked = async ($: any) => {
  try { return new RegExp(MARKER, 'm').test(await $.fs.read('se.yaml')) } catch { return false }
}

export const register: Register = on => {
  on('session.start', async ($, e, next) => {
    let last: string | null = null
    let old: string | null = null // the feed from before, while it can be the one of a project that left SE
    let first = true
    let door: unknown // of the feed as read last
    let since: number | null = null // when the door first gave no answer; null: it answers
    let ticking = false
    let mark: string | undefined // of the files as read last; undefined: the door gives none
    let ticks = 0 // since the files were read
    const load = async () => {
      let news: string[] = [] // also in a folder with no feed: SE belongs to the machine
      try { news = String(await $.fs.read(UPDATES)).split('\n').filter(l => l.trim()) } catch { news = [] }
      if (news.join() !== (await read($, updates)).join()) await update($, updates, () => news)
      let raw = ''
      try { raw = await $.fs.read(FILE) } catch { raw = '' }
      if (first && raw && !(await marked($))) old = raw
      first = false
      if (raw === old) raw = '' // the daemon takes it away, or writes a new one: then SE manages the project
      else old = null
      let git = false
      for (const f of ['.git/HEAD', '.git']) { // a linked working tree has a file .git
        if (!raw && !git) try { git = Boolean(await $.fs.read(f)) } catch { git = false }
      }
      if (git) git = !(await marked($)) // a fresh clone of an SE project has no feed yet
      if (git !== (await read($, theirs))) await update($, theirs, () => git)
      if (!raw) {
        let all: any = {}
        try { all = JSON.parse(String(await $.fs.read(FOLDERS))) } catch { all = {} }
        raw = JSON.stringify((git ? null : all?.[e.cwd]) ?? all?.[''] ?? {}) // SE itself stands in any folder
      }
      const s = parse(raw)
      door = s.door
      if (raw === last) return
      last = raw
      await update($, status, () => s)
    }
    // tick keeps hubDown, and reads the files when they can be others. A door that hangs holds it up for WAIT_MS.
    const tick = async () => {
      if (ticking) return
      ticking = true
      try {
        const now = await $.clock.now()
        const answer = await asks($, door)
        if (!answer.silent) since = null
        else since ??= now
        const isDown = since !== null && now - since >= SILENT_MS
        if (isDown !== (await read($, hubDown))) await update($, hubDown, () => isDown) // redraws only on a change
        ticks++
        const same = answer.silent ? ticks < REREAD_SILENT : answer.mark !== undefined && answer.mark === mark && ticks < REREAD
        if (same) return
        await load()
        mark = answer.mark // asked before the read: a write between the two gives another one
        ticks = 0
      } finally { ticking = false }
    }
    await load()
    $.clock.every(TICK_MS, tick) // the SessionStart hook can write the file after this hook ran
    $.clock.every(TURN_MS, async () => {
      if (((await read($, status)).projects?.length ?? 0) > 1) await update($, turn, n => n + 1)
    })
    return next(e)
  })

  on('ui.render', { component: 'AbovePrompt' }, async ($, e, next) => {
    if (e.props.hasSurvey) return next(e) // a survey holds the band
    const s = await read($, status)
    const news = await read($, updates)
    const open = await read($, isOpen)
    const isDown = await read($, hubDown)
    const foreign = await read($, theirs)
    const { Box, Text, Button } = $.ui.resolve(e) as any
    // The last cell of a line, at the far right: it keeps its place, and the text left of it is cut.
    const atRight = (cell: any) => <Box flexShrink={0} marginLeft={1}>{cell}</Box>

    // One count: its letter and two digits, grey at 0 or unknown, else plain or its colour.
    const count = (k: string) => {
      if (k === 'C' && isDown) return <Text key="nC" color="error" weight="semibold">C!!</Text>
      const v = s.counts?.[k]
      const text = k + two(v)
      if (!live(v)) return <Text key={`n${k}`} dimColor>{text}</Text>
      return COLOR[k] ? <Text key={`n${k}`} color={COLOR[k]}>{text}</Text> : <Text key={`n${k}`}>{text}</Text>
    }
    const countsLine = KEYS.flatMap((k, i) => (i ? [<Text key={`g${k}`}> </Text>, count(k)] : [count(k)]))
    const at = s.projects?.[(await read($, turn)) % s.projects.length]
    const step = isDown ? DOWN : at ? `${at.name}: ${at.step || '??'}` : noProject(s) ? (foreign ? NO_MARKER : NO_PROJECT) : s.step && s.step.trim() ? s.step : '??'

    // One dashboard line: a label in the six-cell column, what it is, and the slash command on the right.
    const row = (k: string, label: any, what: string, cmd: string) => (
      <Box key={k} flexDirection="row">
        <Box width={6} flexShrink={0}>{typeof label === 'string' ? <Text weight="semibold">{label}</Text> : label}</Box>
        <Box flexGrow={1} flexShrink={1} minWidth={0}><Text dimColor wrap="truncate-end">{what}</Text></Box>
        {atRight(<Text>{cmd}</Text>)}
      </Box>
    )
    const versionText = version(s)
      ? `SE ${version(s)}${s.date ? `, ${s.date}` : ''}`
      : 'SE version not known'

    // Whose they are: "SE 3, rig 1: open notes".
    const whose = (k: string) => s.projects?.filter(p => live(p.counts?.[k])).map(p => `${p.name} ${p.counts?.[k]}`).join(', ')
    const meaning = (k: (typeof KEYS)[number]) => (whose(k) ? `${whose(k)}: ` : '') + MEANING[k]

    // The question is the person's: help only begins the line, and never writes over a draft.
    const help = async () => {
      const draft = (await $.prompt.read()).text
      const done = draft.trim() === '' && (await $.prompt.fill({ text: HELP + ' ' })).isFilled
      if (!done) $.ui.toast(`Help: type ${HELP} <question>`)
    }

    return (
      <Box key="se-band" mono flexDirection="column">
        <Box key="line1" flexDirection="row">
          <Box flexGrow={1} flexShrink={1} minWidth={0}>
            <Text wrap="truncate-end"><Text weight="semibold">{head(s, news.length > 0)}</Text> {countsLine}{s.part ? '+' : ''}</Text>
          </Box>
          {atRight(<Button key="more" plain label={open ? '[-]' : '[+]'} onPress={() => update($, isOpen, v => !v)} />)}
        </Box>
        <Box key="line2" flexDirection="row">
          <Box width={6} flexShrink={0}><Text weight="semibold">STATE</Text></Box>
          <Box flexGrow={1} flexShrink={1} minWidth={0}>
            {isDown ? <Text wrap="truncate-end" color="error">{step}</Text> : <Text wrap="truncate-end">{step}</Text>}
          </Box>
          {atRight(<Button key="help" plain label="[?]" onPress={help} />)}
        </Box>
        {open ? (
          <Box flexDirection="column">
            <Text dimColor wrap="clip">{'─'.repeat(240)}</Text>
            {row('h', '[?]', 'ask about a word, a letter or a number of SE', HELP)}
            {row('v', head(s, news.length > 0).trimEnd(), versionText, '/se:status')}
            {news.map((l, i) => row(`u${i}`, '', l, 'say: update SE'))}
            {KEYS.map(k => row(`c${k}`, count(k), k === 'C' && isDown ? DOWN : meaning(k), `/se:status ${k}`))}
          </Box>
        ) : null}
      </Box>
    )
  })
}
