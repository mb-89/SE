"""Tests of the gate on card writes from outside SE (TR1, F56.a): python -m unittest discover -s tools -p 'test_card_gate.py'."""
import shutil
import unittest
from pathlib import Path

import card_gate as gate

EXAMPLE = (Path(__file__).resolve().parent / "cockpit/test/work-item.md").read_text()
OLD = "---\nid: XY1\nestimate_min: 30\n---\n# XY1 A card\n\n## For the person\n\n1. One thing.\n"
UNTRACED = EXAMPLE.replace("serves: [Q5]", "serves: [DEC-U81]")


def issue(body, labels=("se:package", "se:wait-output")):
    return {"number": 7, "title": "XY1", "state": "open", "body": body, "labels": [{"name": n} for n in labels]}


class Api:
    def __init__(self, comments=()):
        self.calls, self.comments = [], list(comments)

    def __call__(self, method, path, body):
        self.calls.append((method, path, body))
        return self.comments if method == "GET" else None

    def writes(self):
        return [(m, p) for m, p, _b in self.calls if m != "GET"]


@unittest.skipUnless(shutil.which("node"), "the gate needs node")
class Gate(unittest.TestCase):
    def test_a_good_body_passes_and_writes_nothing(self):
        api = Api()
        self.assertEqual(gate.gate("o/r", issue(EXAMPLE), api), [])
        self.assertEqual(api.writes(), [])

    def test_a_failing_edit_goes_back_to_the_body_before_it(self):
        api = Api()
        problems = gate.gate("o/r", issue(UNTRACED), api, "edited", {"body": {"from": EXAMPLE}})
        self.assertTrue(any("serves DEC-U81" in p for p in problems), problems)
        self.assertEqual(api.writes(), [("PATCH", "repos/o/r/issues/7"), ("POST", "repos/o/r/issues/7/comments")])
        self.assertEqual(api.calls[0][2], {"body": EXAMPLE})
        text = api.calls[-1][2]["body"]
        self.assertIn("undone", text)
        self.assertIn("card_write.py", text)

    def test_a_failing_new_card_is_closed_as_not_planned(self):
        for action, label in (("opened", None), ("labeled", "se:package")):
            api = Api()
            gate.gate("o/r", issue(OLD), api, action, None, label)
            self.assertEqual(api.calls[0], ("PATCH", "repos/o/r/issues/7", {"state": "closed", "state_reason": "not_planned"}))
            self.assertIn("closed as not planned", api.calls[-1][2]["body"])

    def test_a_card_that_failed_before_the_edit_too_stays_and_gets_one_comment(self):
        api = Api()
        problems = gate.gate("o/r", issue(OLD), api, "edited", {"body": {"from": OLD + "x"}})
        self.assertIn("not in the work item template", problems[0])
        self.assertEqual(api.writes(), [("POST", "repos/o/r/issues/7/comments")])

    def test_a_missing_row_is_named(self):
        bad = EXAMPLE.replace("| D2 | Does it change a contract? | no | | No |\n", "")
        self.assertTrue(any("D2" in p for p in gate.problems_of(issue(bad))))

    def test_a_fixed_body_gets_its_comment_saying_it_passes(self):
        api = Api([{"id": 5, "body": "Template check: the body breaks the work item template."}])
        gate.gate("o/r", issue(EXAMPLE), api)
        self.assertEqual(api.writes(), [("PATCH", "repos/o/r/issues/comments/5")])
        self.assertEqual(api.calls[-1][2], {"body": "Template check: the body passes."})

    def test_the_old_label_goes(self):
        api = Api()
        gate.gate("o/r", issue(EXAMPLE, ("se:package", "se:wait-output", "se:bad-body")), api)
        self.assertEqual(api.writes(), [("DELETE", "repos/o/r/issues/7/labels/se:bad-body")])

    def test_only_open_cards(self):
        api = Api()
        self.assertEqual(gate.gate("o/r", issue(OLD, ("bug",)), api, "opened"), [])
        self.assertEqual(api.calls, [])


if __name__ == "__main__":
    unittest.main()
