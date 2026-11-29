"""The decision deck, the se binary's `se render deck` (components/render/deck), and its Claude-app answers
bundle (components/render/deck/deck_answers.js), built with the real obs.

The refusals, the warnings and the answers summary are the render component's Go tests', the bundle's ways
out tests/test_deck_answers.py's;
a built deck shows its open or closed state on each page; local decks open
offline and offer answers to copy, while one opens a real deck on a fake of the Claude app's runtime that appears late, at phone width,
for the drafts obs-html keeps over a reload (a comment with no verdict among them) and how obs's notice
center tells the reader what Send did: its passing line under the top band, the bundle's entry for a
partial send, and obs's entry with the answers to copy where nothing was sent.
Every deck the tests build with the real obs is built once per session, all at once (`decks`), and the
browser tests share one page per worker (`page`); `se render look` reads the worked example's build and
finds nothing in it.
"""

from __future__ import annotations

import functools
import json
import shutil
import subprocess
import sys
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

import pytest

import child_environment

ROOT = Path(__file__).resolve().parents[1]
SCRIPTS = ROOT / "scripts"
sys.path.insert(0, str(SCRIPTS))
import templates  # noqa: E402

NOTE = ("---\nobs: {bless: pending}\n---\n# %s\n\n## Current situation\n\nToday %s is set in a settings file.\n"
        "\n## The problem\n\nIt is chosen by hand.\n\n## What others do\n\nOthers pick it by a rule.\n")


def _folder(tmp_path: Path, notes: dict[str, str], manifest: str | None = None) -> Path:
    folder = tmp_path / "decisions"
    folder.mkdir(parents=True)
    (folder / "manifest.md").write_text(manifest or "---\ntitle: Decisions\n---\n\n" + "".join(
        f"- [[{name}|{name.title()}]]\n" for name in notes), encoding="utf-8")
    for name, text in notes.items():
        (folder / f"{name}.md").write_text(text, encoding="utf-8")
    return folder


RECORD = "# %s\n\nThis was decided without the person.\n"
PUGH = ("\n```pugh\ncriteria:\n  - {key: cost, label: Cost, weight: 1, better: higher, kind: judged}\n"
        "datum: {prefer: [b]}\ncandidates:\n"
        "  - {key: a, label: A, what: One way., marks: {cost: 1}, wins: Cheap., losses: New.}\n"
        "  - {key: b, label: B, what: The other., marks: {cost: 0}, wins: Known., losses: Dear.}\n```\n")


EXAMPLE = ROOT / "src" / "skills" / "decision" / "references" / "decision-deck.md"
# The decision skill's worked example: a deck of two independent pages, by the manifest the skill shows.
EXAMPLES = (EXAMPLE, EXAMPLE.with_name("deck-state.md"))
EXAMPLE_MANIFEST = ("---\ntitle: Decisions\n---\n\n- [[decision-deck|How decisions reach the person]]\n"
                    "- [[deck-state|Whether a deck still listens]]\n")
SHORT = PUGH.replace("label: B,", "label: B, short: Short,")
SCREENS = "- [[pick|Pick]]\n- [[done|Done]]\n"
PROFILES = {
    "no-profile": "---\ntitle: Decisions\n---\n\n",
    "block-profile": "---\ntitle: Decisions\nobsHtml:\n  heading: compact\n---\n\n",
    "flow-profile": "---\nobsHtml: {heading: compact}\n---\n\n",
}
# Every deck a test builds with the real obs: its notes and, where it sets one, its manifest.
DECKS = {
    "only-records": ({"done": RECORD % "Done", "tasks": RECORD % "Tasks"}, None),
    "decision-without-bless": ({"one": NOTE % ("One", "one") + PUGH, "silent": RECORD % "Silent" + PUGH}, None),
    # A record chapter beside the decision: obs alone would open such a deck paged.
    **{f"screens-{profile}": ({"pick": NOTE % ("Pick", "a pick") + SHORT, "done": RECORD % "Done"},
                              manifest + SCREENS) for profile, manifest in PROFILES.items()},
    "scrolling": ({"one": NOTE % ("One", "one") + PUGH, "done": RECORD % "Done"},
                  "---\nobsHtml:\n  layout: scrolling\n---\n\n- [[one|One]]\n- [[done|Done]]\n"),
    "send": ({"cache": NOTE % ("Cache", "a cache") + PUGH, "queue": NOTE % ("Queue", "a queue") + PUGH}, None),
    "no-situation": ({"bare": NOTE.replace("## Current situation\n\n", "") % ("Bare", "a bare") + PUGH}, None),
    "no-problem": ({"bare": NOTE.replace("\n## The problem\n\n", "\n") % ("Bare", "a bare") + PUGH}, None),
    "no-others": ({"bare": NOTE.replace("\n## What others do\n\n", "\n") % ("Bare", "a bare") + PUGH}, None),
    "after-the-fence": ({"late": (NOTE % ("Late", "a late")).split("\n## Current")[0] + PUGH
                         + "\n## Current situation\n\nToday.\n\n## The problem\n\nIt hurts.\n"
                         + "\n## What others do\n\nThey rule it.\n"}, None),
    "worked-example": ({note.stem: note.read_text(encoding="utf-8") for note in EXAMPLES}, EXAMPLE_MANIFEST),
    # Option A names B by its short name; B names itself, and the word "a", A's one-letter key, is no name.
    "cross-named": ({"cross": NOTE % ("Cross", "a cross") + SHORT.replace(
        "what: One way., marks: {cost: 1}, wins: Cheap.,",
        "what: 'One way, not the short one.', marks: {cost: {mark: 1, because: less}}, wins: Cheap., success: Built.,"
    ).replace("wins: Known.,", "wins: Known as a short way., success: Kept.,")}, None),
    # Option A names neither its success nor the reason for its mark; B, the datum, needs no reasons.
    "unargued": ({"bare": NOTE % ("Bare", "a bare") + PUGH.replace("wins: Known.,", "wins: Known., success: Kept.,")},
                 None),
}


def _deck(se: Path, folder: Path, destination: Path, *extra: str, host: str = "claude-app") -> subprocess.CompletedProcess:
    """`se render deck build` of `folder`, the Claude app's deck unless `host` names another, whatever host runs
    the tests: the browser tests drive its runtime."""
    return subprocess.run([str(se), "render", "deck", "build", str(folder), "--destination", str(destination),
                           "--host", host, "--se", str(ROOT), *extra], capture_output=True, text=True,
                          env=child_environment.environment())


def document_path(destination: Path) -> Path:
    """Where the build writes the obs Document a deck was built from: `<deck>.document.json`."""
    return destination.with_suffix(".document.json")


@pytest.fixture(scope="session")
def decks(tmp_path_factory, obs, se_binary) -> dict[str, tuple[subprocess.CompletedProcess, Path]]:
    """Each of DECKS built once with `se render deck build`, all at once: its build and its destination."""
    def built(name: str) -> tuple[subprocess.CompletedProcess, Path]:
        directory = directories[name]
        notes, manifest = DECKS[name]
        destination = directory / "deck.html"
        return _deck(se_binary, _folder(directory, notes, manifest), destination), destination

    directories = {name: tmp_path_factory.mktemp(name) for name in DECKS}  # mktemp is not thread-safe.
    with ThreadPoolExecutor(len(DECKS)) as pool:
        return dict(zip(DECKS, pool.map(built, DECKS)))


def test_build_takes_record_chapters_beside_the_decisions(decks):
    # screens-no-profile builds its record chapter, done, beside the decision it builds, pick.
    result, destination = decks["screens-no-profile"]
    assert result.returncode == 0, result.stderr
    assert destination.exists()


@pytest.mark.parametrize(("name", "refusal"), [
    ("only-records", "no chapter asks for a bless"),
    ("decision-without-bless", "decision(s) silent ask for no bless"),
], ids=["only-records", "decision-without-bless"])
def test_build_refuses_a_deck_that_asks_nothing_or_a_silent_decision(decks, name, refusal):
    result, destination = decks[name]
    assert result.returncode == 1, result.stderr
    assert refusal in result.stderr and "`obs: {bless: pending}`" in result.stderr
    assert not destination.exists()


@pytest.mark.parametrize("name", ["no-situation", "no-problem", "no-others", "after-the-fence"])
def test_build_refuses_a_decision_that_does_not_explain_the_problem_before_its_options(decks, name):
    result, destination = decks[name]
    assert result.returncode == 1, result.stderr
    note = "late" if name == "after-the-fence" else "bare"
    assert f"decision(s) {note} do not explain" in result.stderr
    assert "`## Current situation`, `## The problem` and `## What others do` before the `pugh` fence" in result.stderr
    assert not destination.exists()


def test_the_skill_shows_the_worked_examples_manifest_of_two_independent_pages(decks):
    """SE#1675, requirement 4: the worked example is a deck with two independent pages, one note each."""
    skill = (ROOT / "src" / "skills" / "decision" / "SKILL.md").read_text(encoding="utf-8")
    assert f"```markdown\n{EXAMPLE_MANIFEST}```" in skill
    assert set(_requests(decks["worked-example"][1])) == {note.stem for note in EXAMPLES}


def test_the_worked_example_builds_without_a_warning(decks):
    result, destination = decks["worked-example"]
    assert result.returncode == 0, result.stderr
    assert destination.exists()
    assert "warning" not in result.stderr


@pytest.mark.spawns("contract: browser, the se binary's render look renders a clean built deck in Chromium "
                    "through chromedp and finds nothing")
def test_a_clean_built_deck_has_no_findings_and_writes_nothing(decks, se_binary):
    built, deck_page = decks["worked-example"]
    assert built.returncode == 0, built.stderr
    before = sorted(path.name for path in deck_page.parent.iterdir())
    result = subprocess.run([str(se_binary), "render", "look", str(deck_page), "--capabilities",
                             "artifact,comments,downloads"], capture_output=True, text=True)
    if result.stdout.startswith("look: skipped"):
        pytest.skip(result.stdout.strip())
    assert (result.returncode, result.stdout) == (0, "look: no findings in deck.html, 2 chapter(s) at phone-light, "
                                                     "phone-dark, desktop-light, desktop-dark\n"), result.stderr
    assert sorted(path.name for path in deck_page.parent.iterdir()) == before


def test_build_warns_of_an_option_without_success_or_a_mark_without_its_reason(decks):
    result, destination = decks["unargued"]
    assert result.returncode == 0, result.stderr
    assert destination.exists()
    assert result.stderr.splitlines() == [
        "deck: warning: bare, option A: no `success`, its success criterion",
        "deck: warning: bare, option A: the mark on `cost` has no `because`, its reason",
    ]


PAGE = """
const {chromium} = require("playwright");
const readline = require("readline");
const actions = {
    // A deck opened at its pick chapter: its layout and the pugh figure's option rows.
    look: async (page, {path}) => {
        await page.setViewportSize({width: 1200, height: 900});
        await page.goto(`file://${path}#pick`);
        await page.waitForSelector('.figure-pugh-ready [data-pugh-part="options"]');
        return {layout: await page.evaluate(() => document.documentElement.dataset.layout),
                options: await page.locator('.figure-pugh-ready [data-pugh-option] summary').allInnerTexts()};
    },
    // A deck's chapters as obs-html opened them (no home page, no records): each slug and its bless
    // request's version.
    chapters: async (page, {path}) => {
        await page.goto(`file://${path}`);
        await page.waitForFunction(() => document.documentElement.dataset.artifactStatus === "ready");
        return await page.evaluate(() => JSON.parse(document.querySelector("[data-artifact-data]").textContent)
            .notes.filter(note => obsArtifact.isDocument(note) && note.slug !== "home")
            .map(note => [note.slug, note.bless?.version ?? null]));
    },
    // A deck's state on each of its chapters: the notice center's state entry and its icon in the top
    // band, and the chapter's pill, which reads "recorded" where the deck carries the chapter's answer.
    state: async (page, {path, chapters}) => {
        await page.setViewportSize({width: 390, height: 844});
        await page.goto(`file://${path}`);
        await page.waitForFunction(() => document.documentElement.dataset.artifactStatus === "ready");
        const shown = {};
        for (const chapter of chapters) {
            await page.evaluate(slug => obsArtifact.activateChapter(slug), chapter);
            const item = page.locator('[data-notice="se-deck-state"]');
            const severity = await item.getAttribute("data-notice-severity");
            shown[chapter] = {severity, title: await item.locator("[data-notice-title]").innerText(),
                              icon: await page.locator(`[data-top-band] [data-notice-icon="${severity}"]`).isVisible(),
                              pill: await page.locator("[data-bless-pill]:visible").innerText()};
        }
        return shown;
    },
    local: async (page, {uri}) => {
        const context = await page.context().browser().newContext({offline: true});
        try {
            const tab = await context.newPage(), requests = [];
            tab.on("request", request => {
                if (/^https?:/.test(request.url())) requests.push(request.url());
            });
            await tab.goto(`${uri}#pick`);
            await tab.waitForFunction(() => document.documentElement.dataset.artifactStatus === "ready");
            await tab.locator('[data-bless-key="bless"]:visible').click();
            await tab.locator("[data-bless-send]").click();
            const answers = tab.locator('[data-notice="answers"]');
            await answers.waitFor();
            return {text: await answers.innerText(), requests,
                    verdicts: await tab.evaluate(() => obsBless.verdicts())};
        } finally {
            await context.close();
        }
    },
    // A deck opened in a fresh tab of its own, where the Claude app's runtime is a fake that appears
    // only after the page loaded (`claude` is set on load): `files` and `comment` are what
    // artifact.publish and comments.sendToClaude do, ok or a rejection code. The page's own title
    // reads "Fallback", so a comment that names the deck's title took it from the deck.
    claude: async (page, {path, files, comment}) => {
        const context = await page.context().browser().newContext({viewport: {width: 390, height: 844}});
        try {
            const tab = await context.newPage();
            const warnings = [], obsWarnings = [];
            tab.on("console", message => {
                if (message.text().startsWith("se-answers:")) warnings.push(message.text());
                if (message.text().startsWith("obsHtml.answers: ")) obsWarnings.push(message.text());
            });
            await tab.addInitScript(({files, comment}) => {
                Object.defineProperty(Document.prototype, "title", {get: () => "Fallback", configurable: true});
                const refusal = code => Object.assign(new Error(code), {code});
                globalThis.seCalls = {published: [], comments: []};
                addEventListener("load", () => { globalThis.claude = {use: async name => (name === "artifact" ? {
                    publish: async written => { if (files !== "ok") throw refusal(files); seCalls.published.push(written); return {version: "v2"}; },
                } : name === "comments" ? {
                    anchorFor: async () => ({kind: "element"}),
                    sendToClaude: async target => { if (comment !== "ok") throw refusal(comment); seCalls.comments.push(target); return {threadId: "t1"}; },
                } : null)}; });
            }, {files, comment});
            await tab.goto(`file://${path}#cache`);
            await tab.waitForFunction(() => document.documentElement.dataset.artifactStatus === "ready");
            await tab.locator('[data-bless-key="decline"]:visible').click();
            await tab.locator("[data-bless-comment]").fill("Too slow.");
            await tab.locator("[data-bless-comment]").press("Enter");
            // A comment with no verdict, through obs-html's Comment key.
            await tab.evaluate(() => obsArtifact.activateChapter("queue"));
            await tab.locator("[data-bless-comment-key]:visible").click();
            await tab.locator("[data-bless-comment]").fill("Later.");
            await tab.locator("[data-bless-comment]").press("Escape");
            // Reload: obs-html brings every chapter's draft back by itself (se's bundle restores none).
            await tab.reload();
            await tab.waitForFunction(() => document.documentElement.dataset.artifactStatus === "ready");
            await tab.evaluate(() => obsArtifact.activateChapter("cache"));
            await tab.waitForFunction(() => obsBless.verdicts().cache?.comment === "Too slow." &&
                obsBless.verdicts().queue?.comment === "Later.", null, {timeout: 10000});
            const restored = await tab.evaluate(() => obsBless.verdicts());
            const after = () => document.querySelector("[data-bless-send]").nextElementSibling?.outerHTML ?? null;
            const beforeSend = await tab.evaluate(after);
            await tab.locator("[data-bless-send]").click();
            // Read while the passing line shows (it fades after seconds), or once obs's error entry is there.
            await tab.waitForFunction(() => document.querySelector("[data-brief-notice]:not([hidden])") ||
                document.querySelector('[data-notice="answers"]'), null, {timeout: 10000});
            const shown = await tab.evaluate(after => {
                const line = document.querySelector("[data-brief-notice]:not([hidden])");
                const box = line?.getBoundingClientRect(), band = document.querySelector("[data-top-band]").getBoundingClientRect();
                const entry = id => {
                    const item = document.querySelector(`[data-notice="${id}"]`);
                    return item && {severity: item.dataset.noticeSeverity, text: item.textContent};
                };
                return {line: line && {text: line.textContent, under: box.top >= band.bottom - 0.5,
                                       inside: box.left >= 0 && box.right <= innerWidth},
                        afterSend: eval(after)(), sideways: document.documentElement.scrollWidth > innerWidth,
                        seNotice: document.querySelector("[data-se-answers-notice]") !== null,
                        partly: entry("se-answers-partly"), answers: entry("answers"), send: entry("bless-send")};
            }, after.toString());
            return {restored, warnings, obsWarnings, beforeSend, shown, pill: await tab.locator("[data-bless-pill]").innerText(),
                    calls: await tab.evaluate(() => seCalls)};
        } finally {
            await context.close();
        }
    },
};
(async () => {
    const browser = await chromium.launch();
    try {
        const page = await browser.newPage();
        for await (const line of readline.createInterface({input: process.stdin})) {
            const request = JSON.parse(line);
            let reply;
            try {
                reply = {result: await actions[request.action](page, request)};
            } catch (error) {
                reply = {error: String((error && error.stack) || error)};
            }
            console.log(JSON.stringify(reply));
        }
    } finally {
        await browser.close();
    }
})();
"""


@functools.cache
def _playwright() -> bool:
    """Whether node has Playwright: probed once per worker, on the first browser test."""
    return shutil.which("node") is not None and not subprocess.run(
        ["node", "-e", "require('playwright')"], capture_output=True).returncode


@pytest.fixture(scope="session")
def page():
    """One browser page for the worker's session: `page(action, **request)` runs one of PAGE's actions."""
    if not _playwright():
        pytest.skip("node with playwright is not installed")
    browser = subprocess.Popen(["node", "-e", PAGE], stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                               stderr=subprocess.DEVNULL, text=True)
    reader = ThreadPoolExecutor(1)

    def run(action: str, **request: object) -> object:
        browser.stdin.write(json.dumps({"action": action, **request}) + "\n")
        browser.stdin.flush()
        line = reader.submit(browser.stdout.readline).result(timeout=60)
        assert line, f"the browser exited with {browser.poll()}"
        reply = json.loads(line)
        assert "error" not in reply, reply["error"]
        return reply["result"]

    try:
        yield run
    finally:
        browser.stdin.close()
        try:
            browser.wait(timeout=30)
        finally:
            browser.kill()
            reader.shutdown(wait=False)


def test_build_warns_of_an_option_that_names_another(decks):
    result, destination = decks["cross-named"]
    assert result.returncode == 0, result.stderr
    assert destination.exists()
    assert result.stderr.splitlines() == [
        "deck: warning: cross, option A: it names option B (`Short`); an option says only what it is, the matrix "
        "compares them",
    ]


@pytest.mark.parametrize("profile", PROFILES)
def test_a_built_deck_opens_in_screens_and_names_options_by_letter_and_short_name(decks, page, profile):
    result, destination = decks[f"screens-{profile}"]
    assert result.returncode == 0, result.stderr
    shown = page("look", path=str(destination))
    assert shown["layout"] == "screens"
    assert any(option.startswith("B · Short") for option in shown["options"]), shown["options"]


def test_a_layout_the_notes_set_is_kept(decks):
    result, destination = decks["scrolling"]
    assert result.returncode == 0, result.stderr
    assert 'data-layout="scrolling"' in destination.read_text(encoding="utf-8")


PAYLOAD = {"verdicts": [
    {"chapter": "record", "version": "0" * 64, "verdict": "pick", "comment": "C needs no second place.",
     "pick": {"figure": "record--figure-1", "option": "C"},
     "figures": {"record--figure-1": {"weights": {"places": 1}, "marks": {"B": {"places": -1}},
                                      "rulings": {"A": {"ruling": "could", "tripwire": "a second place"}},
                                      "winner": "B"}}},
    {"chapter": "swipe", "version": "1" * 64, "verdict": "bless"},
    # obs 2.1: a Bless may carry a comment, and a comment may stand with no verdict.
    {"chapter": "keep", "version": "2" * 64, "verdict": "bless", "comment": "Fine as it is."},
    {"chapter": "later", "version": "3" * 64, "comment": "Only a thought."}]}


def _chapters(chapters: list[dict]) -> list[dict]:
    """The chapters of a Document and their children, in order."""
    return [item for chapter in chapters for item in [chapter, *_chapters(chapter.get("children", []))]]


def _requests(artifact: Path) -> dict[str, dict]:
    """The bless request of each asking chapter in a built deck, from the Document `se render deck build` wrote beside it."""
    document = json.loads(document_path(artifact).read_text(encoding="utf-8"))
    return {chapter["id"]: chapter["bless"] for chapter in _chapters(document["chapters"]) if chapter.get("bless")}


@pytest.mark.distinct("asserts the document's place and its chapters")
def test_build_writes_the_document_beside_the_deck_and_it_matches_the_built_chapters(decks, page):
    built, artifact = decks["send"]
    assert built.returncode == 0, built.stderr
    written = document_path(artifact)
    assert written == artifact.parent / "deck.document.json"
    assert f"its Document {written}" in built.stdout
    document = json.loads(written.read_text(encoding="utf-8"))
    assert document["manifest"]["title"] == "Decisions"
    # The send deck's document turns the passing line on.
    assert document["projectConfig"]["settings"]["artifact"]["reading"]["briefNoticeMilliseconds"] == 4000
    expected = [[chapter["id"], chapter.get("bless", {}).get("version")] for chapter in _chapters(document["chapters"])]
    assert [slug for slug, _ in expected] == ["cache", "queue"]
    assert all(version for _, version in expected)
    # The built deck's chapters as obs-html opens them, against the Document.
    assert page("chapters", path=str(artifact)) == expected


@pytest.mark.distinct("asserts a refused build writes no document")
def test_a_refused_deck_leaves_no_document(decks):
    result, destination = decks["only-records"]
    assert result.returncode == 1, result.stderr
    assert not document_path(destination).exists()


@pytest.mark.spawns("contract: obs, obs-document builds the record `se render deck answers --record` writes "
                    "from answers in the obs 2.1 shape")
def test_answers_in_the_obs_2_1_shape_print_and_record_through_deck_answers(decks, tmp_path, se_binary):
    # A Bless with a comment and a comment with no verdict, at the built deck's own chapter versions.
    built, artifact = decks["send"]
    assert built.returncode == 0, built.stderr
    version = {slug: request["version"] for slug, request in _requests(artifact).items()}
    answers = tmp_path / "answers.json"
    answers.write_text(json.dumps({"verdicts": [
        {"chapter": "cache", "version": version["cache"], "verdict": "bless", "comment": "Fine as it is."},
        {"chapter": "queue", "version": version["queue"], "comment": "Only a thought."}]}), encoding="utf-8")
    record = tmp_path / "record.html"
    shown = subprocess.run([str(se_binary), "render", "deck", "answers", str(answers), "--record",
                            str(artifact.parent / "decisions"), "--destination", str(record), "--se", str(ROOT)],
                           capture_output=True, text=True, env=child_environment.environment())
    assert shown.returncode == 0, shown.stderr
    assert shown.stdout.splitlines()[:4] == ["cache: bless", "  comment: Fine as it is.", "queue: comment",
                                             "  comment: Only a thought."]
    recorded = _requests(record)
    assert recorded["cache"]["answer"]["comment"] == "Fine as it is."
    assert "answer" not in recorded["queue"] and recorded["queue"]["comment"]["comment"] == "Only a thought."


@pytest.mark.parametrize("files, comment", [("ok", "ok"), ("ok", "claude_unavailable"), ("capability_disabled", "ok"),
                                           ("capability_disabled", "claude_unavailable")])
def test_a_deck_keeps_the_draft_over_a_reload_and_sends_through_a_late_claude(decks, page, files, comment):
    built, artifact = decks["send"]
    assert built.returncode == 0, built.stderr
    result = page("claude", path=str(artifact), files=files, comment=comment)
    # The bundle read the deck's data; a partial or failed send warns of its own.
    assert not [warning for warning in result["warnings"] if "readable deck data" in warning]
    assert result["restored"] == {"cache": {"verdict": "decline", "comment": "Too slow."}, "queue": {"comment": "Later."}}
    shown = result["shown"]
    # The bundle draws nothing on the page: nothing after Send, before or after it, and no page scrolls sideways.
    assert (shown["afterSend"], shown["seNotice"], shown["sideways"]) == (result["beforeSend"], False, False)
    if "ok" in (files, comment):
        assert shown["line"] == {"text": "Sent to Claude.", "under": True, "inside": True}
        assert "sent" in result["pill"].lower()
        if (files, comment) == ("ok", "ok"):
            assert shown["partly"] is None
        else:
            assert shown["partly"]["severity"] == "warning"
            assert "answers.json" not in shown["partly"]["text"]
    else:
        assert shown["line"] is None and shown["partly"] is None
        version = {slug: request["version"] for slug, request in _requests(artifact).items()}
        assert "They did not reach Claude. Copy the answers and give them to Claude." in shown["answers"]["text"]
        assert shown["send"]["severity"] == "error"
        assert ("1 verdict and 2 comments were not sent. Your verdicts and comments are kept in the deck; send again."
                in shown["send"]["text"])
        for text in (shown["answers"]["text"], shown["send"]["text"]):
            assert not [word for word in ("claude-artifact", "obsHtml", "sink", "paste them into the chat") if word in text]
        # The add-on's own message reaches the console, in obs's one warning.
        [warning] = result["obsWarnings"]
        assert warning.startswith("obsHtml.answers: registered sink claude-artifact: send failed (nothing reached "
                                  "Claude; copy your answers and paste them into the chat)")
        assert json.dumps({"chapter": "cache", "version": version["cache"], "verdict": "decline",
                           "comment": "Too slow."}, indent=2).splitlines()[1] in shown["answers"]["text"]
        assert "sent" not in result["pill"].lower()
    if "ok" in (files, comment):
        assert result["obsWarnings"] == []
    if comment == "ok":
        [sent] = result["calls"]["comments"]
        assert sent["text"].splitlines()[0] == 'Answers from the decision deck "Decisions" (se-answers):'
        assert {"- cache: decline: Too slow.", "- queue: comment: Later."} <= set(sent["text"].splitlines())


@pytest.mark.spawns("contract: browser, standalone decks offer host-named answers to copy while offline")
@pytest.mark.parametrize(("host", "name"), [("copilot", "Copilot"), ("claude-code", "Claude Code")])
def test_a_built_local_deck_offers_answers_to_copy_without_a_server(page, tmp_path, obs, se_binary, host, name):
    folder = _folder(tmp_path, {"pick": NOTE % ("Pick", "a pick") + PUGH})
    destination = tmp_path / "deck.html"
    built = _deck(se_binary, folder, destination, host=host)
    assert built.returncode == 0, built.stderr
    result = page("local", uri=destination.as_uri())
    assert f"They did not reach {name}." in result["text"]
    assert "Copy the answers" in result["text"] and '"chapter": "pick"' in result["text"]
    assert result["verdicts"]["pick"]["verdict"] == "bless" and result["requests"] == []
    assert not (tmp_path / "answers.json").exists()


# The notice-center entry of each state the answers bundle posts at load (components/render/deck/deck_answers.js).
STATE_ENTRIES = {
    "open": {"id": "se-deck-state", "severity": "information", "title": "Open: your answers reach Claude",
             "details": ["Someone listens for this deck's answers: Send hands them to Claude."]},
    "closed": {"id": "se-deck-state", "severity": "warning", "title": "Closed: answers here reach no one",
               "details": ["This deck is decided, and its pages show the answers recorded. Nobody listens for "
                           "answers given here any more: give new ones in the chat."]},
}


@pytest.fixture(scope="module")
def stated(tmp_path_factory, obs, se_binary) -> dict[str, Path]:
    """The send deck built open, then closed with an answer to its first chapter: each deck's HTML file."""
    directory = tmp_path_factory.mktemp("stated")
    notes, manifest = DECKS["send"]
    folder = _folder(directory, notes, manifest)
    built = {"open": directory / "open.html", "closed": directory / "closed.html"}
    opened = _deck(se_binary, folder, built["open"])
    assert opened.returncode == 0, opened.stderr
    version = {slug: request["version"] for slug, request in _requests(built["open"]).items()}
    answers = directory / "answers.json"
    answers.write_text(json.dumps({"verdicts": [{"chapter": "cache", "version": version["cache"],
                                                 "verdict": "bless"}]}), encoding="utf-8")
    closed = _deck(se_binary, folder, built["closed"], "--answers", str(answers))
    assert closed.returncode == 0, closed.stderr
    return built


@pytest.mark.spawns("contract: browser, a deck shows its state on every page")
def test_an_open_and_a_closed_deck_show_their_state_on_each_page(stated, page):
    """SE#1675, the acceptance: a test builds an open and a closed deck and finds the state on each page."""
    for state, severity in (("open", "information"), ("closed", "warning")):
        data = stated[state].read_text(encoding="utf-8").split("globalThis.seDeck = Object.freeze(", 1)[1]
        assert json.loads(data.split(");\n", 1)[0])["state"] == state
        shown = page("state", path=str(stated[state]), chapters=["cache", "queue"])
        for chapter, seen in shown.items():
            assert (seen["severity"], seen["title"], seen["icon"]) == (
                severity, STATE_ENTRIES[state]["title"], True), (state, chapter)
        recorded = {chapter: "recorded" in seen["pill"].lower() for chapter, seen in shown.items()}
        assert recorded == {"cache": state == "closed", "queue": False}, shown


@pytest.mark.parametrize("text, problems", [
    (PUGH, []),
    *((note.read_text(encoding="utf-8"), []) for note in EXAMPLES),
    ("No fence here.\n", ["no `pugh` fence: write the options as obs's ```pugh fence"]),
    (PUGH.replace("criteria:\n  - {key: cost, label: Cost, weight: 1, better: higher, kind: judged}\n", ""),
     ["the `pugh` fence has no `criteria:`; write its criteria, as the decision skill's fence says"]),
    (PUGH.split("  - {key: b")[0] + "```\n", ["the `pugh` fence's `candidates` lists 1; write at least 2"]),
    ("```pugh\ncriteria: [{key: c, weight: 1}]\ncandidates: [{key: a, marks: {c: 1}}, {key: b}]\n```\n", []),
    ("```pugh\ncriteria:\n- {key: c}\ncandidates: []\n```\n", ["the `pugh` fence's `candidates` lists 0; write at least 2"]),
], ids=["fence", "worked-example", "worked-example-state", "no-fence", "no-criteria", "one-option", "flow-lists", "empty-flow"])
def test_pugh_problems_asks_criteria_and_two_options_of_the_fence(text, problems):
    """The pugh block template's check (templates/pugh.md): obs checks everything else at the build."""
    assert templates.pugh_problems(text) == problems
