# traces: F54.e
"""Tests of verify65.load_plan: the two refusals of CS1. Run: python3 -m unittest discover -s ch6/i2 -p 'test_*.py'."""
import json
import os
import sys
import unittest

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import verify65  # noqa: E402

GOOD = """
groups:
  AA1:
    title: First
    element: Work
    packages:
      AA1.1: {title: One, kind: tool, serves: [F1.a], in: [], estimate_min: 30, do: "Do one.", out: one, where: [a/], test: "one"}
      AA1.2: {title: Two, kind: tool, serves: [F1.b], in: [AA1.1], estimate_min: 45, do: "Do two.", out: two, where: [b/], test: "two"}
  BB1:
    title: Second
    element: Work
    packages:
      BB1: {title: Three, kind: tool, serves: [F2.a], in: [], estimate_min: 20, do: "Do three.", out: three, where: [c/], test: "three"}
"""


class LoadPlan(unittest.TestCase):
    def test_good_plan_has_no_error(self):
        _y, p, errors = verify65.load_plan(GOOD)
        self.assertEqual(errors, [])
        self.assertEqual(list(p), ['AA1.1', 'AA1.2', 'BB1'])

    def test_refuses_a_package_without_estimate(self):
        text = GOOD.replace('estimate_min: 45, ', '')
        _y, _p, errors = verify65.load_plan(text)
        self.assertEqual(errors, ['AA1.2: no estimate_min (DEC-U68)'])

    def test_refuses_an_estimate_that_is_not_a_positive_number(self):
        for bad in ('0', '-5', 'soon', 'null'):
            _y, _p, errors = verify65.load_plan(GOOD.replace('estimate_min: 45', 'estimate_min: ' + bad))
            self.assertEqual(errors, ['AA1.2: no estimate_min (DEC-U68)'], bad)

    def test_refuses_a_duplicate_id_in_one_group(self):
        text = GOOD.replace('      AA1.2: {title: Two', '      AA1.1: {title: Two')
        _y, _p, errors = verify65.load_plan(text)
        self.assertIn('AA1.1: duplicate package id', errors)

    def test_refuses_a_duplicate_id_in_two_groups(self):
        text = GOOD.replace('      BB1: {title: Three', '      AA1.2: {title: Three')
        _y, _p, errors = verify65.load_plan(text)
        self.assertIn('AA1.2: duplicate package id', errors)

    def test_refuses_a_duplicate_group_id(self):
        text = GOOD.replace('  BB1:\n    title: Second', '  AA1:\n    title: Second')
        _y, _p, errors = verify65.load_plan(text)
        self.assertIn('AA1: duplicate group id', errors)

    def test_the_real_plan_passes(self):
        path = os.path.join(os.path.dirname(os.path.abspath(__file__)), 'packages.yaml')
        _y, _p, errors = verify65.load_plan(open(path).read())
        self.assertEqual(errors, [])


ROWS = [
    '| F9 | Nine. a. One.<br>b. Backlogged: two. | Functional | a. Test: one works<br>b. Test: two works | x |\n',
    '| Q7 | Seven. | Quality | Analysis | x |\n',
    '| IF2 | Two:<br>a. One.<br>b. Two.<br>c. Backlogged: three. | Interface | Test per facet | x |\n',
]


class Trace(unittest.TestCase):
    """TR1, F56.a: the trace a card is checked against holds every facet with a 6.5 sentence, and no other."""

    def test_each_facet_with_a_sentence_is_in_the_trace(self):
        trace = verify65.trace_of(*verify65.verification_column(ROWS))
        self.assertEqual(trace['facets'], {'F9.a': 'Test: one works', 'Q7': 'Analysis', 'IF2': 'Test per facet',
                                           'IF2.a': 'Test per facet', 'IF2.b': 'Test per facet'})

    def test_the_real_trace_is_written_beside_verification_md(self):
        path = os.path.join(os.path.dirname(os.path.abspath(__file__)), 'trace65.json')
        facets = json.load(open(path))['facets']
        self.assertIn('F56.a', facets)
        self.assertTrue(all(facets.values()))


if __name__ == '__main__':
    unittest.main()
