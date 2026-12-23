# traces: BD1.3
"""Lists each view of the concept-book board with the place in this repository that holds it now, so that a person can
retire the board. It only reads the board: its elements file (as tools/export_board.py takes it) or the Markdown export.

A view is a container, a table or a page of the board, and in the export also a card of the Methods page. Its home is a row of
HOMES. A home is covered when it holds the view, empty when it exists and does not, and missing when it does not exist. A
view with no home is open: the person decides. Usage, from the root: python3 -I tools/board_coverage.py [<elements-file>]
Writes ch7/board-retirement.md."""
import json, os, re, subprocess, sys

EXPORT = ('board-export/work.md', 'board-export/method.md')
STEPS = 'se/process/chapters/{part}/ch{n}.cue'
OLD = 'git:c76bb23f4^:'   # the last commit that had the records of the work which Git alone keeps now
CH4 = OLD + 'ch4/chapter4.md'
# The home of each view, by its kind and the start of its name: the first row that fits holds. {n} is the chapter of the view,
# {part} the folder of the chapter. A home with git: is a file or a folder of a commit. A home of '' has none, for the reason
# that stands there.
NOTHING = 'a heading over chapters, with nothing of its own'
HOMES = [
    ('table', r'ID \| Requirement', 'requirements/', ''),
    ('table', r'ID \| Type \| Entry', 'raid/', ''),
    ('table', r'Impact', 'raid/', ''),   # the heat map: each file has its probability and impact
    ('table', r'(?P<title>Gate preparation)', 'board-export/method.md', ''),
    ('table', r'(?P<title>\d\.\d+ .*?) \| Step model', STEPS, ''),
    ('table', r'(?P<title>Use case or quality) \|', 'board-export/work.md', ''),
    ('table', r'(?:ID \| (?:Function|Finder)|Flow|Cluster|Row \(cluster\)|Option|Group|# \| Criterion)', CH4, ''),
    ('table', r'Outside actor', OLD + 'ch4/blackbox.json', ''),
    ('table', r'# \| Open point', '', 'the points of gate 4 are in Git (gate-reviews/gate4-answers.md); those of gate 5 are on the board alone'),
    ('table', r'# \| (?:Point|Finding)', '', 'the answers of round 7 at gates 6 and 7 are on the board alone'),
    ('table', r'What \| Amount', '', 'the numbers beside "Evidence" are on the board alone'),
    ('container', r'Gate \d review', OLD + 'gate-reviews', ''),
    ('container', r'Gate reviews', OLD + 'gate-reviews', ''),
    ('container', r'(?P<title>How we work on the book|Reference methods)', 'board-export/method.md', ''),
    ('container', r'Gate review: increasing scrutiny', 'board-export/method.md', ''),   # its cards are there, without this heading
    ('container', r'(?P<title>Context diagram|People|Outside interfaces)', 'board-export/work.md', ''),
    ('container', r'(?P<title>Chapter \d)', 'board-export/work.md', ''),
    ('container', r'RAID register', 'raid/', ''),
    ('container', r'(?P<title>Step models)', 'board-export/work.md', ''),
    ('container', r'(?P<title>Methods)', 'board-export/method.md', ''),
    ('container', r'Part [IV]+', '', NOTHING),
    ('container', r'The trap|Evidence', '', 'why the work began anew; it is on the board alone'),
    ('page', r'Backlog', '', 'ideas for later; 6 of 79 lines are in Git. An idea that you still want needs an issue'),
    ('page', r'Handover', '', 'how agents work on the board. A handover is private, so it never goes into this repository'),
    ('page', r'RAID register', 'raid/', ''),
    ('page', r'(?P<title>.*)', 'board-export/method.md', ''),
    ('card', r'(?P<title>.*)', 'board-export/method.md', ''),
]
# What the export leaves out or puts elsewhere, so that only the elements file shows it.
NOT_EXPORTED = [('container', 'Gate reviews'), ('table', 'Impact and probability (the heat map)')]


def of_elements(text):
    """The views of an elements file: (kind, name), in the order of the board from left to right."""
    out, pages = [], {}
    for line in text.splitlines():
        i = line.find('{')
        try:
            d = json.loads(line[i:])['data'] if i >= 0 else {}
        except (ValueError, KeyError, TypeError):
            continue
        if d.get('page') and d.get('type') in ('shape', 'text') and d.get('text'):   # a page is named by its first text
            at = (d.get('y', 0), d.get('x', 0), ' '.join(d['text'].replace('*', '').split('\n')[0].split()))
            pages[d['page']] = min(at, pages.get(d['page'], at))
        if d.get('type') == 'container':
            out.append((d.get('x', 0), d.get('y', 0), 'container', ' '.join((d.get('text') or 'no title').split())))
        elif d.get('type') == 'table':
            cols = sorted(d['cols'], key=lambda c: d['cols'][c]['at'])
            head = min(d['rows'].values(), key=lambda r: r['at'], default={})
            cells = [' '.join(str(head.get(c, '')).split()) for c in cols]
            out.append((d.get('x', 0), d.get('y', 0), 'table', ' | '.join(c for c in cells if c) or 'no head'))
    return [(kind, name) for *_, kind, name in sorted(out)] + [('page', pages[p][2]) for p in sorted(pages)]


def of_export(work, method):
    """The views of the Markdown export: its sections, its tables, those that moved, and the cards of the Methods page."""
    out, before = [], ''
    for line in work.splitlines():
        if line.startswith('# '):
            out.append(('container', line[2:]))
        elif line == 'Context diagram':
            out.append(('container', line))
        elif line == 'The rows are the files in `requirements/`.':
            out.append(('table', 'ID | Requirement'))
        elif line == 'The rows are the files in `raid/`.':
            out.append(('table', 'ID | Type | Entry'))
        elif line.startswith('|') and not before.startswith('|'):
            out.append(('table', line.strip('| ')))
        before = line
    out.append(('container', 'Methods'))
    out += [('card', m) for m in re.findall(r'^\*\*([^*\n]+)\*\*', method, re.M)]
    return list(dict.fromkeys(out)) + NOT_EXPORTED


def home_of(kind, name):
    """The home of a view: (path, the title that the home must hold, the reason for none)."""
    for k, pattern, home, why in HOMES:
        m = re.match(pattern, name) if k == kind else None
        if m:
            n = re.search(r'\d', name)
            part = '1-4' if n and int(n[0]) < 5 else '5-8'
            return home.format(n=n[0] if n else '', part=part), m.groupdict().get('title') or '', why
    return '', '', 'no row of the table names this view'


def mark(root, path, title):
    """covered, empty or missing. A folder holds items; a file holds the title. A step is there by its number or its name."""
    if path.startswith('git:'):
        r = subprocess.run(['git', '-C', root, 'cat-file', '-t', path[4:]], capture_output=True, text=True)
        return 'covered' if r.returncode == 0 else 'missing'
    at = os.path.join(root, path)
    if not os.path.exists(at):
        return 'missing'
    if os.path.isdir(at):
        return 'covered' if any(f.endswith('.md') for f in os.listdir(at)) else 'empty'
    with open(at, encoding='utf-8') as f:
        text = f.read()
    if not title:
        return 'covered' if text.strip() else 'empty'
    names = [title, re.sub(r'^\d\.\d+ | \(.*\)$', '', title)]
    return 'covered' if any(n and n in text for n in names) else 'empty'


NOT_RETIRED = 'Retired: not yet. When you retire the board, write the date and your name here.'


def retired_of(path):
    """The line about the end of the board that stands in the list now: the person writes it, so each run keeps it."""
    if not os.path.exists(path):
        return NOT_RETIRED
    with open(path, encoding='utf-8') as f:
        return next((line for line in f.read().splitlines() if line.startswith('Retired:')), NOT_RETIRED)


def rows_of(root, views):
    out = []
    for kind, name in views:
        path, title, why = home_of(kind, name)
        out.append((kind, name, path or 'none: ' + why, mark(root, path, title) if path else 'covered' if why == NOTHING else 'open'))
    return out


def page(rows, source, note='', retired=NOT_RETIRED):
    count = lambda m: sum(r[3] == m for r in rows)
    left = [r for r in rows if r[3] != 'covered']
    cell = lambda s: re.sub(r', \d+ \w{3} .*', '', s.replace('|', '/'))[:90]   # no dates, and the start of a long head
    table = lambda rs: ['| Kind | View | Home | Mark |', '|---|---|---|---|'] + [f'| {k} | {cell(n)} | {h if h.startswith("none") else f"`{h}`"} | {m} |' for k, n, h, m in rs]
    return '\n'.join([
        '# Where each view of the board is now', '',
        f'{count("covered")} of {len(rows)} views are covered. {len(left)} need your decision: accept the loss, or name a home.', '',
        *([note, ''] if note else []),
        '## Your decision', '', *(table(left) if left else ['Nothing is open.']), '',
        retired, '',
        '## Covered', '', *table([r for r in rows if r[3] == 'covered']), '',
        f'Written by `tools/board_coverage.py` from {source}. The tool changes nothing on the board.', ''])


def main(root, args):
    note, exported = '', not args
    if args:
        with open(args[0], encoding='utf-8') as f:
            views, source = of_elements(f.read()), 'the elements file of the board'
    else:
        texts = []
        for p in EXPORT:
            with open(os.path.join(root, p), encoding='utf-8') as f:
                texts.append(f.read())
        views, source = of_export(*texts), 'the export in `board-export/`'
        note = ('This list was made from the export, not from the board. A view that the export left out is not in it. Before you '
                'retire the board, run the tool once with the elements file of the board.')
    if not views:
        sys.exit('no view found; expected the file that db_list(collection="elements", as_file=true) saves')
    rows = rows_of(root, views)
    if exported:   # the export cannot prove that it holds itself
        rows = [(k, n, h, 'not checked' if m == 'covered' and h.startswith('board-export/') else m) for k, n, h, m in rows]
    out = os.path.join(root, 'ch7', 'board-retirement.md')
    retired = retired_of(out)
    with open(out, 'w', encoding='utf-8') as f:
        f.write(page(rows, source, note, retired))
    print(f'{len(rows)} views, {sum(r[3] == "covered" for r in rows)} covered')


if __name__ == '__main__':
    main(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), sys.argv[1:])
