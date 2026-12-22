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

    def test_the_letters_of_and_are_no_facets(self):
        ver, _b, _l = verify65.verification_column(['| Q8 | Eight. a. One.<br>b. Two. | Quality | a and b: Test: both | x |\n'])
        self.assertEqual(ver, {'Q8.a': 'Test: both', 'Q8.b': 'Test: both'})

    def test_the_real_trace_is_written_beside_verification_md(self):
        path = os.path.join(os.path.dirname(os.path.abspath(__file__)), 'trace65.json')
        facets = json.load(open(path))['facets']
        self.assertIn('F56.a', facets)
        self.assertTrue(all(facets.values()))


WORK = '''**Tools**
Need: routine by hand.
SE: a tool.
Measure: time.

| F9 | Nine lives. SE shall live:<br>a. Eat: the cat eats.<br>b. Backlogged: two. | Functional | a. Test | It lives | UC1 to UC3, Tools, R1 | x |
| Q7 | SE shall be fast. | Quality | Analysis | Speed | - | x |
| R1 | Risk | It dies | 1 | 5 | F9 | open |
| R2 | Risk | Nobody names it | 1 | 5 | F9 | open |
'''
FILES = {
    'uc/1.md': '---\nkind: use-case\nid: UC1\ntitle: "Feed"\ntraces: [Story 1]\n---\n# UC1\n\nMain path: open the tin.\nFailures: none.\n',
    'uc/2.md': '---\nkind: use-case\nid: UC2\ntitle: "Pet"\ntraces: [Story 1]\n---\nMain path, only at home: pet it.\n',
    'uc/3.md': '---\nkind: use-case\nid: UC3\nstate: backlogged\ntitle: "Later"\n---\n',
    's/1.md': '---\nkind: story\nid: Story 1\ntitle: "keep a cat"\ntraces: [Tools]\n---\n**Want**\n\nAs a user, I want a cat.\nThe goal is joy.\n\nMore.\n',
    's/README.md': 'no front matter\n',
}


class Chain(unittest.TestCase):
    """F31: the chain from a requirement up to its use cases, its stories and its value propositions."""

    def test_each_item_names_what_it_serves(self):
        items, errors = verify65.items_of(WORK, FILES, 'w.md')
        self.assertEqual(errors, [])
        self.assertEqual({k: x['up'] for k, x in items.items()}, {
            'F9': ['UC1', 'UC2', 'Tools', 'R1'], 'F9.a': ['F9'], 'Q7': [], 'UC1': ['Story 1'], 'UC2': ['Story 1'],
            'Story 1': ['Tools'], 'Tools': [], 'R1': []})
        self.assertEqual(items['F9'], {'kind': 'requirement', 'title': 'Nine lives', 'text': 'SE shall live:',
                                       'why': 'It lives', 'path': 'w.md', 'up': ['UC1', 'UC2', 'Tools', 'R1']})
        self.assertEqual(items['F9.a'], {'title': 'Eat', 'text': 'The cat eats.', 'up': ['F9']})
        self.assertNotIn('title', items['Q7'])
        self.assertEqual((items['UC1']['text'], items['UC2']['text']), ('Open the tin.', 'Pet it.'))
        self.assertEqual(items['Story 1']['text'], 'As a user, I want a cat.\nThe goal is joy.')

    def test_refuses_a_name_that_is_no_item(self):
        _items, errors = verify65.items_of(WORK.replace('| - |', '| a bless |'), {**FILES, 's/1.md': FILES['s/1.md'].replace('[Tools]', '[Toys]')})
        self.assertEqual([e.split(', which')[0] for e in errors], ["Q7 names 'a bless'", "Story 1 names 'Toys'"])

    def test_refuses_a_file_with_no_text(self):
        _items, errors = verify65.items_of(WORK, {**FILES, 'uc/2.md': FILES['uc/2.md'].replace('Main path', 'Path')})
        self.assertEqual([e.split(',')[0] for e in errors], ['uc/2.md: has no text of a use case'])

    def test_the_real_trace_holds_the_chain_of_each_facet(self):
        path = os.path.join(os.path.dirname(os.path.abspath(__file__)), 'trace65.json')
        text = open(path).read()
        trace = json.loads(text)
        self.assertEqual(verify65.dump_trace(trace), text)
        self.assertEqual([u for u in trace['facets'] if u not in trace['items']], [])
        self.assertEqual([u for x in trace['items'].values() for u in x['up'] if u not in trace['items']], [])


if __name__ == '__main__':
    unittest.main()
