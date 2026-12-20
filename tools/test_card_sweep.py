"""Tests of the sweep (RUN3): python -m unittest discover -s tools -p 'test_card_sweep.py'."""
import shutil
import unittest
from pathlib import Path
from types import SimpleNamespace

import card_sweep as sweep

TREE = Path(__file__).resolve().parent.parent
EXAMPLE = (TREE / "tools/cockpit/test/work-item.md").read_text()
OLD = "---\nid: XY1\nestimate_min: 30\n---\n# XY1 A card\n\n## For the person\n\n1. One thing.\n"


def issue(number=7, labels=("se:package", "se:iter-2", "se:wait-output"), body=OLD):
    return {"number": number, "title": "XY1 A card", "labels": [{"name": n} for n in labels], "body": body}


def answer(body, person="no"):
    return f"<body>\n{body}</body>\n<with-person>{person}</with-person>\n<note>moved</note>"


@unittest.skipUnless(shutil.which("node"), "the writer check needs node")
class Sweep(unittest.TestCase):
    def test_system_text_holds_the_template(self):
        text = sweep.agent_text(TREE)
        for part in ("## The work item template", '"name":"work-item"', "## Field report", "WORD FOR WORD"):
            self.assertIn(part, text)

    def test_a_good_body_passes_in_one_try(self):
        calls = []
        ask = lambda system, messages: (calls.append(messages) or answer(EXAMPLE), 0.1)
        r = sweep.sweep_one(issue(), [], "sys", ask, TREE)
        self.assertEqual(r.problems, [])
        self.assertEqual((r.tries, len(calls), r.with_person, r.note), (1, 1, False, "moved"))
        self.assertEqual(r.flags(), "api/trivial · api/-")

    def test_a_refused_body_goes_back_with_its_problems(self):
        bad = EXAMPLE.replace("| O2 | Which checks show it is done? | yes | | the ER1.0 check finds no error without an ID (new 6.5 sentence: every error of notes and the log carries an ID) |\n", "")
        answers = iter([answer(bad), answer(EXAMPLE, "yes")])
        seen = []
        ask = lambda system, messages: (seen.append(list(messages)) or next(answers), 0.2)
        r = sweep.sweep_one(issue(), [], "sys", ask, TREE)
        self.assertEqual((r.problems, r.tries, r.with_person), ([], 2, True))
        self.assertIn("O2", seen[1][-1]["content"])
        self.assertAlmostEqual(r.cost, 0.4)

    def test_never_written_after_three_refusals(self):
        ask = lambda system, messages: (answer(OLD), 0.1)
        r = sweep.sweep_one(issue(), [], "sys", ask, TREE)
        self.assertEqual(r.tries, 3)
        self.assertTrue(r.problems)
        self.assertIn("NOT DONE", sweep.report([r], False))

    def test_an_old_answer_record_is_not_the_bodys_problem(self):
        card = issue(labels=("se:package", "se:input-blessed"))
        self.assertEqual(sweep.check(TREE, card, EXAMPLE, [{"body": "Blessed by the person", "user": {"login": "a"}}]), [])

    def test_a_title_with_a_colon_keeps_the_answer_record_out(self):
        card = dict(issue(labels=("se:package", "se:input-blessed")), title="SET1.3 SE templates: modules on remotes")
        self.assertEqual(sweep.check(TREE, card, EXAMPLE, [{"body": "Blessed by the person", "user": {"login": "a"}}]), [])

    def test_old_cards_only_once_and_not_while_a_run_works_them(self):
        cards = [issue(1), issue(2, body=EXAMPLE), issue(3, labels=("se:package", "se:runner")),
                 issue(4, labels=("work",)), dict(issue(5), pull_request={})]
        self.assertEqual([c["number"] for c in sweep.old_cards(cards, [])], [1])
        self.assertEqual(sweep.old_cards(cards, [2]), [])

    def test_write_sets_the_tag_and_keeps_the_bless(self):
        calls = []
        api = lambda method, path, body: calls.append((method, path, body))
        card = issue(labels=("se:package", "se:input-blessed", "se:for-runner"))
        r = sweep.Result(7, "XY1", "se:input-blessed", body=EXAMPLE, with_person=True)
        sweep.write_one("o/r", card, r, "RUN", api=api)
        self.assertEqual([(m, p) for m, p, _ in calls], [
            ("PATCH", "repos/o/r/issues/7"), ("POST", "repos/o/r/issues/7/labels"),
            ("DELETE", "repos/o/r/issues/7/labels/se:for-runner"), ("POST", "repos/o/r/issues/7/comments")])
        self.assertTrue(calls[-1][2]["body"].startswith("Blessed by the integrator"))

    def test_a_card_not_blessed_gets_no_bless_and_loses_the_tag(self):
        calls = []
        api = lambda method, path, body: calls.append((method, path))
        card = issue(labels=("se:package", "se:wait-input", "se:with-person"))
        sweep.write_one("o/r", card, sweep.Result(7, "XY1", "se:wait-input", body=EXAMPLE), "RUN", api=api)
        self.assertEqual(calls, [("PATCH", "repos/o/r/issues/7"), ("DELETE", "repos/o/r/issues/7/labels/se:with-person")])

    def test_again_takes_the_waiting_cards_in_the_template(self):
        cards = [issue(1), issue(2, body=EXAMPLE), issue(3, labels=("se:package", "se:wait-input"), body=EXAMPLE),
                 issue(4, labels=("se:package", "se:input-blessed"), body=EXAMPLE),
                 issue(5, labels=("se:package", "se:wait-input", "se:runner"), body=EXAMPLE)]
        self.assertEqual([c["number"] for c in sweep.waiting_cards(cards, [])], [2, 3])
        self.assertEqual([c["number"] for c in sweep.waiting_cards(cards, [3])], [3])

    def test_again_needs_version_2_and_reads_the_work_left(self):
        v1 = EXAMPLE.replace("template_version: 2\n", "")
        self.assertIn("the front matter needs `template_version: 2`", sweep.check(TREE, issue(body=v1), v1, [], again=True))
        self.assertNotIn("the front matter needs `template_version: 2`", sweep.check(TREE, issue(body=EXAMPLE), EXAMPLE, [], again=True))
        self.assertEqual(sweep.parse_left("<back-to-runner>none</back-to-runner>"), [])
        self.assertEqual(sweep.parse_left("<back-to-runner>\n- Tie T3 to F56.c\n- Wire the help\n</back-to-runner>"),
                         ["Tie T3 to F56.c", "Wire the help"])

    def test_again_gives_the_model_the_cards_6_5_sentences(self):
        text = sweep.card_text(issue(body="---\nid: PS2.10\n---\n"), [], TREE)
        self.assertIn("| F56.b |", text)
        self.assertIn("None.", sweep.card_text(issue(body="---\nid: ZZ9.9\n---\n"), [], TREE))
        self.assertIn("Every open point is a failure", sweep.agent_text(TREE, sweep.AGAIN))

    def test_an_output_with_work_left_goes_back_to_the_runner(self):
        calls = []
        api = lambda method, path, body: calls.append((method, path, body))
        card = issue(labels=("se:package", "se:wait-output", "se:with-person"))
        r = sweep.Result(7, "XY1", "se:wait-output", body=EXAMPLE, with_person=True, left=["Tie T3 to F56.c"])
        sweep.write_again("o/r", card, r, "RUN", api=api)
        self.assertEqual([(m, p) for m, p, _ in calls], [
            ("PATCH", "repos/o/r/issues/7"), ("DELETE", "repos/o/r/issues/7/labels/se:with-person"),
            ("DELETE", "repos/o/r/issues/7/labels/se:wait-output"), ("POST", "repos/o/r/issues/7/labels"),
            ("POST", "repos/o/r/issues/7/comments")])
        self.assertEqual(calls[3][2], {"labels": ["se:input-blessed"]})
        self.assertTrue(calls[-1][2]["body"].startswith("Blessed by the integrator"))
        self.assertIn("- Tie T3 to F56.c", calls[-1][2]["body"])

    def test_an_input_with_work_left_loses_its_wait_label_only(self):
        calls = []
        api = lambda method, path, body: calls.append((method, path))
        card = issue(labels=("se:package", "se:wait-input"))
        sweep.write_again("o/r", card, sweep.Result(7, "XY1", "se:wait-input", body=EXAMPLE, left=["Decide D3"]), "RUN", api=api)
        self.assertEqual(calls, [("PATCH", "repos/o/r/issues/7"), ("DELETE", "repos/o/r/issues/7/labels/se:wait-input"),
                                 ("POST", "repos/o/r/issues/7/comments")])
        calls.clear()
        sweep.write_again("o/r", card, sweep.Result(7, "XY1", "se:wait-input", body=EXAMPLE), "RUN", api=api)
        self.assertEqual(calls, [("PATCH", "repos/o/r/issues/7")])

    def test_cost(self):
        usage = SimpleNamespace(input_tokens=1000, output_tokens=1000, cache_creation_input_tokens=0, cache_read_input_tokens=10000)
        self.assertAlmostEqual(sweep.cost_of(usage), 0.026)


if __name__ == "__main__":
    unittest.main()
