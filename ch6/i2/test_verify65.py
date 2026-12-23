# traces: F54.e
"""Tests of verify65. Run: python3 -m unittest discover -s ch6/i2 -p 'test_*.py'."""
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


def facet(letter, name, text='t.', says='Test', **more):
    return {'letter': letter, 'name': name, 'text': text, 'verification': {'methods': ['test'], 'pass': says}, **more}


def need(rid, facets, traces=('UC1',), kind='functional', statement='SE shall:', title='T', why='w', **more):
    """The fields of a requirement; facets is its one sentence, or the list of its facets."""
    if isinstance(facets, str):
        facets = [{'verification': {'methods': ['test'], 'pass': facets}}]
    return {'id': rid, 'title': title, 'statement': statement, 'kind': kind, 'facets': facets, 'why': why,
            'traces': list(traces), **more}


class Trace(unittest.TestCase):
    """TR1, F56.a: the trace a card is checked against holds every facet with a 6.5 sentence, and no other."""

    def test_each_facet_with_a_sentence_is_in_the_trace(self):
        ver, backlogged = verify65.verification_of([
            need('F9', [facet('a', 'A', says='Test: one works'), facet('b', 'B', says='Test: b'), facet('c', 'C', state='backlogged')]),
            need('Q7', 'Analysis:\n- one'),
            need('IF2', [facet('a', 'A', says='Test per facet'), facet('b', 'B', says='Test per facet'), facet('c', 'C', state='backlogged')])])
        self.assertEqual(backlogged, {'F9.c', 'IF2.c'})
        self.assertEqual(verify65.trace_of(ver)['facets'], {
            'F9.a': 'Test: one works', 'F9.b': 'Test: b', 'Q7': 'Analysis:<br>- one', 'IF2': 'Test per facet',
            'IF2.a': 'Test per facet', 'IF2.b': 'Test per facet'})

    def test_the_real_trace_is_written_beside_verification_md(self):
        path = os.path.join(os.path.dirname(os.path.abspath(__file__)), 'trace65.json')
        facets = json.load(open(path))['facets']
        self.assertIn('F56.a', facets)
        self.assertTrue(all(facets.values()))


WORK = '''**Tools**
Need: routine by hand.
SE: a tool.
Measure: time.

'''
NEEDS = [
    need('F9', [facet('a', 'Eat', 'the cat eats.'), facet('b', 'Two', state='backlogged')], ['UC1', 'UC2', 'UC3', 'Tools', 'R1'],
         statement='SE shall live:', title='Nine lives', why='It lives'),
    need('Q7', 'Analysis', [], 'quality', 'SE shall be fast.', 'Fast enough', 'Speed', qualities=['performance: time behaviour'])]
FILES = {
    'uc/1.md': '---\nkind: use-case\nid: UC1\ntitle: "Feed"\ntraces: [Story 1]\n---\n# UC1\n\nMain path: open the tin.\nFailures: none.\n',
    'uc/2.md': '---\nkind: use-case\nid: UC2\ntitle: "Pet"\ntraces: [Story 1]\n---\nMain path, only at home: pet it.\n',
    'uc/3.md': '---\nkind: use-case\nid: UC3\nstate: backlogged\ntitle: "Later"\n---\n',
    's/1.md': '---\nkind: story\nid: Story 1\ntitle: "keep a cat"\ntraces: [Tools]\n---\n**Want**\n\nAs a user, I want a cat.\nThe goal is joy.\n\nMore.\n',
    'raid/R1.md': '---\nid: R1\ntemplate: se-std/item/raid\ntype: risk\nstate: open\n---\n\nIt dies\n',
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
        self.assertEqual((items['Q7']['title'], items['R1']['path'], items['R1']['kind'], items['Tools']['path']), ('Fast enough', 'raid/R1.md', 'risk', 'w.md'))
        self.assertEqual((items['UC1']['text'], items['UC2']['text']), ('Open the tin.', 'Pet it.'))
        self.assertEqual(items['Story 1']['text'], 'As a user, I want a cat.\nThe goal is joy.')

    def ways(self, names, **parts):
        """The ways of requirements with these traces, each with the parts a to d, of which parts names the own traces: UC1
        leads to S1 (Tools), UC2 to S1 and S2 (Fast, Lean), UC4 to S3, which names nothing."""
        work = ''.join(f'**{v}**\nNeed: a.\nSE: b.\nMeasure: c.\n\n' for v in ('Tools', 'Fast', 'Lean'))
        split = lambda c: [x for x in c.split(', ') if x]
        reqs = [need(r, [facet(x, x.upper(), **({'traces': split(parts[x])} if x in parts else {})) for x in 'abcd'], split(c))
                for r, c in names.items()]
        up = {'UC1': '[S1]', 'UC2': '[S1, S2]', 'UC4': '[S3]', 'S1': '[Tools]', 'S2': '[Fast, Lean]', 'S3': '[]'}
        text = '---\nkind: {}\nid: {}\ntitle: "t"\ntraces: {}\n---\nMain path: p.\n**Want**\n\nI want.\n'
        items, errors = verify65.items_of(reqs, work, {i: text.format('story' if i[0] == 'S' else 'use-case', i, t) for i, t in up.items()})
        return items, errors

    def test_the_way_is_the_first_use_case_and_the_value_and_the_story_that_names_it(self):
        items, errors = self.ways({'F1': 'UC2, UC1, Lean', 'F2': 'UC1', 'F3': 'UC2', 'F4': 'UC4', 'F5': '', 'F6': 'Tools, UC2', 'F7': 'F1, UC1', 'F8': 'UC4, Fast', 'F9': 'F1'})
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
        items, errors = self.ways({'F1': 'UC2, Lean'}, a='UC1, Tools', b='Fast', c='Fast', d='UC1')
        self.assertEqual(errors, [])
        self.assertEqual([items['F1.' + x]['way'] for x in 'abcd'],
                         [['UC1', 'S1', 'Tools'], ['UC2', 'S2', 'Fast'], ['UC2', 'S2', 'Fast'], ['UC1', 'S1', 'Tools']])
        self.assertEqual([items['F1.' + x]['up'] for x in 'ad'], [['F1', 'UC1', 'Tools'], ['F1', 'UC1']])

    def test_a_quality_requirement_leads_to_the_value_quality(self):
        value, uc = '**{}**\nNeed: a.\nSE: b.\nMeasure: c.\n\n', '---\nkind: use-case\nid: UC1\ntitle: "t"\ntraces: [S1]\n---\nMain path: p.\n'
        story = '---\nkind: story\nid: S1\ntitle: "t"\ntraces: [Fast]\n---\n**Want**\n\nI want.\n'
        q = lambda rid, names, *up: need(rid, 'Test', up, 'quality', qualities=names)
        reqs = [q('Q1', ['security: integrity'], 'UC1'), q('Q2', ['flexibility: adaptability', 'flexibility: installability'], 'UC1', 'Fast'),
                need('F1', 'Test', [])]
        items, errors = verify65.items_of(reqs, value.format('Fast') + value.format('Quality'), {'u': uc, 's': story})
        self.assertEqual(errors, [])
        self.assertEqual({i: (items[i]['way'], items[i]['up'], items[i].get('quality')) for i in ('Q1', 'Q2', 'F1')}, {
            'Q1': (['UC1', 'S1', 'Quality'], ['UC1', 'Quality'], 'Security: integrity'),
            'Q2': (['UC1', 'S1', 'Fast'], ['UC1', 'Fast', 'Quality'], 'Flexibility: adaptability and installability'),
            'F1': ([None, None, None], [], None)})
        self.assertEqual(verify65.lost(items), [], 'no story can name a quality')
        self.assertEqual([i for i in items if items[i].get('implied')], ['Quality'])
        self.assertEqual(verify65.items_of(reqs, value.format('Fast'), {'u': uc, 's': story})[0]['Q1']['way'][2], 'Fast', 'a project without this value proposition')
        _items, errors = verify65.items_of([q('Q1', [])], '', {'u': uc, 's': story})
        self.assertEqual(errors[0].split(',')[0], 'Q1: names no ISO quality')

    def test_every_marks_what_holds_for_every_issue(self):
        items, errors = self.ways({'F1': 'UC1, every'}, a='UC2', b='UC2, every')
        self.assertEqual(errors, [])
        self.assertEqual([i for i, x in items.items() if x.get('every')], ['F1', 'F1.b', 'F1.c', 'F1.d'], 'traces of its own say it themselves')
        self.assertEqual(items['F1']['up'], ['UC1'])
        items, _errors = self.ways({'F2': 'UC1'}, c='every')
        self.assertEqual(([i for i, x in items.items() if x.get('every')], items['F2.c']['way']), (['F2.c'], ['UC1', 'S1', 'Tools']))

    def test_refuses_a_name_that_is_no_item(self):
        _items, errors = verify65.items_of([NEEDS[0], {**NEEDS[1], 'traces': ['a bless']}], WORK, {**FILES, 's/1.md': FILES['s/1.md'].replace('[Tools]', '[Toys]')})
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
