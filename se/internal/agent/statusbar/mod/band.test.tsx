import { expect, mock, test } from 'claude-code/testing'

const BAND = {
  plugin: 'se',
  component: 'AbovePrompt',
  props: {
    hasSurvey: false,
    isCollapsed: false,
    isWorking: false,
    maxRows: 20,
    bodyColumns: 60,
    scroll: { offset: 0, bodyRows: 20 },
    view: {},
  },
} as const
const SURFACES = ['terminal', 'desktop', 'vscode', 'mobile'] as const

// start raises session.start with the words file given (undefined: no file), as the engine does. git: the folder is a
// repository; se: it is an SE project, or the text of its se.yaml.
const start = async ($: any, on: any, file?: string, now = 0, git = false, se: boolean | string = file !== undefined, updates = '') => {
  on('clock.now', () => ({ value: now }))
  on('fs.read', (_: unknown, e: any) => {
    if (String(e?.path ?? e).endsWith('/updates')) return { value: updates }
    if (String(e?.path ?? e).includes('.git')) return { value: git ? 'ref: refs/heads/main' : '' }
    if (String(e?.path ?? e).includes('se.yaml')) return { value: typeof se === 'string' ? se : se ? 'project:\n  name: demo\n' : '' }
    if (file === undefined) throw new Error('ENOENT: no such file or directory')
    return { value: file }
  })
  on('clock.every', () => ({ value: undefined }))
  on('session.start', (_: unknown, e: any) => ({ cwd: e.cwd }))
  await $.session.start({ cwd: '/', surface: 'desktop', isInteractive: true })
}

test('with no words file, the band shows ?? in every slot, on every surface', async ($, on) => {
  await start($, on)
  for (const surface of SURFACES) {
    const ui = await $.ui.mount({ ...BAND, surface })
    expect((await ui.find({ type: 'Text', text: /^SE/ }))?.text).toMatch(/^SE(\d+|\?\?) +Q\?\? N\?\? S\?\? I\?\? W\?\? E\?\? C\?\?$/)
    for (const k of ['Q', 'N', 'S', 'I', 'W', 'E', 'C']) expect(await ui.find({ type: 'Text', text: k + '??' })).toBeDefined()
    expect(await ui.find({ type: 'Text', text: 'STATE' })).toBeDefined()
    expect(await ui.find({ type: 'Text', text: 'no project here yet: say what you want to build' })).toBeDefined()
    await ui.unmount()
  }
})

test('a repository with no marker of SE: the band stays, with ?? in each count, and says what it found', async ($, on) => {
  await start($, on, undefined, 0, true)
  const ui = await $.ui.mount({ ...BAND, surface: 'terminal' })
  expect(await ui.find({ type: 'Text', text: 'No SE marker found: SE does not manage this project' })).toBeDefined()
  for (const k of ['Q', 'N', 'S', 'I', 'W', 'E', 'C']) expect(await ui.find({ type: 'Text', text: k + '??' })).toBeDefined()
  await ui.unmount()
})

test('a fresh clone of an SE project has no feed yet, and is not somebody else\'s', async ($, on) => {
  await start($, on, undefined, 0, true, true)
  const ui = await $.ui.mount({ ...BAND, surface: 'terminal' })
  expect(await ui.find({ type: 'Text', text: /^No SE marker/ })).toBeUndefined()
  await ui.unmount()
})

test('a project whose se.yaml went: the band does not show its old feed, not even for a moment', async ($, on) => {
  await start($, on, '{ "version": "7.4.0", "step": "every step is green", "counts": { "N": 1 } }', 0, true, false)
  const ui = await $.ui.mount({ ...BAND, surface: 'terminal' })
  expect(await ui.find({ type: 'Text', text: 'every step is green' })).toBeUndefined()
  expect(await ui.find({ type: 'Text', text: /^No SE marker/ })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: 'N??' })).toBeDefined()
  await ui.unmount()
})

// The words of a se.yaml with a section of another tool only: it is no SE project (sio.MarkOf).
const OTHER = 'runme:\n  need: git\n  run: x\n'

test('a se.yaml of other tools is no marker of SE', async ($, on) => {
  await start($, on, undefined, 0, true, OTHER)
  const ui = await $.ui.mount({ ...BAND, surface: 'terminal' })
  expect(await ui.find({ type: 'Text', text: /^No SE marker/ })).toBeDefined()
  await ui.unmount()
})

test('a project that left SE, with a se.yaml of other tools: its old feed does not show', async ($, on) => {
  await start($, on, '{ "version": "7.4.0", "step": "every step is green", "counts": { "N": 1 } }', 0, true, OTHER)
  const ui = await $.ui.mount({ ...BAND, surface: 'terminal' })
  expect(await ui.find({ type: 'Text', text: 'every step is green' })).toBeUndefined()
  expect(await ui.find({ type: 'Text', text: /^No SE marker/ })).toBeDefined()
  await ui.unmount()
})

test('a project of SE from before the marker: the feed shows once the program writes it anew', async ($, on) => {
  const clock = mock.clock(on)
  let feed = '{ "version": "7.4.0", "step": "an old step" }'
  on('fs.read', (_: unknown, e: any) => {
    const path = String(e?.path ?? e)
    return { value: path.endsWith('/updates') ? '' : path.includes('.git') ? 'ref: refs/heads/main' : path.includes('se.yaml') ? 'steps: {}\n' : feed }
  })
  on('session.start', (_: unknown, e: any) => ({ cwd: e.cwd }))
  await $.session.start({ cwd: '/', surface: 'desktop', isInteractive: true })
  feed = '{ "version": "7.4.0", "step": "a new step" }'
  await clock.advance(2000)
  const ui = await $.ui.mount({ ...BAND, surface: 'terminal' })
  expect(await ui.find({ type: 'Text', text: 'a new step' })).toBeDefined()
  await ui.unmount()
})

test('a feed with the version only: the major version, the rest ??', async ($, on) => {
  await start($, on, '{ "version": "7.4.0", "counts": {} }')
  const ui = await $.ui.mount({ ...BAND, surface: 'mobile' })
  // Line 1 keeps every slot: five cells for SE<major><*>, a space, then the seven counts.
  expect((await ui.find({ type: 'Text', text: /^SE7/ }))?.text).toBe('SE7   Q?? N?? S?? I?? W?? E?? C??')
  expect(await ui.find({ type: 'Text', text: 'Q??' })).toBeDefined()
  await ui.unmount()
})

test('counts from se status: two digits, 99 for 99 or more, ?? for not known', async ($, on) => {
  await start($, on, '{ "version": "7.4.0", "step": "iteration 2", "counts": {"Q": 3, "W": 1, "C": 120} }')
  const ui = await $.ui.mount({ ...BAND, surface: 'desktop' })
  expect(await ui.find({ type: 'Text', text: 'Q03' })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: 'W01' })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: 'C99' })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: 'N??' })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: 'iteration 2' })).toBeDefined()
  await ui.unmount()
})

test('findings that are not whole: one + after the counts', async ($, on) => {
  await start($, on, '{ "version": "7.4.0", "part": true, "counts": {"Q": 3, "I": 0, "W": 1, "E": 0, "C": 0} }')
  const ui = await $.ui.mount({ ...BAND, surface: 'desktop' })
  expect((await ui.find({ type: 'Text', text: /^SE7/ }))?.text).toBe('SE7   Q03 N?? S?? I00 W01 E00 C00+')
  await ui.unmount()
})

test('a words file that is not JSON gives ?? and no error', async ($, on) => {
  await start($, on, 'not json')
  const ui = await $.ui.mount({ ...BAND, surface: 'terminal' })
  expect(await ui.find({ type: 'Text', text: 'E??' })).toBeDefined()
  await ui.unmount()
})

test('a survey holds the band: the band yields', async ($, on) => {
  on('ui.render', ($: any, e: any) => {
    const { Text } = $.ui.resolve(e)
    return <Text>survey</Text>
  })
  await start($, on, '{ "version": "7.4.0" }')
  const ui = await $.ui.mount({ ...BAND, props: { ...BAND.props, hasSurvey: true }, surface: 'desktop' })
  expect(await ui.find({ type: 'Text', text: 'STATE' })).toBeUndefined()
  await ui.unmount()
})

test('[+] opens the dashboard with the slash command for each count', async ($, on) => {
  await start($, on, '{ "version": "7.4.0", "counts": {} }')
  const ui = await $.ui.mount({ ...BAND, surface: 'desktop' })
  expect(await ui.find({ type: 'Text', text: '/se:status S' })).toBeUndefined()
  await ui.press({ key: 'more' })
  expect(await ui.find({ type: 'Text', text: '/se:status S' })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: 'SE 7.4.0' })).toBeDefined()
  // The version row carries /se:status; the dashboard does not repeat the STATE line (DEC-U62).
  expect(await ui.find({ type: 'Text', text: '/se:status' })).toBeDefined()
  const band = await ui.find({ type: 'Box', key: 'se-band' })
  expect(JSON.stringify(band).split('"STATE"').length - 1).toBe(1)
  await ui.unmount()
})

// The last cell of a line holds its button. It never shrinks, so the text before it is cut, and both stand in one column.
const lastCell = async (ui: any, line: string) => {
  const cells = (await ui.find({ type: 'Box', key: line })).children
  const cell = JSON.parse(JSON.stringify(cells[cells.length - 1]))
  return { label: /"label":"(...)"/.exec(JSON.stringify(cell))?.[1], place: cell.props, before: JSON.stringify(cells.slice(0, -1)) }
}

test('[?] stands under [+] at the far right, also with the dashboard open, a long state and no marker', async ($, on) => {
  const long = 'a long state '.repeat(40)
  const feed = JSON.stringify({ version: '7.4.0', step: long, counts: {} })
  const see = async (surface: (typeof SURFACES)[number], state: string) => {
    const ui = await $.ui.mount({ ...BAND, surface })
    for (const more of ['[+]', '[-]']) {
      const [one, two] = [await lastCell(ui, 'line1'), await lastCell(ui, 'line2')]
      expect([one.label, two.label]).toEqual([more, '[?]'])
      expect(one.place).toEqual(two.place)
      expect(two.place.flexShrink).toBe(0)
      expect(one.before).not.toContain('[?]')
      expect(two.before).toContain(state)
      expect(two.before).toContain('truncate-end')
      await ui.press({ key: 'more' }) // opens it, then closes it again
    }
    await ui.unmount()
  }
  await start($, on, feed)
  for (const surface of SURFACES) await see(surface, long.trim())
})

test('[?] stands there in a repository with no marker too', async ($, on) => {
  await start($, on, undefined, 0, true)
  const ui = await $.ui.mount({ ...BAND, surface: 'terminal' })
  const line = await lastCell(ui, 'line2')
  expect(line.label).toBe('[?]')
  expect(line.before).toContain('No SE marker found')
  await ui.unmount()
})

test('[?] puts /se:help in the prompt box, on every surface, and keeps a draft', async ($, on) => {
  let draft = ''
  let filled: string[] = []
  let toasts = 0
  on('prompt.read', () => ({ value: { text: draft, cursor: 0 } }))
  on('prompt.fill', (_: unknown, e: any) => { filled.push(e.text); return { isFilled: true } })
  on('ui.toast', () => { toasts++; return { value: undefined } })
  await start($, on, '{ "version": "7.4.0", "counts": {} }')
  for (const surface of SURFACES) {
    filled = []
    const ui = await $.ui.mount({ ...BAND, surface })
    await ui.press({ key: 'help' })
    expect(filled).toEqual(['/se:help '])
    await ui.unmount()
  }
  draft = 'half a sentence'
  filled = []
  const ui = await $.ui.mount({ ...BAND, surface: 'terminal' })
  await ui.press({ key: 'help' })
  expect(filled).toEqual([])
  expect(toasts).toBe(1)
  await ui.unmount()
})

test('RUNME would take a newer SE: * after the major version, and the dashboard says what', async ($, on) => {
  await start($, on, '{ "v": 1, "version": "7.4.0", "counts": {"Q": 0} }', 0, false, true, 'a newer version (a here, b there)\n')
  const ui = await $.ui.mount({ ...BAND, surface: 'vscode' })
  expect((await ui.find({ type: 'Text', text: /^SE7/ }))?.text).toBe('SE7*  Q00 N?? S?? I?? W?? E?? C??')
  await ui.press({ key: 'more' })
  expect(await ui.find({ type: 'Text', text: 'a newer version (a here, b there)' })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: 'say: update SE' })).toBeDefined()
  await ui.unmount()
})

test('the star stands in a folder with no project too: SE belongs to the machine', async ($, on) => {
  await start($, on, undefined, 0, false, false, 'a newer version\n')
  const ui = await $.ui.mount({ ...BAND, surface: 'desktop' })
  expect((await ui.find({ type: 'Text', text: /^SE/ }))?.text).toMatch(/^SE(\d+|\?\?)\* +Q\?\?/)
  await ui.unmount()
})

// AB5.4: the feed names SE's local door, and the band asks there whether the hub runs.
const fed = (door?: number) =>
  JSON.stringify({ v: 1, version: '7.4.0', step: 'iteration 2', counts: { Q: 3, C: 0 }, ...(door === undefined ? {} : { door }) })

// meet opens a session on the feed; answer answers each question to the door. It gives the clock and the questions.
const meet = async ($: any, on: any, feed: string, answer: () => any) => {
  const clock = mock.clock(on)
  const asked: string[] = []
  on('fs.read', (_: unknown, e: any) => {
    const path = String(e?.path ?? e)
    return { value: path.endsWith('/updates') ? '' : path.includes('.git') ? 'ref: refs/heads/main' : path.includes('se.yaml') ? 'project:\n  name: demo\n' : feed }
  })
  on('http.fetch', (_: unknown, e: any) => { asked.push(e.url); return answer() })
  on('session.start', (_: unknown, e: any) => ({ cwd: e.cwd }))
  await $.session.start({ cwd: '/', surface: 'desktop', isInteractive: true })
  return { clock, asked }
}
const alive = () => ({ value: { status: 204, ok: true, headers: {}, text: '' } })
const refused = () => ({ deny: 'failed: ECONNREFUSED: Unable to connect.' }) // the words of the engine for a port where nobody listens
const shows = async ($: any, text: string | RegExp, surface: (typeof SURFACES)[number] = 'desktop') => {
  const ui = await $.ui.mount({ ...BAND, surface })
  const found = await ui.find({ type: 'Text', text })
  await ui.unmount()
  return found !== undefined
}

test('the door stops to answer: C!! in red and the hub down on line 2 within 15 s, and the band as it was once it answers', async ($, on) => {
  let answer: () => any = alive
  const { clock, asked } = await meet($, on, fed(27190), () => answer())
  await clock.advance(5_000)
  expect(asked[0]).toBe('http://127.0.0.1:27190/alive')
  expect(await shows($, 'C00')).toBe(true)
  answer = refused
  await clock.advance(5_000)
  expect(await shows($, 'C!!')).toBe(false) // a daemon that hands over is silent for a moment too
  await clock.advance(5_000)
  await clock.advance(5_000)
  for (const surface of SURFACES) {
    expect(await shows($, 'C!!', surface)).toBe(true)
    expect(await shows($, /^SE hub not running/, surface)).toBe(true)
    expect(await shows($, 'iteration 2', surface)).toBe(false)
  }
  answer = alive
  await clock.advance(5_000)
  expect(await shows($, 'C!!')).toBe(false)
  expect(await shows($, 'iteration 2')).toBe(true)
})

const never: [string, number | undefined, () => any, number][] = [
  ['a door that answers', 27190, alive, 1],
  ['a feed with no door', undefined, refused, 0],
  ['a harness that lets no question through', 27190, () => ({ deny: 'a policy refuses it' }), 1],
]
for (const [what, door, answer, least] of never) {
  test(`${what}: the counts and the state as written`, async ($, on) => {
    const { clock, asked } = await meet($, on, fed(door), answer)
    for (let i = 0; i < 6; i++) await clock.advance(5_000)
    expect(asked.length >= least).toBe(true)
    expect(asked.length === 0).toBe(least === 0)
    expect(await shows($, 'C00')).toBe(true)
    expect(await shows($, 'C!!')).toBe(false)
    expect(await shows($, 'iteration 2')).toBe(true)
  })
}

// The answer of the door has a mark of the files that the band reads. A virus scanner can look at each open.
test('the band opens no file while the mark of the door stays, and shows a new feed within 2 s', async ($, on) => {
  const clock = mock.clock(on)
  let feed = fed(27190)
  let mark = 'a-1'
  let reads = 0
  on('fs.read', (_: unknown, e: any) => {
    reads++
    const path = String(e?.path ?? e)
    return { value: path.endsWith('/updates') ? '' : path.includes('se.yaml') ? 'project:\n  name: demo\n' : feed }
  })
  on('http.fetch', () => ({ value: { status: 204, ok: true, headers: { 'X-SE-Mark': mark }, text: '' } }))
  on('session.start', (_: unknown, e: any) => ({ cwd: e.cwd }))
  await $.session.start({ cwd: '/', surface: 'desktop', isInteractive: true })
  await clock.advance(2_000) // it knows the mark now
  reads = 0
  for (let i = 0; i < 20; i++) await clock.advance(2_000)
  expect(reads).toBe(0)
  expect(await shows($, 'iteration 2')).toBe(true)
  feed = feed.replace('iteration 2', 'iteration 3')
  mark = 'a-2'
  await clock.advance(2_000)
  expect(await shows($, 'iteration 3')).toBe(true)
  reads = 0
  for (let i = 0; i < 31; i++) await clock.advance(2_000)
  expect(reads).toBe(2) // once a minute it looks all the same: the feed and what RUNME would take
})

// folders opens a session in /w, with the file of the feeds of folders above projects.
const folders = async ($: any, on: any, all: object, git = false) => {
  const clock = mock.clock(on)
  const read: string[] = []
  on('fs.read', (_: unknown, e: any) => {
    const path = String(e?.path ?? e)
    read.push(path)
    if (path.endsWith('/folders.json')) return { value: JSON.stringify(all) }
    if (git && path.includes('.git')) return { value: 'ref: refs/heads/main' }
    throw new Error('ENOENT: no such file or directory')
  })
  on('session.start', (_: unknown, e: any) => ({ cwd: e.cwd }))
  await $.session.start({ cwd: '/w', surface: 'desktop', isInteractive: true })
  return { clock, read }
}
const SE = { v: 1, version: '7.4.0', date: '2026-12-23', counts: {} }
const TWO = { ...SE, counts: { N: 3, W: 0 }, projects: [
  { name: 'SE', counts: { N: 2, W: 0 }, step: 'iteration 2' }, { name: 'rig', counts: { N: 1 }, step: 'step 3.2' }] }

test('above two projects: the sum of the counts, whose they are, and the state of each for 10 s', async ($, on) => {
  const { clock, read } = await folders($, on, { '': SE, '/w': TWO })
  const ui = await $.ui.mount({ ...BAND, surface: 'desktop' })
  expect((await ui.find({ type: 'Text', text: /^SE/ }))?.text).toBe('SE7   Q?? N03 S?? I?? W00 E?? C??')
  expect(await ui.find({ type: 'Text', text: 'SE: iteration 2' })).toBeDefined()
  await ui.press({ key: 'more' })
  expect(await ui.find({ type: 'Text', text: 'SE 2, rig 1: open notes' })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: 'open findings: warnings' })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: 'SE 7.4.0, 2026-12-23' })).toBeDefined()
  await ui.unmount()
  await clock.advance(10_000)
  expect(await shows($, 'rig: step 3.2')).toBe(true)
  await clock.advance(10_000)
  expect(await shows($, 'SE: iteration 2')).toBe(true)
  expect([...new Set(read)].filter(p => /SE|rig/.test(p)).length).toBe(0) // it reads no file of a project
})

test('above one project the state stands still', async ($, on) => {
  const { clock } = await folders($, on, { '': SE, '/w': { ...TWO, projects: TWO.projects.slice(0, 1) } })
  await clock.advance(10_000)
  expect(await shows($, 'SE: iteration 2')).toBe(true)
})

for (const [what, git, text] of [['no project and none below', false, 'no project here yet: say what you want to build'],
  ['a repository of somebody else', true, 'No SE marker found: SE does not manage this project']] as [string, boolean, string][]) {
  test(`${what}: the version and the day of SE, no number, and the text`, async ($, on) => {
    await folders($, on, { '': SE, '/other': TWO }, git)
    const ui = await $.ui.mount({ ...BAND, surface: 'desktop' })
    expect((await ui.find({ type: 'Text', text: /^SE/ }))?.text).toBe('SE7   Q?? N?? S?? I?? W?? E?? C??')
    expect(await ui.find({ type: 'Text', text })).toBeDefined()
    await ui.press({ key: 'more' })
    expect(await ui.find({ type: 'Text', text: 'SE 7.4.0, 2026-12-23' })).toBeDefined()
    await ui.unmount()
  })
}
