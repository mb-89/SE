"""The units a case can serve (7.2), and the cases. Read by claims.py, lint.py and matrix.py.

A unit is one of:
  S<story>.r<n>   a story row, numbered as ch7/board-export.json lists the rows of each story (from 1)
  <req>.v         the verification sentence of a requirement verified by test (Test or Demonstration, chapter 3)
  <C..>.u<n>      a contract use, <C..>.e<n> a contract error, numbered as ch6/contracts.json lists them (from 1)
  <E..>.b<n>      a design behaviour, numbered as ch6/designs.json lists them (from 1)
  UC<n>.main, UC<n>.v<k>, UC<n>.f<k>   a use case path: the main path, each variation and each failure (a sentence
                  of the card's "Variations" or "Failures", from 1)
A case counts (7.1) when its status is judged, or ready with no todo."""
import glob, json, os, re

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
CASES = os.path.join(ROOT, 'se', 'tests', 'cases')
METHODS = ('Test', 'Demonstration', 'Inspection', 'Analysis')


def read(p):
    with open(os.path.join(ROOT, p)) as f:
        return json.load(f)


def methods(field):
    found = [m for m in METHODS if re.search(r'\b' + m[:-1], field, re.I)]   # "Test", "tests", "Demonstration"
    return found or ['?']


def verified_by_test(r):
    m = methods(r['verification'])
    return 'Test' in m or 'Demonstration' in m


def units():
    """Every unit: id -> dict(kind, text)."""
    B, C, D = read('ch7/board-export.json'), read('ch6/contracts.json')['contracts'], read('ch6/designs.json')['designs']
    out = {}
    for s in B['stories']:
        for i, row in enumerate(s['rows'], 1):
            out[f"S{s['id']}.r{i}"] = dict(kind='story row', text=f"you: {row['you_do']} | SE: {row['se_does'] or '-'}")
    for uc, u in B['ucs'].items():
        for line in u['text'].split('\n'):
            head, _, body = line.partition(': ')
            if head == 'Main path':
                out[f'{uc}.main'] = dict(kind='use case path', text=body)
            elif head in ('Variations', 'Failures'):
                for i, sentence in enumerate(re.split(r'(?<=\.)\s+(?=[A-Z])', body.strip()), 1):
                    out[f'{uc}.{head[0].lower()}{i}'] = dict(kind='use case path', text=sentence)
    for rid, r in B['reqs'].items():
        if verified_by_test(r):
            out[f'{rid}.v'] = dict(kind='verification sentence', text=r['verification'])
    for cn, c in C.items():
        for i, u in enumerate(c['uses'], 1):
            out[f'{cn}.u{i}'] = dict(kind='contract use', text=u)
        for i, e in enumerate(c['errors'], 1):
            out[f'{cn}.e{i}'] = dict(kind='contract error', text=e)
    for en, d in D.items():
        for i, b in enumerate(d.get('behaviour', []), 1):
            out[f'{en.split()[0]}.b{i}'] = dict(kind='design behaviour', text=b)
    return out


KINDS = ['story row', 'use case path', 'verification sentence']   # the units a case must serve (CR-14: lean cases)
INNER = ['contract use', 'contract error', 'design behaviour']        # a case may name them; their tests are Go tests (CR-14)


def cases():
    """Every case, as (file name, case), in file order."""
    out = []
    for f in sorted(glob.glob(os.path.join(CASES, '*.json'))):
        with open(f) as fh:
            out += [(os.path.basename(f), x) for x in json.load(fh)]
    return out


def counts(x):
    """A case counts when it runs: judged, or ready and written (no todo)."""
    return x.get('status') == 'judged' or (x.get('status') == 'ready' and not x.get('todo'))


def unit_order(u):
    """Sort key: S1.r2 before S1.r10, C04.u2 before C04.u10."""
    return [int(p) if p.isdigit() else p for p in re.split(r'(\d+)', u)]
