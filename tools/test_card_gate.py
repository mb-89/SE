"""Tests of the template gate: python -m unittest discover -s tools -p 'test_card_gate.py'."""
import shutil
import unittest
from pathlib import Path

import card_gate as gate

EXAMPLE = (Path(__file__).resolve().parent / "cockpit/test/work-item.md").read_text()
OLD = "---\nid: XY1\nestimate_min: 30\n---\n# XY1 A card\n\n## For the person\n\n1. One thing.\n"


def issue(body, labels=("se:package", "se:wait-output")):
    return {"number": 7, "title": "XY1", "state": "open", "body": body, "labels": [{"name": n} for n in labels]}


class Api:
    def __init__(self, comments=()):
        self.calls, self.comments = [], list(comments)

    def __call__(self, method, path, body):
        self.calls.append((method, path))
        return self.comments if method == "GET" else None


@unittest.skipUnless(shutil.which("node"), "the gate needs node")
class Gate(unittest.TestCase):
    def test_a_good_body_passes_and_writes_nothing(self):
        api = Api()
        self.assertEqual(gate.gate("o/r", issue(EXAMPLE), api), [])
        self.assertEqual(api.calls, [("GET", "repos/o/r/issues/7/comments?per_page=100")])

    def test_an_old_card_gets_the_label_and_one_comment(self):
        api = Api()
        problems = gate.gate("o/r", issue(OLD), api)
        self.assertIn("not in the work item template", problems[0])
        self.assertEqual(api.calls, [("POST", "repos/o/r/issues/7/labels"), ("GET", "repos/o/r/issues/7/comments?per_page=100"),
                                     ("POST", "repos/o/r/issues/7/comments")])

    def test_a_missing_row_is_named(self):
        bad = EXAMPLE.replace("| D2 | Does it change a contract? | yes | | No |\n", "")
        self.assertTrue(any("D2" in p for p in gate.problems_of(issue(bad))))

    def test_a_fixed_body_loses_the_label_and_its_comment_says_it_passes(self):
        api = Api([{"id": 5, "body": "Template check: the body breaks the work item template."}])
        gate.gate("o/r", issue(EXAMPLE, ("se:package", "se:wait-output", "se:bad-body")), api)
        self.assertEqual(api.calls, [("DELETE", "repos/o/r/issues/7/labels/se:bad-body"),
                                     ("GET", "repos/o/r/issues/7/comments?per_page=100"), ("PATCH", "repos/o/r/issues/comments/5")])

    def test_only_open_cards(self):
        api = Api()
        self.assertEqual(gate.gate("o/r", issue(OLD, ("bug",)), api), [])
        self.assertEqual(api.calls, [])


if __name__ == "__main__":
    unittest.main()
