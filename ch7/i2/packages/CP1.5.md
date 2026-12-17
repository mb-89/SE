---
id: CP1.5
estimate_min: 40
---
# CP1.5 Answer buttons on every row

## For the person

- Each row under "Waiting for you" gets four buttons at the end of its line, also when the row is folded: Bless (Accept), Send back, Park, Comment.
- Bless, Send back and Park write the answer, fold the row and remove it. The rows below move up.
- Comment opens a comment bubble at the right of the row, with the cursor in it. In an open item, the design input and the design output each fold as one group.
- Your words: "I want them to be buttons I can see at the end of the collapsed line, even when it's collapsed." And: "it just opens a comments bubble to the right, the same way it does in Adobe PDFs."

## Decisions

1. The four buttons are in the row line of each item under "Waiting for you": Bless (Accept for a design output), Send back, Park (Unpark for a parked item), Comment. Other queues show no buttons.
2. The panel in an open item no longer has its own changes box or buttons. The comment bubble is the only text box. Its text is the changes text of a bless or the reason of a send back.
3. Bless, Send back and Park write the same comment and labels as today. Then the row folds and leaves its list; the rows below move up. Park moves the row to "Parked".
4. A button on a folded row reads the issue first if it is not read yet. The answer then uses the hash of that read. A row without "For the person" loses its Bless button after that read, as today.
5. Send back with an empty comment writes nothing. It opens the bubble, puts the cursor in it and asks for the reason.
6. The bubble shows at the right of the row on a wide screen, in the page margin. On a narrow screen, it shows under the row. Escape or its Close button closes it; the text stays until an answer is written.
7. The row line keeps the WAI-ARIA disclosure pattern: a fold button with `aria-expanded` and `aria-controls`. The Comment button has `aria-expanded` for the bubble. All buttons take Tab, Enter and Space.
8. In an open item, the design input is one `<details>` group, and the design output is one `<details>` group. Their sections fold inside them, as today. For a design output, the output group is open and the input group is folded.
9. The help text and the agent guide in the file say the same. PAGE_VERSION is 1.5.

## Tests

- T57 (new): a folded row under "Waiting for you" shows Bless, Send back, Park and Comment, in that order. The buttons in other queues are absent.
- T58 (new): Bless on a folded row writes the answer comment and the labels. The row folds and leaves "Waiting for you"; the next row moves up. Text in the bubble makes it a bless with changes.
- T59 (new): Comment opens the bubble and focuses its text box. Escape closes it and gives the focus back to Comment. Tab, Enter and Space work on the buttons. On a narrow screen the bubble is under the row.
- T60 (new): Send back with an empty bubble writes nothing, opens the bubble with the cursor in it and asks for the reason.
- T61 (new): in an open item, the design input and the design output are each one fold group; a click folds each.
- Older tests for the panel buttons change to the new order and place.
- `cd tools/cockpit/test && node run.cjs` prints "all passed". `python3 ch6/i2/verify65.py` has errors 0.

## Design output

### For the person

- **Accept:** each row under "Waiting for you" has Bless (Accept), Send back, Park and Comment at the end of its line, also when it is folded. Bless, Send back and Park fold the row and remove it; the rows below move up.
- **Outcome reached:** yes. Comment opens a bubble at the right of the row with the cursor in it. On a narrow screen it is under the row. The design input and the design output each fold as one group.
- **Differs from the input:** no. Park moves the row to "Parked", as before; it does not delete it.
- **Open point:** the bubble shows in the page margin only on a screen 1360 px wide or more. On a smaller laptop screen, it shows under the row. Tell us if you want it to cover the row text at the right instead.

### What was built

- `tools/cockpit/cockpit.html` (version 1.5):
  - The row line of each item has a fold button (`aria-expanded`, `aria-controls`), a button group "Answer" and a comment bubble. The summary is out of the tab order and has no role, so a screen reader sees each button.
  - `drawActs()` draws the four buttons only under "Waiting for you", and draws them again only when they change.
  - `openBubble()` and `closeBubble()` show and hide the bubble. Escape and Close give the focus back to Comment.
  - `ensureRead()` reads the issue on a folded row before an answer.
  - `focusAfter()` moves the focus to the row that takes the place of the answered row, without a scroll.
  - The panel has no changes box and no buttons now.
  - `buildTicket()` puts the input and the output into two `<details class="group">` folds.
  - Help chapter 4 and the agent guide are updated.
- `tools/cockpit/test/run.cjs`: T57 to T61 are new. T4, T5, T17, T28 and T44 change to the new order and the bubble. A helper `comment()` types into the bubble. Red first: T57 got `[]` for the row buttons; T58 and T60 timed out on the row button; T59 timed out on the bubble; T61 found no `details.group`.
- Checks: `node run.cjs` prints "all passed" (59 tests). `python3 ch6/i2/verify65.py` prints errors 0.

### Findings for later packages

- Chromium clicks the `<summary>` when the person types Space or Enter in a text box inside it, so the row would fold. The click handler of the summary ignores that click while the focus is in the bubble. Keep this when the row line changes.
- A focus move after an answer scrolled the page and broke T37. Use `focus({ preventScroll: true })` for a focus move that must not scroll.
- A CSS arrow in `::before` goes into the accessible name of a button. Use `content: '\25B8' / ''` to give it empty alt text.
- Bless on a folded row writes the hash of the read made at the click. The person can answer without reading the body. That is the request, but a later package can show the "For the person" text in the bubble.

### Time

- Work: 9 min (read the code, red tests, build, help text, screenshots).
- Overhead: 3 min (issue, this file, merge, push).
- Lost: 1 min (Space in the bubble folded the row; a focus move scrolled the page).
