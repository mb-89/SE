// AB5 try kit (throw-away). It reads .se/status.json, which sewords writes from VC2.2's real words, and shows
// them four ways, so the person sees which way works on which surface:
//   A  $.ui.status: one row under the prompt (terminal: with the prefix "⚠ se-try:").
//   B  a band row above the prompt: the words, a hover that reveals the long form, a [+] button that expands it
//      (a tap on the phone), and one https link.
//   C  desktop, VS Code, phone: a small SVG badge whose <title> is a native tooltip where the surface allows it.
//   D  terminal only: the StatusLine site, the same row with no prefix, and the link as OSC 8.
import { atom, read, update } from 'claude-code'
import type { Register } from 'claude-code'

import type { Status } from '../types'

const FILE = '.se/status.json'
const status = atom({ plugin: 'se-try', key: 'status' } as const, null)
const isOpen = atom({ plugin: 'se-try', key: 'isOpen' } as const, false)

const esc = (s: string) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')

export const register: Register = on => {
  on('session.start', async ($, e, next) => {
    let last = ''
    $.clock.every(1000, async () => {
      let raw = ''
      try { raw = await $.fs.read(FILE) } catch { raw = '' }
      if (raw === last) return
      last = raw
      let s: Status | null = null
      try { s = JSON.parse(raw) as Status } catch { s = null }
      await update($, status, () => s)
      $.ui.status(s ? `${s.row}  #${s.tick}` : 'SE · no words yet: run try-real.sh')
    })
    return next(e)
  })

  // B and C: the band row above the prompt.
  on('ui.render', { component: 'AbovePrompt' }, async ($, e, next) => {
    const s = await read($, status)
    if (!s) return next(e)
    const open = await read($, isOpen)
    const t = $.ui.resolve(e) as any
    const { Box, Text, Button, Link } = t
    const lines = s.lines.length ? s.lines : [s.step]
    const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="44" height="16"><title>${esc(lines.join('\n'))}</title>` +
      `<rect width="44" height="16" rx="4" fill="#3a6"/><text x="22" y="12" font-size="11" text-anchor="middle" fill="#fff">SE i</text></svg>`
    return (
      <Box key="se-band" flexDirection="column">
        <Box>
          {t.Svg && e.surface !== 'terminal' ? <t.Svg source={svg} alt={lines.join('; ')} width={44} height={16} isInteractive /> : null}
          <Text weight="semibold">SE </Text>
          <Text>{s.step}</Text>
          <Text dimColor> · {s.case} · #{s.tick} </Text>
          <Button key="more" plain label={open ? '[-]' : '[+]'} onPress={() => update($, isOpen, v => !v)} />
          {s.link ? <Text> </Text> : null}
          {s.link ? <Link href={s.link} label="open" /> : null}
        </Box>
        {open
          ? <Box flexDirection="column">{lines.map((l, i) => <Text key={`o${i}`} dimColor>  {l}</Text>)}</Box>
          : <Box flexDirection="column" display="none" hover={{ display: 'flex' }}>
              <Text dimColor>  (hover)</Text>
              {lines.map((l, i) => <Text key={`h${i}`} dimColor>  {l}</Text>)}
            </Box>}
      </Box>
    )
  })

  // D: the terminal's status line site, the row with no prefix.
  on('ui.render', { component: 'StatusLine' }, async ($, e, next) => {
    const s = await read($, status)
    if (!s) return next(e)
    const { Box, Text, Link } = $.ui.resolve(e)
    return (
      <Box>
        <Text>{s.row} </Text>
        {s.link ? <Link href={s.link} label="open" /> : null}
      </Box>
    )
  })
}
