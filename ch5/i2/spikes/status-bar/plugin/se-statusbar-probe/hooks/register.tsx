// SP6 route B: the row file is read on a timer and pinned under the prompt.
// It also draws one band row above the prompt with links, for case C6.
import type { Register } from 'claude-code'

const ROW = '.se/status.txt'

export const register: Register = on => {
  on('session.start', async ($, e, next) => {
    let last = ''
    let n = 0
    $.clock.every(1000, async () => {
      let text = ''
      n += 1
      // With no writer (the person's check), show a sample row with the probe's own counter.
      try { text = (await $.fs.read(ROW)).trim() } catch { text = `SE probe · sample row · Q 2 · N 1 · ? · tick ${Math.floor(n / 2)}` }
      if (text !== last) { last = text; $.ui.status(text) }
    })
    return next(e)
  })

  on('ui.render', { component: 'AbovePrompt' }, ($, e, next) => {
    const { Box, Text, Link } = $.ui.resolve(e)
    return (
      <Box>
        <Text>SE </Text>
        <Link href="https://code.claude.com/docs/en/statusline" label="? help" />
        <Text> </Text>
        <Link href="http://localhost:7300/cockpit/queue" label="Q cockpit" />
      </Box>
    )
  })
}
