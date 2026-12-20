"""Tests of the batch engine (BAT1): python -m unittest discover -s tools -p 'test_card_batch.py'.

All in memory: a fake client with the SDK's shapes (`messages.batches.create`, `retrieve`, `results`) and fake
issues. They tie to the new 6.5 sentence of BAT1: "Test: a one-step request goes at once as a checked batch at half
price; an urgent card goes on the standard API; a design waits beyond 3 dependency steps."
"""
import json
import math
import tempfile
import unittest
from pathlib import Path
from types import SimpleNamespace as NS

import card_batch as engine

CONFIG = engine.settings({})


def usage(i=1000, o=1000, write=0, read=0):
    return NS(input_tokens=i, output_tokens=o, cache_creation_input_tokens=write, cache_read_input_tokens=read)


def message(text, stop="end_turn"):
    return NS(content=[NS(type="text", text=text)], stop_reason=stop, usage=usage())


class FakeBatches:
    """The SDK's `client.messages.batches`: `answer(custom_id, params)` gives one entry's result."""

    def __init__(self, answer, ended_after=0):
        self.answer, self.ended_after = answer, ended_after
        self.created, self.polls = [], 0

    def create(self, requests):
        self.created.append(requests)
        return NS(id=f"msgbatch_{len(self.created)}", processing_status="in_progress")

    def retrieve(self, batch_id):
        self.polls += 1
        return NS(id=batch_id, processing_status="ended" if self.polls > self.ended_after else "in_progress")

    def results(self, batch_id):
        sent = self.created[int(batch_id.split("_")[1]) - 1]
        entries = [NS(custom_id=r["custom_id"], result=self.answer(r["custom_id"], r["params"])) for r in sent]
        return list(reversed(entries))  # the API's order is any order


def succeeded(text, stop="end_turn"):
    return NS(type="succeeded", message=message(text, stop))


def client(answer, ended_after=0):
    return NS(messages=NS(batches=FakeBatches(answer, ended_after)))


def batch_door(fake, wait_min=330):
    clock = [0.0]
    return engine.BatchDoor(fake, "m", "medium", poll_s=60, wait_min=wait_min,
                            sleep=lambda s: clock.__setitem__(0, clock[0] + s), clock=lambda: clock[0])


def request(item, text="body", urgent=False):
    return engine.Request(engine.item_id(item, text), "system", [{"role": "user", "content": f"card {item}"}], urgent)


def doors(batch, standard=None):
    return {"batch": batch, "standard": standard or batch}


def ok(rid, text):
    return []


class Engine(unittest.TestCase):
    def test_t1_a_batch_of_one_is_sent_at_once(self):
        fake = client(lambda cid, params: succeeded("fine"))
        out = engine.run([request("c1")], ok, doors(batch_door(fake)), CONFIG)
        self.assertEqual(len(fake.messages.batches.created), 1)
        self.assertEqual(len(fake.messages.batches.created[0]), 1)
        self.assertEqual((out[0].text, out[0].problems, out[0].rounds), ("fine", [], 1))

    def test_t2_results_out_of_order_match_by_custom_id(self):
        fake = client(lambda cid, params: succeeded(params["messages"][0]["content"]))
        reqs = [request(f"c{n}", f"b{n}") for n in range(1, 6)] + [request("c" + "9" * 50, "long")]
        out = engine.run(reqs, ok, doors(batch_door(fake)), CONFIG)
        self.assertEqual([o.text for o in out], [r.messages[0]["content"] for r in reqs])
        for sent in fake.messages.batches.created[0]:
            self.assertRegex(sent["custom_id"], r"^[a-zA-Z0-9_-]{1,64}$")
        self.assertRegex(fake.messages.batches.created[0][0]["custom_id"], r"^c1-r1-[0-9a-f]{8}$")

    def test_t3_a_refused_answer_goes_in_a_smaller_round_with_its_problems(self):
        fake = client(lambda cid, params: succeeded("bad" if cid.startswith("c2-r1") else "good"))
        check = lambda rid, text: ["O2 is missing"] if text == "bad" else []
        out = engine.run([request("c1"), request("c2"), request("c3")], check, doors(batch_door(fake)), CONFIG)
        created = fake.messages.batches.created
        self.assertEqual([len(c) for c in created], [3, 1])
        again = created[1][0]
        self.assertTrue(again["custom_id"].startswith("c2-r2-"))
        self.assertEqual([m["role"] for m in again["params"]["messages"]], ["user", "assistant", "user"])
        self.assertIn("O2 is missing", again["params"]["messages"][-1]["content"])
        self.assertEqual([(o.problems, o.rounds) for o in out], [([], 1), ([], 2), ([], 1)])

    def test_t4_errored_and_expired_go_again_a_refusal_does_not(self):
        def answer(cid, params):
            if cid.startswith("c1"):
                return NS(type="errored", error=NS(type="error", error=NS(type="api_error", message="overloaded")))
            if cid.startswith("c2-r1"):
                return NS(type="expired")
            return succeeded("no", "refusal") if cid.startswith("c3") else succeeded("fine")
        fake = client(answer)
        out = engine.run([request("c1"), request("c2"), request("c3")], ok, doors(batch_door(fake)), CONFIG)
        self.assertEqual([len(c) for c in fake.messages.batches.created], [3, 2, 1])  # c1 three times, then no more
        self.assertEqual(out[0].rounds, CONFIG["SE_BATCH_ROUNDS"])
        self.assertIn("errored: overloaded", out[0].problems[0])
        self.assertEqual((out[1].text, out[1].problems, out[1].rounds), ("fine", [], 2))
        self.assertEqual(out[2].rounds, 1)
        self.assertTrue(out[2].error.startswith("refusal"))

    def test_t5_the_batch_price_is_half_cache_tokens_included(self):
        use = usage(1000, 2000, write=3000, read=40000)
        full = engine.cost_of(use)
        self.assertAlmostEqual(full, (1000 * 4 + 2000 * 20 + 3000 * 5 + 40000 * 0.2) / 1e6)
        self.assertAlmostEqual(engine.cost_of(use, engine.BATCH_FACTOR), full / 2)
        fake = client(lambda cid, params: succeeded("fine"))
        out = engine.run([request("c1")], ok, doors(batch_door(fake)), CONFIG)
        self.assertAlmostEqual(out[0].cost, engine.cost_of(usage()) / 2)

    def test_t6_an_urgent_request_goes_to_the_standard_door_beside_the_batch(self):
        fake = client(lambda cid, params: succeeded("batched"))
        asked = []
        standard = engine.StandardDoor(ask=lambda system, messages: (asked.append(messages) or "at once", 0.3))
        out = engine.run([request("c1"), request("c2", urgent=True)], ok, doors(batch_door(fake), standard), CONFIG)
        self.assertEqual([r["custom_id"][:2] for r in fake.messages.batches.created[0]], ["c1"])
        self.assertEqual(len(asked), 1)
        self.assertEqual((out[1].text, out[1].cost), ("at once", 0.3))
        self.assertEqual(out[0].text, "batched")

    def test_t7_urgent(self):
        card = lambda n, body="": {"number": n, "body": body}
        # 2 <- 3 <- 4 <- 5 and 2 <- 6: five cards wait on 1, also through a chain; four on 2.
        graph = {1: set(), 2: {1}, 3: {2}, 4: {3}, 5: {4}, 6: {2}, 7: set()}
        self.assertTrue(engine.urgent(card(1), graph, CONFIG))
        self.assertFalse(engine.urgent(card(2), graph, CONFIG))
        self.assertTrue(engine.urgent(card(7, "---\nid: X\nurgent: true\n---\n"), graph, CONFIG))
        self.assertFalse(engine.urgent(card(7), graph, CONFIG))

    def test_t8_depth_and_reach(self):
        card = lambda n: {"number": n}
        graph = {1: set(), 2: {1}, 3: {2}, 4: {3, 1}, 5: {4}, 8: {9}, 9: {8}}
        self.assertEqual([engine.depth(card(n), graph) for n in (1, 2, 4)], [0, 1, 3])
        self.assertTrue(engine.in_reach(card(4), graph, CONFIG))
        self.assertFalse(engine.in_reach(card(5), graph, CONFIG))
        self.assertEqual(engine.depth(card(8), graph), math.inf)
        self.assertFalse(engine.in_reach(card(8), graph, CONFIG))

    def test_t8_graph_reads_only_cards_with_an_open_blocker(self):
        calls = []

        def api(method, path, body):
            calls.append(path)
            return [{"number": 1, "state": "open"}, {"number": 9, "state": "closed"}]
        issues = [{"number": 1, "issue_dependencies_summary": {"blocked_by": 0, "total_blocked_by": 3}},
                  {"number": 2, "issue_dependencies_summary": {"blocked_by": 1, "total_blocked_by": 2}}]
        self.assertEqual(engine.graph(issues, api, "o/r"), {1: set(), 2: {1}})
        self.assertEqual(calls, ["repos/o/r/issues/2/dependencies/blocked_by?per_page=100&page=1"])

    def test_t9_a_state_file_brings_a_batch_back_and_a_changed_card_is_skipped(self):
        fake = client(lambda cid, params: succeeded("late"), ended_after=10 ** 6)
        with tempfile.TemporaryDirectory() as folder:
            path = Path(folder, "batch.json")
            first = engine.run([request("c1"), request("c2")], ok, doors(batch_door(fake, wait_min=5)), CONFIG,
                               state_path=path, meta={"again": True})
            self.assertTrue(all(o.error.startswith("waiting") and o.batch == "msgbatch_1" for o in first))
            state = engine.load_state(path)
            self.assertEqual((state["again"], state["batches"][0]["id"]), (True, "msgbatch_1"))
            fake.messages.batches.ended_after = 0
            later = engine.run([request("c1"), request("c2", "changed")], ok, doors(batch_door(fake)), CONFIG,
                               state_path=path, state=state)
            self.assertEqual(len(fake.messages.batches.created), 1)  # nothing sent again
            self.assertEqual((later[0].text, later[0].rounds), ("late", 1))
            self.assertIn("changed while it waited", later[1].error)
            self.assertEqual(later[1].text, "")
            self.assertEqual(engine.load_state(path)["batches"], [])

    def test_t10_the_list_door_writes_requests_and_reads_answers(self):
        with tempfile.TemporaryDirectory() as folder:
            door = engine.ListDoor(Path(folder))
            batch = door.submit([request("c1"), request("c2")], 1)
            lines = [json.loads(x) for x in Path(folder, batch.id, "requests.jsonl").read_text().splitlines()]
            self.assertEqual([x["custom_id"][:5] for x in lines], ["c1-r1", "c2-r1"])
            self.assertEqual(set(lines[0]), {"custom_id", "system", "messages"})
            self.assertFalse(door.wait(batch))
            answer = {"custom_id": lines[1]["custom_id"], "text": "hi"}
            Path(folder, batch.id, "answers.jsonl").write_text(json.dumps(answer) + "\n")
            self.assertTrue(door.wait(batch))
            answers = {a.id[:2]: a for a in door.results(batch)}
            self.assertEqual((answers["c2"].text, answers["c2"].cost), ("hi", 0.0))
            self.assertTrue(answers["c1"].error.startswith("errored"))

    def test_t11_no_batch_request_holds_fallbacks_or_a_beta(self):
        fake = client(lambda cid, params: succeeded("fine"))
        engine.run([request("c1")], ok, doors(batch_door(fake)), CONFIG)
        params = fake.messages.batches.created[0][0]["params"]
        self.assertFalse({"fallbacks", "betas", "extra_body", "stream"} & set(params))
        self.assertEqual(params["system"][0]["cache_control"], {"type": "ephemeral"})

    def test_settings_come_from_the_environment(self):
        self.assertEqual(engine.settings({"SE_BATCH_ROUNDS": "2", "SE_BATCH_POLL_S": ""})["SE_BATCH_ROUNDS"], 2)
        self.assertEqual(engine.settings({})["SE_BATCH_DESIGN_DEPTH"], 3)
        self.assertEqual([s[0] for s in engine.SETTINGS], list(CONFIG))
        with self.assertRaises(SystemExit):
            engine.settings({"SE_BATCH_ROUNDS": "three"})


if __name__ == "__main__":
    unittest.main()
