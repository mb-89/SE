# traces: BD1.3
"""Tests of board_coverage. Run: python3 -m unittest discover -s tools -p 'test_*.py'."""
import json
import os
import sys
import tempfile
import unittest

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import board_coverage as bc  # noqa: E402


def table(x, *cells):
    cols = {f'c{i}': {'at': i} for i in range(len(cells))}
    return {'type': 'table', 'x': x, 'cols': cols, 'rows': {'r0': {'at': 0, **{f'c{i}': c for i, c in enumerate(cells)}}}}


BOARD = [{'type': 'container', 'x': 0, 'text': 'Chapter 1 · Vision'}, table(1, '4.1 Function structure', 'Step model: suppliers'),
         table(2, 'ID', 'Requirement', 'Why'), {'type': 'container', 'x': 3, 'text': 'Gate 1 review'}, table(4, 'New', 'Thing'),
         {'type': 'arrow', 'x': 5}, {'type': 'text', 'page': 'p3', 'x': 0, 'y': 9, 'text': 'Late'},
         {'type': 'text', 'page': 'p3', 'x': 0, 'y': 1, 'text': '**Backlog**\nIdeas'}]


class Coverage(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = tmp.name
        self.put('board-export/work.md', '# Chapter 1 · Vision\n')
        self.put('se/process/chapters/1-4/ch4.cue', 'name: "Function structure"\n')
        self.put('requirements/F1.md', 'x')
        os.makedirs(os.path.join(self.root, 'ch7'))
        self.put('elements', ''.join(f'- {json.dumps({"id": str(i), "data": d})}\n' for i, d in enumerate(BOARD)))

    def put(self, path, text):
        p = os.path.join(self.root, path)
        os.makedirs(os.path.dirname(p), exist_ok=True)
        with open(p, 'w', encoding='utf-8') as f:
            f.write(text)

    def get(self, path):
        with open(os.path.join(self.root, path), encoding='utf-8') as f:
            return f.read()

    def marks(self):
        return [(h.split(':')[0], m) for _k, _n, h, m in bc.rows_of(self.root, bc.of_elements(self.get('elements')))]

    def test_each_view_has_a_home(self):
        self.assertEqual(self.marks(), [
            ('board-export/work.md', 'covered'), ('se/process/chapters/1-4/ch4.cue', 'covered'), ('requirements/', 'covered'),
            ('git', 'missing'), ('none', 'open'), ('none', 'open')])
        self.assertEqual(bc.of_elements(self.get('elements'))[-1], ('page', 'Backlog'))

    def test_missing_home(self):
        os.remove(os.path.join(self.root, 'se/process/chapters/1-4/ch4.cue'))
        self.assertEqual(self.marks()[1][1], 'missing')

    def test_a_home_in_git(self):
        repo = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
        self.assertEqual([bc.mark(repo, 'git:HEAD:' + p, '') for p in ('tools', 'tools/no.py')], ['covered', 'missing'])

    def test_empty_home(self):
        os.remove(os.path.join(self.root, 'requirements/F1.md'))
        self.put('se/process/chapters/1-4/ch4.cue', 'name: "Another"\n')
        self.assertEqual([m for _h, m in self.marks()[1:3]], ['empty', 'empty'])

    def test_reads_only(self):
        files = lambda: {os.path.relpath(os.path.join(d, f), self.root).replace(os.sep, '/') for d, _s, fs in os.walk(self.root) for f in fs}
        before, text = files(), self.get('elements')
        bc.main(self.root, [os.path.join(self.root, 'elements')])
        self.assertEqual((files() - before, self.get('elements')), ({'ch7/board-retirement.md'}, text))
        self.assertIn('3 of 6 views are covered. 3 need your decision', self.get('ch7/board-retirement.md'))

    def test_the_line_of_the_person_stays(self):
        self.put('ch7/board-retirement.md', '# Old\n\nRetired: 2 January, by me.\n')
        bc.main(self.root, [os.path.join(self.root, 'elements')])
        text = self.get('ch7/board-retirement.md')
        self.assertIn('\nRetired: 2 January, by me.\n', text)
        self.assertNotIn('not yet', text)

    def test_the_export_proves_nothing_about_itself(self):
        self.put('board-export/method.md', '**Kano**\n')
        bc.main(self.root, [])
        text = self.get('ch7/board-retirement.md')
        self.assertIn('| container | Chapter 1 · Vision | `board-export/work.md` | not checked |', text)
        self.assertIn('| card | Kano | `board-export/method.md` | not checked |', text)

    def test_the_export_gives_the_views_too(self):
        views = bc.of_export('# Chapter 1 · V\n\n| A | B |\n|---|---|\n| 1 | 2 |\n\nThe rows are the files in `raid/`.\n', '**Kano** (SyA)\n')
        self.assertEqual(views, [('container', 'Chapter 1 · V'), ('table', 'A | B'), ('table', 'ID | Type | Entry'),
                                 ('container', 'Methods'), ('card', 'Kano')] + bc.NOT_EXPORTED)


if __name__ == '__main__':
    unittest.main()
