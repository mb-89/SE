"""Tests of the one write path of a card (TR1, F56.a): python -m unittest discover -s tools -p 'test_card_write.py'."""
import shutil
import unittest
from pathlib import Path

import card_write as cw

EXAMPLE = (Path(__file__).resolve().parent / "cockpit/test/work-item.md").read_text()
UNTRACED = EXAMPLE.replace("serves: [Q5]", "serves: [DEC-U81]")


class Api:
    """A fake GitHub: issue 7 in se:wait-input, its comments, and every call it was given."""

    def __init__(self, labels=("se:package", "se:wait-input"), comments=()):
        self.calls, self.labels, self.comments = [], list(labels), list(comments)

    def __call__(self, method, path, body):
        self.calls.append((method, path, body))
        if method == "GET" and path.endswith("/issues/7"):
            return {"number": 7, "title": "ER1.4 Error IDs", "labels": [{"name": n} for n in self.labels]}
        if method == "GET" and "/comments" in path:
            return self.comments
        if method == "POST" and path.endswith("/issues"):
            return {"number": 9}
        return None

    def writes(self):
        return [(m, p) for m, p, _b in self.calls if m != "GET"]


@unittest.skipUnless(shutil.which("node"), "the check needs node")
class Write(unittest.TestCase):
    def test_a_passing_edit_is_written_with_its_labels(self):
        api = Api()
        found, n = cw.write("o/r", EXAMPLE, 7, add=["se:wait-output"], remove=["se:wait-input"], api=api)
        self.assertEqual((found, n), ([], 7))
        self.assertEqual(api.writes(), [("PATCH", "repos/o/r/issues/7"), ("POST", "repos/o/r/issues/7/labels"),
                                        ("DELETE", "repos/o/r/issues/7/labels/se:wait-input")])

    def test_a_card_that_fails_its_trace_is_refused_and_nothing_is_written(self):
        api = Api()
        found, _n = cw.write("o/r", UNTRACED, 7, add=["se:wait-output"], remove=["se:wait-input"], api=api)
        self.assertTrue(any("serves DEC-U81" in p for p in found), found)
        self.assertEqual(api.writes(), [])

    def test_the_card_is_judged_with_the_labels_it_will_have(self):
        design = EXAMPLE[:EXAMPLE.index("## Implementation")]
        self.assertEqual(cw.write("o/r", design, 7, api=Api())[0], [])
        found, _n = cw.write("o/r", design, 7, add=["se:wait-output"], remove=["se:wait-input"], api=Api())
        self.assertTrue(any("Implementation" in p for p in found), found)

    def test_a_body_out_of_the_template_is_refused(self):
        api = Api()
        found, _n = cw.write("o/r", "---\nestimate_min: 5\n---\n# X\n", 7, api=api)
        self.assertIn(cw.NOT_A_WORK_ITEM, found)
        self.assertEqual(api.writes(), [])

    def test_a_new_card_is_created_with_se_package(self):
        api = Api()
        self.assertEqual(cw.write("o/r", EXAMPLE, title="ER1.4 Error IDs", add=["se:wait-output"], api=api), ([], 9))
        self.assertEqual(api.calls[-1][2]["labels"], ["se:package", "se:wait-output"])

    def test_an_answered_state_is_judged_with_its_comments(self):
        api = Api(labels=("se:package", "se:input-blessed"))
        found, _n = cw.write("o/r", EXAMPLE[:EXAMPLE.index("## Implementation")], 7, api=api)
        self.assertTrue(any("has no answer comment" in p for p in found), found)
        self.assertIn(("GET", "repos/o/r/issues/7/comments?per_page=100&page=1", None), api.calls)

    def test_a_dry_run_writes_nothing(self):
        api = Api()
        self.assertEqual(cw.write("o/r", EXAMPLE, 7, add=["se:wait-output"], remove=["se:wait-input"], dry=True, api=api), ([], 7))
        self.assertEqual(api.writes(), [])


if __name__ == "__main__":
    unittest.main()
