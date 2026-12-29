# traces: F31.a
"""Tests that the scripts of chapters 4 to 6 read the requirements and the register from their files, and write nothing when those
are gone. An empty source once gave an empty trace and exit 0. Run: python3 -m unittest discover -s ch5/i2/fit -p 'test_*.py'."""
import json
import os
import shutil
import subprocess
import sys
import tempfile
import unittest

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__)))))
NEEDS = ['ch4/i2/v2', 'ch5/i2/fit', 'ch5/i2/elements', 'ch5/i2/records.md', 'ch6/i2', 'raid', 'requirements', 'stories', 'tools']
# each script, the source that it needs, and what it writes
SCRIPTS = [
    ('ch4/i2/v2/model.py', 'requirements', ['ch4/i2/v2/model.json']),
    ('ch5/i2/fit/trace56.py', 'requirements', ['ch5/i2/fit/trace.json', 'ch5/i2/fit/trace.md']),
    ('ch5/i2/fit/cases56.py', 'requirements', ['ch5/i2/fit/cases.md']),
    ('ch6/i2/cut64.py', 'raid', ['ch6/i2/packages.md']),
]


class Sources(unittest.TestCase):
    def setUp(self):
        self.dir = tempfile.mkdtemp()
        self.addCleanup(shutil.rmtree, self.dir)
        for n in NEEDS:
            src, dst = os.path.join(ROOT, n), os.path.join(self.dir, n)
            os.makedirs(os.path.dirname(dst), exist_ok=True)
            shutil.copytree(src, dst) if os.path.isdir(src) else shutil.copy(src, dst)

    def path(self, name):
        return os.path.join(self.dir, name)

    def text(self, name):
        with open(self.path(name), encoding='utf-8') as f:
            return f.read()

    def run_script(self, name):
        return subprocess.run([sys.executable, '-I', os.path.basename(name)], cwd=os.path.dirname(self.path(name)),
                              capture_output=True, encoding='utf-8')

    def test_an_empty_source_stops_and_writes_nothing(self):
        for source in {s for _n, s, _o in SCRIPTS}:
            shutil.rmtree(self.path(source))
            os.makedirs(self.path(source))
        for name, source, outputs in SCRIPTS:
            before = [self.text(o) for o in outputs]
            r = self.run_script(name)
            self.assertNotEqual(r.returncode, 0, name)
            self.assertIn(f'found in {source}/; nothing was written', r.stderr, name)
            self.assertEqual([self.text(o) for o in outputs], before, name)

    def test_the_trace_has_each_requirement(self):
        ids = {f[:-3] for f in os.listdir(self.path('requirements'))}
        self.run_script('ch5/i2/fit/trace56.py')   # it ends with 1 while a requirement reaches no element
        rows = json.loads(self.text('ch5/i2/fit/trace.json'))['rows']
        self.assertEqual({row[0].split('.')[0] for row in rows}, ids)
        self.assertIn('F1.a', {row[0] for row in rows})

    def test_the_cases_name_where_a_requirement_comes_from(self):
        self.assertEqual(self.run_script('ch5/i2/fit/cases56.py').returncode, 0)
        rows = [l for l in self.text('ch5/i2/fit/cases.md').split('\n') if l.startswith('| ')][1:]
        self.assertTrue(any('UC1' in l.split('|')[3] for l in rows), rows)


if __name__ == '__main__':
    unittest.main()
