#!/usr/bin/env -S uv run python
# se:template se/python-script 1.0.0
"""Build a researcher's report, the research-report template filled, into one deck as the retro's is.

Reader: the researcher (src/agents/researcher.md), whose one output this is, and whoever changes how
the report is laid out. The template, `templates/research-report.md` (TEMPLATE_NAME), owns what the
report holds; this script owns how its fields become a document, an obs vault and one HTML file.

  build --fields FILE --destination HTML [--host HOST]
      FILE holds the template's fields as one JSON object: `title`, `question`, `sources` (a list,
      one source each), `findings`, `recommendation` and `work_issue` (`None` where no work follows).
      The Go engine fills the template with them (scripts/template_door.py), refusing a missing or
      empty field by its name; the recommendation must be a note of the decision template, its
      headings one level down (`### Current situation`, `### The problem`, `### What others do`,
      then the `pugh` fence), refused otherwise, naming each finding.
      The vault (`vault`) is the manifest, whose cover is the title and DOCUMENT_TYPE, then one
      chapter per section in the template's order, the recommendation the one that asks for the
      person's bless (`obs: {bless: pending}`). scripts/deck.py builds it into HTML, the one file
      written, with the answers bundle for HOST (deck.py HOSTS; default, the host this runs under),
      quoted, as the retro deck is. Publish it as the decision skill says a deck is published.

Exit code 0: built; 1: the fields break the template or the build failed; 2: a usage error. The
build machine's home folder in the text is written as `~` and each ISO time of day as `22 Nov 20:16`,
as obs-html asks (scripts/retro_deck.py `homeless` and `times`).
"""

from __future__ import annotations

import argparse
import json
import logging
from pathlib import Path

import se_script

LOG = logging.getLogger(__name__)
sibling = se_script.loader(__file__)

TEMPLATE_NAME = "research-report"
#: The cover's second line, the kind of document the deck is.
DOCUMENT_TYPE = "Research report"
#: The chapters in the template's order, each a field and its heading; the recommendation asks.
CHAPTERS = (("question", "Question"), ("sources", "Sources"), ("findings", "Findings"),
            ("recommendation", "Recommendation"), ("work_issue", "Work issue"))
ASKS = "recommendation"


class ReportError(ValueError):
    """The report cannot be built: what is wrong and its remedy."""


def document(fields: dict) -> str:
    """The research-report document the Go engine fills from `fields`, after the recommendation is
    checked as a decision note; ReportError names every finding."""
    problems = sibling("retro_deck").decision_problems(decision(str(fields.get(ASKS) or "")))
    if problems:
        raise ReportError("the recommendation is no note of the decision template (templates/decision.md), "
                          "its headings one level down: " + "; ".join(problems))
    try:
        return sibling("template_door").fill(TEMPLATE_NAME, fields)
    except sibling("template_door").TemplateDoorError as error:
        raise ReportError(f"the report breaks the research-report template (templates/{TEMPLATE_NAME}.md): "
                          f"{error}") from None


def decision(recommendation: str) -> str:
    """The recommendation as a chapter note's body: its headings one level up."""
    return sibling("review").demoted(recommendation.strip(), -1)


def chapter(name: str, value: object) -> str:
    """A section's value as a chapter note's body."""
    if isinstance(value, list):
        return "\n".join(f"- {' '.join(str(item).split())}" for item in value)
    return sibling("review").demoted(str(value).strip(), -1)


def vault(fields: dict, folder: Path, home: str | None = None) -> None:
    """Write the report of `fields` into `folder` as obs notes: the manifest with the cover, then one
    note per chapter, the recommendation asking for the person's bless."""
    deck = sibling("retro_deck")
    folder.mkdir(parents=True, exist_ok=True)
    links = []
    for index, (name, heading) in enumerate(CHAPTERS, 1):
        note = f"chapter-{index:02d}"
        body = chapter(name, fields[name])
        body = deck.times(deck.homeless(body, str(Path.home()) if home is None else home))
        front = "---\nobs: {bless: pending}\n---\n" if name == ASKS else ""
        (folder / f"{note}.md").write_text(f"{front}# {heading}\n\n{body}\n", encoding="utf-8", newline="\n")
        links.append(f"- [[{note}|{deck._label(heading)}]]")
    manifest = ["---", f"title: {deck._yaml(' '.join(str(fields['title']).split()))}",
                f"document type: {deck._yaml(DOCUMENT_TYPE)}",
                "obsHtml: {layout: paged, pages: [{page: cover}]}", "---", "", *links, ""]
    (folder / "manifest.md").write_text("\n".join(manifest), encoding="utf-8", newline="\n")


def build(fields: dict, destination: Path, host: str | None = None) -> int:
    """Build the report of `fields` into `destination`, its one HTML file, as the retro deck is built
    (retro_deck.built_vault); deck.py build's exit code. ReportError where the fields break the
    template."""
    document(fields)

    def write(folder: Path) -> bool:
        vault(fields, folder)
        return True
    return sibling("retro_deck").built_vault(write, destination, host)


def make_parser() -> argparse.ArgumentParser:
    """The script's parser: the library's, with the build command."""
    parser = se_script.parser(prog="research_report.py", description=__doc__.split("\n\n")[0])
    commands = parser.add_subparsers(dest="command", required=True)
    building = commands.add_parser("build", help="fill the research-report template and build it "
                                                 "into one deck")
    building.add_argument("--fields", type=Path, required=True, help="the template's fields, one JSON object")
    building.add_argument("--destination", type=Path, required=True, help="the deck's one HTML file")
    building.add_argument("--host", help="the host the answers go back to (scripts/deck.py HOSTS)")
    return parser


def main(argv: list[str] | None = None) -> int:
    """Run the script on `argv`; its exit code."""
    options = make_parser().parse_args(argv)
    try:
        fields = json.loads(options.fields.read_text(encoding="utf-8"))
    except (OSError, json.JSONDecodeError) as error:
        print(f"research_report.py: cannot read the fields {options.fields}: {error}")
        return 2
    if not isinstance(fields, dict) or any(name not in fields for name, _ in CHAPTERS) or "title" not in fields:
        missing = [name for name in ("title", *(name for name, _ in CHAPTERS))
                   if not isinstance(fields, dict) or name not in fields]
        print(f"research_report.py: the fields lack {', '.join(missing)}: give every field of "
              f"templates/{TEMPLATE_NAME}.md")
        return 1
    try:
        code = build(fields, options.destination, options.host)
    except ReportError as error:
        print(f"research_report.py: {error}")
        return 1
    if code == 0:
        LOG.info("research_report: built %s", options.destination)
        print(f"built {options.destination}")
    return code


if __name__ == "__main__":
    raise SystemExit(se_script.run(main))
