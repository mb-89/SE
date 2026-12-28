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


def need(rid, type, text, verification, why='w', source='-', adds='x', qualities=''):
    """A requirement as its file has it, read by the reader of the files."""
    return verify65.requirements.read(f'''---
id: {rid}
template: se-std/item/requirement
kind: requirement
type: {type}
{'qualities: ["' + qualities + '"]' if qualities else ''}
from: {json.dumps(source.split('; '))}
---

{text.replace('<br>', chr(10) * 2)}

## Verification

{verification.replace('<br>', chr(10) * 2)}

## Why

{why}

## Adds

{adds}

## Proposed, not decided

- d. Nobody: decided this.
''')


ROWS = [
    need('F9', 'functional', 'Nine.<br>a. One.<br>b. Backlogged: two.', 'a. Test: one works<br>b. Test: two works'),
    need('Q7', 'quality', 'Seven.', 'Analysis'),
    need('IF2', 'interface', 'Two:<br>a. One.<br>b. Two.<br>c. Backlogged: three.', 'Test per facet'),
]


class Trace(unittest.TestCase):
    """TR1, F56.a: the trace a card is checked against holds every facet with a 6.5 sentence, and no other."""

    def test_each_facet_with_a_sentence_is_in_the_trace(self):
        trace = verify65.trace_of(*verify65.verification_column(ROWS))
        self.assertEqual(trace['facets'], {'F9.a': 'Test: one works', 'Q7': 'Analysis', 'IF2': 'Test per facet',
                                           'IF2.a': 'Test per facet', 'IF2.b': 'Test per facet'})

    def test_the_letters_of_and_are_no_facets(self):
        ver, _b, _l = verify65.verification_column([need('Q8', 'quality', 'Eight.<br>a. One.<br>b. Two.', 'a and b: Test: both')])
        self.assertEqual(ver, {'Q8.a': 'Test: both', 'Q8.b': 'Test: both'})

    def test_the_real_trace_is_written_beside_verification_md(self):
        path = os.path.join(os.path.dirname(os.path.abspath(__file__)), 'trace65.json')
        facets = json.load(open(path))['facets']
        self.assertIn('F56.a', facets)
        self.assertTrue(all(facets.values()))


WORK = '''## Tools

Need: routine by hand.

SE: a tool.

Measure: time.
'''
NEEDS = [
    need('F9', 'functional', 'Nine lives. SE shall live:<br>a. Eat: the cat eats.<br>b. Backlogged: two.', 'a. Test', 'It lives', 'UC1 to UC3; Tools; R1'),
    need('Q7', 'quality', 'SE shall be fast.', 'Analysis', 'Speed', '-', 'Fast enough, everywhere', 'Performance: time behaviour'),
]
FILES = {
    'uc/1.md': '---\nkind: use-case\nid: UC1\ntitle: "Feed"\ntraces: [Story 1]\n---\n# UC1\n\nMain path: open the tin.\nFailures: none.\n',
    'uc/2.md': '---\nkind: use-case\nid: UC2\ntitle: "Pet"\ntraces: [Story 1]\n---\nMain path, only at home: pet it.\n',
    'uc/3.md': '---\nkind: use-case\nid: UC3\nstate: backlogged\ntitle: "Later"\n---\n',
    's/1.md': '---\nkind: story\nid: Story 1\ntitle: "keep a cat"\ntraces: [Tools]\n---\n**Want**\n\nAs a user, I want a cat.\nThe goal is joy.\n\nMore.\n',
    'raid/R1.md': '---\nid: R1\ntemplate: se-std/item/raid\ntype: risk\nstate: open\n---\n\nIt dies\n\nWhy: age\n\n## Proposed, not decided\n\nIt sleeps\n',
    'raid/R2.md': '---\nid: R2\ntemplate: se-std/item/raid\ntype: risk\nstate: open\n---\n\nNobody names it\n',
    's/README.md': 'no front matter\n',
}


class Chain(unittest.TestCase):
    """F31: the chain from a requirement up to its use cases, its stories and its value propositions."""

    def test_each_item_names_what_it_serves(self):
        items, errors = verify65.items_of(NEEDS, WORK, FILES, 'w.md')
        self.assertEqual(errors, [])
        self.assertEqual({k: x['up'] for k, x in items.items()}, {
            'F9': ['UC1', 'UC2', 'Tools', 'R1'], 'F9.a': ['F9'], 'Q7': [], 'UC1': ['Story 1'], 'UC2': ['Story 1'],
            'Story 1': ['Tools'], 'Tools': [], 'R1': []})
        self.assertEqual(items['F9'], {'kind': 'requirement', 'title': 'Nine lives', 'text': 'SE shall live:',
                                       'why': 'It lives', 'path': 'requirements/F9.md', 'up': ['UC1', 'UC2', 'Tools', 'R1'],
                                       'way': ['UC1', 'Story 1', 'Tools']})
        self.assertEqual(items['F9.a'], {'title': 'Eat', 'text': 'The cat eats.', 'up': ['F9'], 'way': ['UC1', 'Story 1', 'Tools']})
        self.assertEqual(items['Q7']['title'], 'Fast enough', 'no name in the text: the first words of what it adds')
        self.assertEqual(items['R1'], {'kind': 'risk', 'text': 'It dies\nWhy: age', 'path': 'raid/R1.md', 'up': []})
        self.assertEqual(items['Tools']['path'], 'w.md')
        self.assertEqual((items['UC1']['text'], items['UC2']['text']), ('Open the tin.', 'Pet it.'))
        self.assertEqual(items['Story 1']['text'], 'As a user, I want a cat.\nThe goal is joy.')

    def ways(self, cells):
        """The ways of requirements that come from these, each with the parts a to d: UC1 leads to S1 (Tools), UC2 to S1
        and S2 (Fast, Lean), UC4 to S3, which names nothing."""
        value = '## {0}\n\nNeed: a.\n\nSE: b.\n\nMeasure: c.\n'
        work = ''.join(value.format(v) + '\n' for v in ('Tools', 'Fast', 'Lean'))
        needs = [need(r, 'functional', f'{r}. SE shall:<br>a. A: a.<br>b. B: b.<br>c. C: c.<br>d. D: d.', 'a. Test', source=c.replace('<br>', '; ')) for r, c in cells.items()]
        up = {'UC1': '[S1]', 'UC2': '[S1, S2]', 'UC4': '[S3]', 'S1': '[Tools]', 'S2': '[Fast, Lean]', 'S3': '[]'}
        text = '---\nkind: {}\nid: {}\ntitle: "t"\ntraces: {}\n---\nMain path: p.\n**Want**\n\nI want.\n'
        items, errors = verify65.items_of(needs, work, {i: text.format('story' if i[0] == 'S' else 'use-case', i, t) for i, t in up.items()})
        return items, errors

    def test_the_way_is_the_first_use_case_and_the_value_and_the_story_that_names_it(self):
        items, errors = self.ways({'F1': 'UC2, UC1, Lean', 'F2': 'UC1', 'F3': 'UC2', 'F4': 'UC4', 'F5': '-', 'F6': 'Tools, UC2', 'F7': 'F1, UC1', 'F8': 'UC4, Fast', 'F9': 'F1'})
        self.assertEqual(errors, [])
        self.assertEqual({i: x['way'] for i, x in items.items() if x.get('kind') == 'requirement'}, {
            'F1': ['UC2', 'S2', 'Lean'],    # its first use case, and the story that names its value
            'F2': ['UC1', 'S1', 'Tools'],   # the only value of the only story
            'F3': ['UC2', 'S1', None],      # two stories: nobody has said which value
            'F4': ['UC4', 'S3', None],
            'F5': [None, None, None],
            'F6': ['UC2', 'S1', 'Tools'],
            'F7': ['UC1', 'S1', 'Tools'],   # the use case it names comes with its value
            'F9': ['UC2', 'S2', 'Lean'],    # what it does not name comes from the requirement it names
            'F8': ['UC4', 'S3', 'Fast']})   # stated, and the story does not name it
        self.assertEqual([w.split(' (')[0] for w in verify65.lost(items)], ['F8 states Fast, and no story on its way names it'])

    def test_a_part_names_what_differs_and_takes_the_rest_from_its_requirement(self):
        items, errors = self.ways({'F1': 'UC2, Lean<br>a: UC1, Tools<br>b, c: Fast<br>d: UC1'})
        self.assertEqual(errors, [])
        self.assertEqual([items['F1.' + x]['way'] for x in 'abcd'],
                         [['UC1', 'S1', 'Tools'], ['UC2', 'S2', 'Fast'], ['UC2', 'S2', 'Fast'], ['UC1', 'S1', 'Tools']])
        self.assertEqual([items['F1.' + x]['up'] for x in 'ad'], [['F1', 'UC1', 'Tools'], ['F1', 'UC1']])

    def test_a_quality_requirement_leads_to_the_value_quality(self):
        value, uc = '## {}\n\nNeed: a.\n\nSE: b.\n\nMeasure: c.\n\n', '---\nkind: use-case\nid: UC1\ntitle: "t"\ntraces: [S1]\n---\nMain path: p.\n'
        story = '---\nkind: story\nid: S1\ntitle: "t"\ntraces: [Fast]\n---\n**Want**\n\nI want.\n'
        rows = [need('Q1', 'quality', 'Nine: a.', 'a. Test', source='UC1', qualities='Security: integrity'),
                need('Q2', 'quality', 'Nine: a.', 'a. Test', source='UC1; Fast', qualities='Flexibility: adaptability and installability'),
                need('F1', 'functional', 'Nine: a.', 'a. Test')]
        items, errors = verify65.items_of(rows, value.format('Fast') + value.format('Quality'), {'u': uc, 's': story})
        self.assertEqual(errors, [])
        self.assertEqual({i: (items[i]['way'], items[i]['up'], items[i].get('quality')) for i in ('Q1', 'Q2', 'F1')}, {
            'Q1': (['UC1', 'S1', 'Quality'], ['UC1', 'Quality'], 'Security: integrity'),
            'Q2': (['UC1', 'S1', 'Fast'], ['UC1', 'Fast', 'Quality'], 'Flexibility: adaptability and installability'),
            'F1': ([None, None, None], [], None)})
        self.assertEqual(verify65.lost(items), [], 'no story can name a quality')
        self.assertEqual([i for i in items if items[i].get('implied')], ['Quality'])
        self.assertEqual(verify65.items_of(rows, value.format('Fast'), {'u': uc, 's': story})[0]['Q1']['way'][2], 'Fast', 'a project without this value proposition')
        _items, errors = verify65.items_of([{**rows[0], 'qualities': ['Constraint']}], '', {'u': uc, 's': story})
        self.assertEqual(errors[0].split(',')[0], 'Q1: names no ISO quality')

    def test_every_marks_what_holds_for_every_issue(self):
        items, errors = self.ways({'F1': 'UC1, every<br>a: UC2<br>b: UC2, every', 'F2': 'UC1<br>c: every'})
        self.assertEqual(errors, [])
        self.assertEqual([i for i, x in items.items() if x.get('every')], ['F1', 'F1.b', 'F1.c', 'F1.d', 'F2.c'], 'a line of its own says it itself')
        self.assertEqual((items['F1']['up'], items['F2.c']['way']), (['UC1'], ['UC1', 'S1', 'Tools']))

    def test_refuses_a_source_of_no_part(self):
        _items, errors = self.ways({'F1': 'UC1<br>e: UC2<br>and UC2'})
        self.assertEqual([e.split(', which')[0] for e in errors], ["F1: the entry of 'e' in from names no part of it", "F1 names 'and UC2'"])

    def test_a_value_that_nobody_decided_is_no_item(self):
        page = WORK + '\n## Proposed, not decided\n\n### Quality\n\nNeed: a.\n\nSE: b.\n\nMeasure: c.\n'
        items, errors = verify65.items_of(NEEDS, page, {**FILES, 's/1.md': FILES['s/1.md'].replace('[Tools]', '[Tools, Quality]')})
        self.assertEqual((errors, 'Quality' in items, items['Story 1']['up'], items['Q7']['up']), ([], False, ['Tools'], []))

    def test_the_words_of_the_person_are_a_source_and_no_item(self):
        items, errors = verify65.items_of([need('Q22', 'quality', 'Small.', 'Test', source="RD1; the person's bless of 21 Dec", qualities='Security: integrity')], '', {})
        self.assertEqual((errors, items['Q22']['up']), ([], []))

    def test_refuses_a_name_that_is_no_item(self):
        _items, errors = verify65.items_of([NEEDS[0], {**NEEDS[1], 'from': ['a bless']}], WORK, {**FILES, 's/1.md': FILES['s/1.md'].replace('[Tools]', '[Toys]')})
        self.assertEqual([e.split(', which')[0] for e in errors], ["Q7 names 'a bless'", "Story 1 names 'Toys'"])

    def test_refuses_a_file_with_no_text(self):
        _items, errors = verify65.items_of(NEEDS, WORK, {**FILES, 'uc/2.md': FILES['uc/2.md'].replace('Main path', 'Path')})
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
