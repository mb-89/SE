"""Tests of the card writer tools/cards.py. Run: python3 -m unittest discover -s tools -p 'test_*.py'. No network: a
fake stands in for GitHub."""
import io
import json
import os
import re
import sys
import tempfile
import unittest
from contextlib import redirect_stdout

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import cards  # noqa: E402

PLAN = """
groups:
  AA1:
    title: First
    element: Work
    packages:
      AA1.1: {title: "One: the start", kind: tool, serves: [F1.a], in: [], estimate_min: 30, do: "Seed the sandbox by one command.", out: sandbox seed, where: [a/], test: "a reset gives the seed"}
      AA1.2: {title: Two, kind: tool, serves: [F1.b], in: [AA1.1], estimate_min: 45, do: "Reset the sandbox.", out: sandbox reset, where: [b/], test: "two"}
  BB1:
    title: Second
    element: Work
    packages:
      BB1: {title: Three, kind: page, serves: [F2.a], in: [AA1], estimate_min: 20, do: "Show the queue.", out: queue page, where: [c/], test: "three"}
"""
DATE = '2026-01-02'


def cockpit_problems(body):
    """The shape the cockpit reads (tools/cockpit/cockpit.html, CP1.md), written out apart from the writer."""
    out = []
    fm = re.match(r'^---\s*\n([\s\S]*?)\n---', body)
    if not fm or not re.search(r'^estimate_min:\s*(\d+(?:\.\d+)?)\s*$', fm.group(1), re.M):
        out.append('no estimate_min')
    rest = body[fm.end():].lstrip('\n') if fm else body
    if not rest.startswith('## Versions\n'):
        out.append('versions not first')
    rows = [ln for ln in rest.split('\n# ')[0].splitlines() if re.match(r'^\| v\d+ \|', ln)]
    if not rows or any(len(r.strip('|').split('|')) != 4 for r in rows):
        out.append('versions rows not four columns')
    if not re.search(r'^\*\*Outcome:\*\* \S.*[.!?]$', body, re.M):
        out.append('no Outcome sentence')
    heads = re.findall(r'^(#{1,6}) (.+)$', body, re.M)
    if ('##', 'For the person') not in heads:
        out.append('no ## For the person')
    if re.search(r'^For the person:', body, re.M):
        out.append('old For the person line')
    if ('##', 'Design output') in heads:
        out.append('a plan card has no design output')
    return out


def plan():
    return cards.load_plan(PLAN)


class Body(unittest.TestCase):
    def test_body_has_the_cockpit_shape(self):
        pk, _order = plan()
        for pid in pk:
            for done in (False, True):
                body = cards.card_body(pid, pk[pid], done, DATE)
                self.assertEqual(cockpit_problems(body), [], pid)
                self.assertEqual(cards.shape_problems(body), [], pid)

    def test_front_matter_is_yaml_with_the_estimate(self):
        import yaml
        pk, _ = plan()
        body = cards.card_body('AA1.1', pk['AA1.1'], False, DATE)
        fm = yaml.safe_load(body.split('---\n')[1])
        self.assertEqual(fm['id'], 'AA1.1')
        self.assertEqual(fm['title'], 'One: the start')
        self.assertEqual(fm['estimate_min'], 30)
        self.assertEqual(fm['group'], 'AA1')
        self.assertIn('# AA1.1 One: the start', body)
        self.assertIn(f'| v1 | {DATE} |', body)

    def test_shape_problems_finds_an_old_card(self):
        old = '# AA1.1 One\n\nFor the person: plan card.\n'
        self.assertEqual(sorted(cards.shape_problems(old)), sorted(cockpit_problems(old)))
        self.assertGreaterEqual(len(cards.shape_problems(old)), 4)

    def test_refuses_a_plan_without_estimate(self):
        with self.assertRaises(SystemExit) as e:
            cards.load_plan(PLAN.replace('estimate_min: 45, ', ''))
        self.assertIn('AA1.2: no estimate_min', str(e.exception))


def issue(pid, number, state='open', labels=(), body='old'):
    return {'title': f'{pid} x', 'number': number, 'id': 1000 + number, 'state': state, 'body': body,
            'labels': [{'name': n} for n in ('se:package',) + tuple(labels)]}


class Changes(unittest.TestCase):
    def test_creates_rewrites_and_notes(self):
        pk, order = plan()
        old_card = '---\nid: AA1.2\n---\n# AA1.2 Two\n\nFor the person: plan card.\n'
        worker = '# BB1 Three\n\n## For the person\n\n- mine\n'
        have = {'AA1.2': ('mb/SE', issue('AA1.2', 2, body=old_card)),
                'BB1': ('mb/SE', issue('BB1', 3, labels=('se:wait-output',), body=worker))}
        acts = cards.changes(pk, order, {'AA1.1'}, have, DATE)
        kinds = [(a['act'], a['id']) for a in acts]
        self.assertEqual(kinds, [('create', 'AA1.1'), ('update', 'AA1.2'), ('note', 'BB1')])
        create = acts[0]
        self.assertTrue(create['close'])
        self.assertIn('se:output-blessed', create['labels'])
        self.assertNotIn('se:accepted', create['labels'])
        self.assertEqual(cockpit_problems(acts[1]['body']), [])
        self.assertIn('estimate_min', acts[2]['why'])

    def test_a_card_in_shape_is_left_alone_on_another_day(self):
        pk, order = plan()
        have = {pid: ('mb/SE', issue(pid, n, body=cards.card_body(pid, pk[pid], False, DATE)))
                for n, pid in enumerate(order, 1)}
        self.assertEqual(cards.changes(pk, order, set(), have, '2026-05-05'), [])

    def test_a_rewrite_keeps_the_versions_and_adds_one(self):
        pk, order = plan()
        body = cards.card_body('AA1.2', pk['AA1.2'], False, DATE).replace('Reset the sandbox.', 'Old text.')
        have = {'AA1.2': ('mb/SE', issue('AA1.2', 2, body=body))}
        acts = [a for a in cards.changes(pk, order, set(), have, '2026-05-05') if a['id'] == 'AA1.2']
        new = acts[0]['body']
        self.assertIn(f'| v1 | {DATE} |', new)
        self.assertIn('| v2 | 2026-05-05 |', new)
        self.assertEqual(cockpit_problems(new), [])

    def test_closed_issue_is_never_touched(self):
        pk, order = plan()
        have = {pid: ('mb/SE', issue(pid, n, state='closed')) for n, pid in enumerate(order, 1)}
        self.assertEqual(cards.changes(pk, order, set(), have, DATE), [])


class Done(unittest.TestCase):
    def test_done_only_with_a_design_output(self):
        self.assertTrue(cards.is_done('# X\n\n## For the person\n\n## Design output\n\n### For the person\n'))
        self.assertFalse(cards.is_done('# X\n\n## For the person\n\n- a design input\n'))
        self.assertFalse(cards.is_done('# X\n\n## Output\n\n### For the person\n'))  # DEC-U80, no old form (DEC-U66)


class FakeGitHub:
    def __init__(self, issues):
        self.issues, self.calls = issues, []

    def __call__(self, args, data=None):
        method = args[args.index('-X') + 1] if '-X' in args else ('POST' if data is not None else 'GET')  # as gh api
        path = args[-1]
        self.calls.append((method, path, data))
        if method == 'GET' and '/issues?' in path:
            return self.issues.get(path.split('/issues')[0].split('repos/')[1], []) if 'page=1' in path else []
        if method == 'GET' and path.endswith('/blocked_by'):
            return []
        if method == 'POST' and path.endswith('/issues'):
            return {'number': 99, 'id': 9999}
        return {}


class Main(unittest.TestCase):
    def run_main(self, extra, gh):
        with tempfile.TemporaryDirectory() as d:
            planf = os.path.join(d, 'packages.yaml')
            open(planf, 'w').write(PLAN)
            pdir = os.path.join(d, 'packages')
            os.mkdir(pdir)
            open(os.path.join(pdir, 'AA1.1.md'), 'w').write('# AA1.1\n\n## For the person\n\n## Design output\n\n### For the person\n')
            open(os.path.join(pdir, 'BB1.md'), 'w').write('# BB1\n\n## For the person\n\n- a design input, no output yet\n')
            out = io.StringIO()
            with redirect_stdout(out):
                cards.main(['--plan', planf, '--packages-dir', pdir, '--date', DATE, '--log', os.path.join(d, 'made.json')] + extra, gh=gh, pause=lambda _s: None)
            return out.getvalue()

    def test_dry_run_prints_and_writes_nothing(self):
        gh = FakeGitHub({'mb-89/SE': [issue('AA1.2', 2, body='old')]})
        out = self.run_main([], gh)
        self.assertEqual([c for c in gh.calls if c[0] != 'GET'], [])
        self.assertIn('create AA1.1 closed', out)
        self.assertIn('create BB1\n', out)
        self.assertIn('update AA1.2', out)
        self.assertIn('dry run', out)

    def test_go_writes_the_changes(self):
        gh = FakeGitHub({'mb-89/SE': [issue('AA1.2', 2, body='old')]})
        self.run_main(['--go'], gh)
        writes = [(m, p) for m, p, _d in gh.calls if m != 'GET']
        self.assertIn(('POST', 'repos/mb-89/SE/issues'), writes)
        self.assertIn(('PATCH', 'repos/mb-89/SE/issues/2'), writes)
        posted = [d for m, p, d in gh.calls if m == 'POST' and p.endswith('/issues')]
        self.assertTrue(all(cockpit_problems(d['body']) == [] for d in posted))
        self.assertEqual(json.dumps(sorted(d['title'] for d in posted)), json.dumps(['AA1.1 One: the start', 'BB1 Three']))
        self.assertIn(('PATCH', 'repos/mb-89/SE/issues/99', {'state': 'closed', 'state_reason': 'completed'}), gh.calls)



class BoardWords(unittest.TestCase):
    """CP1.8 T1: the board says bless for the person's yes (DEC-U89). "acceptance" (a test kind), "accepted" (the
    status of a risk, debt, assumption or decision) and "acceptable" stay; any other form of accept fails."""

    def test_no_accept_for_the_persons_yes(self):
        root = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
        with open(os.path.join(root, 'board-export', 'work.md'), encoding='utf-8') as f:
            lines = f.read().split('\n')
        allowed = {'acceptance', 'accepted', 'acceptable'}
        bad = [(n + 1, w) for n, line in enumerate(lines)
               for w in re.findall(r'\baccept[a-z]*', line, re.I) if w.lower() not in allowed]
        self.assertEqual(bad, [], 'accept for the person\'s yes: say bless')

if __name__ == '__main__':
    unittest.main()
