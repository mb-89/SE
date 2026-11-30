"""The decision deck's answers bundle (components/render/deck/deck_answers.js) on a fake of obs-html and of the hosts' runtimes.

Every mode of BUNDLE_MODES runs in one node run (`bundled`): the ways the answers leave through the Claude
app's runtime, what the reader is told, each host's adapter and the deck's open or closed state. The real
deck in a browser is tests/test_deck.py's.
"""

from __future__ import annotations

import json
import shutil
import subprocess
from pathlib import Path

import pytest

ROOT = Path(__file__).resolve().parents[1]
BUNDLE = ROOT / "components" / "render" / "deck" / "deck_answers.js"
BUNDLE_ID = "se-answers"  # the id deck_answers.js registers with (components/render/deck BundleID)
from test_deck import PAYLOAD, STATE_ENTRIES  # noqa: E402


# The answers bundle on a fake of obs-html and of the Claude app's runtime, one case per mode: the
# runtime's modes are what `artifact.publish` and `comments.sendToClaude` do (ok, or a rejection code).
# Every mode runs in one node run (`bundled`), each case in a fresh context of its own (node's vm), so
# no page's globals reach another's.
BUNDLE_DOUBLE = """
const vm = require("vm");
const bundle = require("fs").readFileSync(process.argv[1], "utf8");
const [payload, modes] = [JSON.parse(process.argv[2]), JSON.parse(process.argv[3])];
// One page: its globals are its context's; `report` takes what the bundle did.
function page() {
    const element = () => {
        const node = {dataset: {}, style: {}, children: [], setAttribute() {}, addEventListener() {},
                      after() {}, prepend: child => node.children.unshift(child),
                      replaceChildren: (...children) => { node.children = children; }};
        return node;
    };
    const body = element();
    const calls = {application: null, sink: null, published: [], comments: [], warnings: [], notices: [], created: 0,
                   posted: [], order: []};
    globalThis.console = {...console, warn: message => calls.warnings.push(message)};
    if (mode.deck) globalThis.seDeck = mode.deck;
    globalThis.document = {body, title: "Deck", querySelector: () => null, addEventListener() {},
                           createElement: () => { calls.created += 1; return element(); }};
    if (!mode.noNotices) globalThis.obsNotices = {post: entry => calls.notices.push(["post", entry]),
                                                  reveal: id => calls.notices.push(["reveal", id]),
                                                  remove: id => calls.notices.push(["remove", id])};
    globalThis.fetch = async (...args) => {
        calls.posted.push(args);
        throw new Error("No network is available to this standalone deck");
    };
    globalThis.obsArtifact = {
        registerApplication: application => { calls.application = [application.id, application.actions]; },
        trustedExtension: namespace => ({register: sink => { calls.sink = {namespace, ...sink}; }}),
    };
    const refusal = code => Object.assign(new Error(`refused: ${code}`), {code});
    const claude = {use: async name => {
        if (name === "artifact") return {publish: async files => {
            calls.order.push("publish");
            if (mode.files !== "ok") throw refusal(mode.files);
            calls.published.push(files);
            return {version: "v2"};
        }};
        if (name === "comments") return {
            anchorFor: async node => ({element: node === body ? "body" : "other"}),
            canSendToClaude: async () => mode.canSend ?? "available",
            sendToClaude: async target => {
                calls.order.push("comment");
                await new Promise(resolve => setTimeout(resolve, 5));  // the shell's round trip
                if (mode.comment !== "ok") throw refusal(mode.comment);
                calls.comments.push(target);
                calls.order.push("comment sent");
                return {threadId: "t1", commentId: "c1"};
            },
        };
        return null;
    }};
    if (!mode.late) globalThis.claude = claude;
    eval(bundle);
    (async () => {
        const registered = calls.sink !== null;  // Registered at the first run, with or without claude.
        if (!registered) {  // No sink of its own: obs-html's own sinks take the answers.
            report({registered, application: calls.application, warnings: calls.warnings, posted: calls.posted});
            return;
        }
        if (mode.late && !mode.never) globalThis.claude = claude;
        let result = null, error = null;
        try { result = await calls.sink.send(payload); }
        catch (failure) { error = {message: failure.message, code: failure.code, failed: failure.failed}; }
        report({registered, application: calls.application, namespace: calls.sink.namespace,
                id: calls.sink.id, name: calls.sink.name ?? null, result, error,
                elements: calls.created + body.children.length, notices: calls.notices,
                published: calls.published, comments: calls.comments, warnings: calls.warnings,
                posted: calls.posted, order: calls.order});
    })();
}
(async () => {
    const results = [];
    for (const mode of modes) {
        results.push(await new Promise(report => vm.runInNewContext(`(${page})()`,
            {bundle, payload, mode, report, console, TextEncoder, setTimeout})));
    }
    console.log(JSON.stringify(results));
})();
"""

# Every mode a test below runs the bundle in.
BUNDLE_MODES = [
    {"files": "ok", "comment": "ok"},
    {"files": "ok", "comment": "ok", "deck": {"title": "Storage", "decisions": ["record", "open"]}},
    {"files": "ok", "comment": "ok", "deck": {"title": "Storage"}},
    {"files": "ok", "comment": "ok", "deck": {"title": 1, "decisions": []}},
    {"files": "capability_disabled", "comment": "ok"},
    {"files": "ok", "comment": "claude_unavailable"},
    {"files": "ok", "comment": "claude_unavailable", "noNotices": True},
    {"files": "capability_disabled", "comment": "claude_unavailable"},
    {"files": "ok", "comment": "ok", "late": True},
    {"files": "ok", "comment": "ok", "late": True, "never": True},
    *({"files": "ok", "comment": "ok", "canSend": state} for state in ("no_session", "writers_only", "off")),
    *({"files": "ok", "comment": "ok", "deck": {"title": "Retro", "decisions": [], "host": host}, **where}
      for host in ("claude-app", "claude-code", "copilot", "local", "vscode")
      for where in ({}, {"late": True, "never": True})),
    *({"files": "ok", "comment": "ok", "deck": {"title": "Retro", "decisions": [], "host": host, "state": state}}
      for host in ("claude-app", "local") for state in ("open", "closed", "ajar")),
]


def _mode_key(mode: dict) -> str:
    return json.dumps(mode, sort_keys=True)


@pytest.fixture(scope="module")
def bundled() -> dict[str, dict]:
    """What the bundle did in each of BUNDLE_MODES, by the mode's JSON: one node run for them all."""
    if shutil.which("node") is None:
        pytest.skip("node is not installed")
    result = subprocess.run(["node", "-e", BUNDLE_DOUBLE, str(BUNDLE), json.dumps(PAYLOAD),
                             json.dumps(BUNDLE_MODES)], capture_output=True, text=True)
    assert result.returncode == 0, result.stderr
    return {_mode_key(mode): calls for mode, calls in zip(BUNDLE_MODES, json.loads(result.stdout), strict=True)}


def _bundle(bundled: dict[str, dict], **mode: object) -> dict:
    assert _mode_key(mode) in bundled, f"add {mode} to BUNDLE_MODES"
    return bundled[_mode_key(mode)]


def _send_notices(calls: dict) -> list[list]:
    """The notice-center calls of the send itself, without the deck's state entry the bundle posts at load."""
    def ident(call: list) -> str:
        return call[1]["id"] if isinstance(call[1], dict) else call[1]
    return [call for call in calls["notices"] if ident(call) != "se-deck-state"]


def _send_warnings(calls: dict) -> list[str]:
    """The console warnings of the send itself, without the one of a double that carries no deck data."""
    return [warning for warning in calls["warnings"] if "readable deck data" not in warning]


def test_the_bundle_saves_answers_json_and_sends_the_comment_to_claude(bundled):
    calls = _bundle(bundled, files="ok", comment="ok")
    assert calls["application"] == [BUNDLE_ID, []]
    assert (calls["namespace"], calls["id"]) == ("obsHtml.answers", "claude-artifact")
    assert calls["result"] == {"ways": ["answers.json", "comment"], "failed": {}, "written": "answers.json",
                               "version": "v2", "comment": {"threadId": "t1"}}
    assert [list(files) for files in calls["published"]] == [["answers.json"]]
    assert json.loads(calls["published"][0]["answers.json"]) == PAYLOAD
    [comment] = calls["comments"]
    assert comment["anchor"] == {"element": "body"}
    assert comment["text"].splitlines()[1:5] == ["- record: pick C: C needs no second place.", "- swipe: bless",
                                                 "- keep: bless: Fine as it is.", "- later: comment: Only a thought."]
    assert json.loads(comment["text"].split("answers.json:\n", 1)[1]) == PAYLOAD
    assert len(comment["text"].encode()) <= 4096
    assert calls["name"] == "Claude"
    assert (calls["elements"], _send_notices(calls), _send_warnings(calls)) == (0, [["remove", "se-answers-partly"]], [])


def test_the_bundle_takes_the_title_and_the_open_decisions_from_the_decks_data(bundled):
    calls = _bundle(bundled, files="ok", comment="ok", deck={"title": "Storage", "decisions": ["record", "open"]})
    assert calls["warnings"] == []
    [comment] = calls["comments"]
    lines = comment["text"].splitlines()
    assert lines[0] == 'Answers from the decision deck "Storage" (se-answers):'
    assert lines[5] == "- open: no answer"
    assert "- record: no answer" not in lines


@pytest.mark.parametrize("data", [None, {"title": "Storage"}, {"title": 1, "decisions": []}],
                         ids=["none", "no-decisions", "no-title"])
def test_without_readable_deck_data_the_bundle_says_so_once_and_still_sends(bundled, data):
    calls = _bundle(bundled, files="ok", comment="ok", **({"deck": data} if data else {}))
    [warning] = calls["warnings"]
    assert warning.startswith("se-answers: this deck carries no readable deck data (globalThis.seDeck)")
    assert calls["result"]["ways"] == ["answers.json", "comment"]
    [comment] = calls["comments"]
    assert comment["text"].splitlines()[0] == 'Answers from the decision deck "Deck" (se-answers):'
    assert "no answer" not in comment["text"]


def partly_comment(reason: str = "") -> dict:
    return {"id": "se-answers-partly", "severity": "warning", "title": "No message to Claude",
            "details": ["Your answers are saved with this page, where Claude reads them, but the message to "
                        f"Claude did not go through. {reason + ' ' if reason else ''}If Claude does not answer, say "
                        "in the chat that you sent them."]}


PARTLY = {
    "comment": partly_comment("Claude could not take the message just now."),
    "answers.json": {"id": "se-answers-partly", "severity": "warning", "title": "Not saved with the page",
                     "details": ["Claude got your answers as a message, but they could not be saved with this page."]},
}


@pytest.mark.parametrize(("files", "comment", "failed"), [("capability_disabled", "ok", "answers.json"),
                                                          ("ok", "claude_unavailable", "comment")])
def test_a_send_where_one_way_failed_posts_one_plain_warning(bundled, files, comment, failed):
    calls = _bundle(bundled, files=files, comment=comment)
    assert calls["error"] is None
    code = files if failed == "answers.json" else comment
    assert calls["result"]["failed"] == {failed: code}
    assert calls["result"]["ways"] == [way for way in ("answers.json", "comment") if way != failed]
    revealed = [["reveal", "se-answers-partly"]] if failed == "comment" else []
    assert _send_notices(calls) == [["post", PARTLY[failed]], *revealed]
    text = json.dumps(PARTLY[failed])
    assert "answers.json" not in text and code not in text
    [warning] = _send_warnings(calls)
    assert warning.startswith("se-answers: ") and code in warning
    assert calls["elements"] == 0


@pytest.mark.parametrize("state", ["open", "ajar"])
def test_an_open_deck_says_so_first_and_sends_through_its_host(bundled, state):
    """SE#1675: a deck shows whether anyone listens for its answers; one that names no known state is open."""
    calls = _bundle(bundled, files="ok", comment="ok",
                    deck={"title": "Retro", "decisions": [], "host": "claude-app", "state": state})
    assert calls["notices"][0] == ["post", STATE_ENTRIES["open"]]
    assert calls["id"] == "claude-artifact" and calls["result"]["ways"] == ["answers.json", "comment"]
    unknown = [warning for warning in calls["warnings"] if "names the state" in warning]
    assert len(unknown) == (state == "ajar")


@pytest.mark.parametrize("host", ["claude-app", "local"])
def test_a_closed_deck_says_so_and_its_send_reaches_no_one(bundled, host):
    """SE#1675: a closed deck sends nothing, on every host, so obs-html offers the answers to copy."""
    calls = _bundle(bundled, files="ok", comment="ok",
                    deck={"title": "Retro", "decisions": [], "host": host, "state": "closed"})
    assert calls["notices"] == [["post", STATE_ENTRIES["closed"]]]
    assert (calls["id"], calls["name"], calls["result"]) == ("closed", None, None)
    assert calls["error"]["code"] == "closed" and "nobody listens" in calls["error"]["message"]
    assert (calls["order"], calls["comments"], calls["published"], calls["posted"]) == ([], [], [], [])


def test_the_comment_to_claude_goes_first_and_alone_then_answers_json(bundled):
    """The regression of 24 Nov: in the Claude app the answers were saved but the message to Claude did not
    go through. The comment, which wakes the session, is sent first and finished before the publish starts."""
    calls = _bundle(bundled, files="ok", comment="ok")
    assert calls["order"] == ["comment", "comment sent", "publish"]
    [comment] = calls["comments"]
    assert "- swipe: bless" in comment["text"] and json.loads(comment["text"].split("answers.json:\n", 1)[1]) == PAYLOAD


@pytest.mark.parametrize(("state", "reason"), [
    ("no_session", "No Claude session is listening to this page right now."),
    ("writers_only", "Only an editor of this page can send a message to Claude from it."),
    ("off", "This view does not offer messages to Claude."),
])
def test_where_the_shell_cannot_send_to_claude_no_comment_is_tried_and_the_reason_is_named(bundled, state, reason):
    calls = _bundle(bundled, files="ok", comment="ok", canSend=state)
    assert calls["order"] == ["publish"] and calls["comments"] == []
    assert calls["result"]["ways"] == ["answers.json"] and calls["result"]["failed"] == {"comment": state}
    assert _send_notices(calls) == [["post", partly_comment(reason)], ["reveal", "se-answers-partly"]]


def test_a_partial_send_without_a_notice_center_still_resolves(bundled):
    calls = _bundle(bundled, files="ok", comment="claude_unavailable", noNotices=True)
    assert calls["error"] is None and calls["result"]["ways"] == ["answers.json"]


def test_when_both_ways_fail_it_rejects_in_plain_words_and_the_codes_go_to_the_console(bundled):
    calls = _bundle(bundled, files="capability_disabled", comment="claude_unavailable")
    assert calls["result"] is None
    assert calls["error"]["code"] == "not_sent"
    assert calls["error"]["failed"] == {"answers.json": "capability_disabled", "comment": "claude_unavailable"}
    message = calls["error"]["message"]
    assert message == "nothing reached Claude; copy your answers and paste them into the chat"
    [warning] = _send_warnings(calls)
    assert warning.startswith("se-answers: ") and "capability_disabled" in warning and "claude_unavailable" in warning
    assert _send_notices(calls) == [["remove", "se-answers-partly"]]
    assert calls["elements"] == 0


def test_a_claude_runtime_that_appears_after_the_first_run_takes_the_answers(bundled):
    calls = _bundle(bundled, files="ok", comment="ok", late=True)
    assert calls["registered"]
    assert calls["result"]["ways"] == ["answers.json", "comment"]


def test_without_the_claude_runtime_send_rejects_so_the_text_to_copy_shows(bundled):
    calls = _bundle(bundled, files="ok", comment="ok", late=True, never=True)
    assert calls["registered"] and calls["result"] is None
    assert "sending is not available here" in calls["error"]["message"]


def _host(bundled: dict[str, dict], host: str, **where: object) -> dict:
    return _bundle(bundled, files="ok", comment="ok", deck={"title": "Retro", "decisions": [], "host": host}, **where)


@pytest.mark.spawns("contract: JavaScript answers runtime, one VM run exercises every host adapter")
@pytest.mark.parametrize(("host", "name"), [("copilot", "Copilot"), ("claude-code", "Claude Code")])
def test_a_standalone_local_send_names_its_host_and_offers_answers_to_copy(bundled, host, name):
    calls = _host(bundled, host, late=True, never=True)
    assert (calls["id"], calls["name"]) == (host, name)
    assert calls["result"] is None
    message = calls["error"]["message"]
    assert message.startswith("sending is not available here") and f"reached {name}." in message
    assert "Copy the answers" in message and "reached Claude." not in message
    assert (calls["posted"], calls["published"], calls["comments"], calls["warnings"]) == ([], [], [], [])


@pytest.mark.parametrize("host", ["copilot", "claude-code"])
def test_a_local_host_never_takes_the_claude_app_runtime(bundled, host):
    calls = _host(bundled, host)
    assert calls["result"] is None and calls["published"] == [] and calls["comments"] == []
    assert calls["posted"] == []


def test_the_claude_app_adapter_uses_only_its_runtime(bundled):
    calls = _host(bundled, "claude-app")
    assert calls["name"] == "Claude" and calls["result"]["ways"] == ["answers.json", "comment"]
    assert calls["order"] == ["comment", "comment sent", "publish"] and calls["posted"] == []
    unavailable = _host(bundled, "claude-app", late=True, never=True)
    assert unavailable["result"] is None and unavailable["posted"] == []


def test_a_local_deck_registers_no_sink_so_obs_html_takes_the_answers(bundled):
    calls = _host(bundled, "local")
    assert calls["registered"] is False and calls["application"] == [BUNDLE_ID, []]
    assert calls["warnings"] == [] and calls["posted"] == []


def test_a_host_without_an_adapter_registers_no_sink_and_says_so(bundled):
    calls = _host(bundled, "vscode")
    assert calls["registered"] is False
    [warning] = calls["warnings"]
    assert warning.startswith('se-answers: this deck names the host "vscode", which has no adapter here')
