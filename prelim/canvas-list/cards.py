"""Writes every card of the method page of the canvas (board-export/method.md at 7ed54e215) into SE, word for word.

Run it at the top of a checkout of SE: python3 <here>/cards.py
A card with steps comes with those steps; one with none is found by se help only. A card in OTHERS is not written, and says why.
"""
import json
import pathlib
import re
import subprocess

SOURCE = "7ed54e215:board-export/method.md"
SHEETS = "7ed54e215:board-export/work.md"
# What the sheet of each chapter says of the origin of its steps.
ORIGINS = {
    1: "Steps follow quack v2's state machine (`quackitect@origin/v2:product/spec/ledger/se/machine-systematic.canvas`, \"M1 Frame\"), reordered. Prior art details: branch `concept-research` of SE, `prior-art-ch1.md`.",
    2: "Steps from quack v3's gate M2 \"inputs\" (`rigor_matrix/rows/M2_*`), with a kickoff.",
    3: "Steps after quack v3's gate M3 \"requirements\" (`rigor_matrix/rows/M3_*`), with an applicability matrix first.",
    4: "Steps after quack v3's gate M4 \"candidates\" (`rigor_matrix/rows/M4_*`), with merges.",
    5: "Steps after quack v3's gate M5 \"architecture\" (`rigor_matrix/rows/M5_*`), with merges and two moves.",
    6: "Steps after CR-19 (`changes/CR-19.md`), the flow direction (`ch8/flow-direction.md`) and the Last Planner System (Ballard and Howell).",
    7: "Steps after the flow direction (`ch8/flow-direction.md`), the implementation and integration processes of ISO/IEC/IEEE 15288 (6.4.7, 6.4.8) and the \"not rocket science\" rule.",
}
NOTES = pathlib.Path("se/process/guidance/methods")
HELP = pathlib.Path("se/process/cards")
WIRES = pathlib.Path("se/process/chapters/cards.cue")
KICKOFFS = [f"{n}.0" for n in range(1, 8)]
GATES = [f"gate-{n}" for n in range(1, 8)]

# The head of the card, the name of the note, the steps, and how the steps follow from the page.
CARDS = [
    ("Every chapter starts with a kickoff", "kickoff", KICKOFFS, "its head"),
    ("Each chapter answers its own question", "each chapter answers its own question", KICKOFFS, "every chapter"),
    ("One point of truth", "one point of truth", KICKOFFS, "every chapter"),
    ("No forward assertions, no history", "no forward assertions", KICKOFFS, "every chapter"),
    ("Traces point to what is consumed", "traces point to what is consumed", KICKOFFS, "every chapter"),
    ("Words and IDs", "words and ids", KICKOFFS, "every chapter"),
    ("Rules pull their weight", "rules pull their weight", KICKOFFS, "every chapter; its own words name requirements and the register"),
    ("Cynefin", "cynefin", KICKOFFS, "Use"),
    ("Prior art before solutions", "prior art before solutions", ["1.4"], "its words"),
    ("Existing solutions are alternatives", "existing solutions are alternatives", ["1.4"], "its words"),
    ("Old systems are input, not answers", "old systems are input", ["1.4"], "its words"),
    ("Function analysis and ideality", "function analysis and ideality", ["1.1", "1.2"], "Use"),
    ("RCA on an A3", "rca on an a3", ["1.2"], "Use"),
    ("Kano", "kano", ["1.5"], "Use"),
    ("FMEA", "fmea", ["1.6", "3.1"], "Use"),
    ("RAID register", "raid register", ["1.6", "3.4"], "its words"),
    ("Story shape", "story shape", ["2.1"], "its words"),
    ("Use case shape", "use case shape", ["2.3"], "its words"),
    ("Applicability matrix", "applicability matrix", ["3.1"], "its words"),
    ("ISO/IEC 25010:2023 qualities", "iso 25010 qualities", ["3.1", "3.3"], "its words"),
    ("Requirement record", "requirement record", ["3.2", "3.3"], "its words"),
    ("Requirement template", "requirement template", ["3.2", "3.3"], "its words"),
    ("Interface requirements", "interface requirements", ["2.2", "3.2"], "its words"),
    ("Detail before adding", "detail before adding", [*KICKOFFS, "3.2", "3.3"], "every chapter; its words name requirements"),
    ("A measure needs a case", "a measure needs a case", [*KICKOFFS, "1.5", "3.2", "3.3"], "every chapter; its words name measures and requirements"),
    ("Requirements pyramid", "requirements pyramid", ["3.2"], "Use"),
    ("IEEE 29148 checklist", "ieee 29148 checklist", ["3.2", "3.5"], "Use"),
    ("Prioritization: PICK, Wiegers", "prioritization", ["3.2", "1.6", "3.4"], "Use; decisions of the register"),
    ("Quality-attribute scenario", "quality-attribute scenario", ["3.3"], "Use"),
    ("Utility tree", "utility tree", ["3.3", "4.1"], "Use"),
    ("Planguage", "planguage", ["3.3"], "Use"),
    ("Timing budgets", "timing budgets", ["3.3"], "the sheet of chapter 3 names it"),
    ("Architecture content spine", "architecture content spine", ["4.0"], "Use, a whole chapter"),
    ("FRAME", "frame", ["4.0"], "Use, a whole chapter"),
    ("Function tree, element tree", "function tree and element tree", ["4.0"], "Use, a whole chapter"),
    ("Morphological analysis", "morphological analysis", ["4.0"], "Use, a whole chapter"),
    ("Decision model", "decision model", ["4.0", "5.0"], "Use, two whole chapters"),
    ("DSM and DMM", "dsm and dmm", ["4.0", "7.0"], "Use, whole chapters; chapter 8 is not in SE"),
    ("Governance rules", "governance rules", ["4.0"], "Use, a whole chapter"),
    ("Views and arc42", "views and arc42", ["4.0"], "Use, a whole chapter; chapter 9 is not in SE"),
    ("Function structure", "function structure", ["4.1", "4.4", "5.5"], "Use"),
    ("Clustering a structure", "clustering a structure", ["4.1"], "Use"),
    ("Scoring a structure", "scoring a structure", ["4.1", "5.5"], "Use"),
    ("Template: decision criterion", "decision criterion", ["4.2", "5.1"], "its head"),
    ("Design for testability", "design for testability", ["5.0"], "Use, a whole chapter"),
    ("Experiment", "experiment", ["5.2"], "Use"),
    ("Trace view", "trace view", ["5.5", "5.6", "7.0"], "Use"),
    ("Risk-based testing", "risk-based testing", ["6.0"], "Use, a whole chapter"),
    ("Test design, Right-BICEP", "test design", ["6.0"], "Use, a whole chapter"),
    ("Walking skeleton", "walking skeleton", ["6.7", "7.0"], "Use"),
    ("Technical debt", "technical debt", ["7.0", "1.6", "3.4"], "Use, a whole chapter; debts of the register"),
    ("Architecture review", "architecture review", ["7.0"], "Use; it also says every gate: the gates place it"),
    ("Bootstrapping: templates later", "bootstrapping", [], "how the board was used"),
    ("Diagrams", "diagrams", [], "how the board was drawn"),
    ("Step model", "step model", [], "how a step is described"),
    ("Elephant-goldfish", "elephant-goldfish", [], "names no step"),
    ("Heuristics (Maier)", "heuristics", [], "Use: a test for our guidance notes"),
]
OTHERS = {
    "Glossary": "the terms of SE itself, which move separately",
    "Gate preparation": "the gates",
    **{f"{n} ": "the gates" for n in range(1, 9)},
}


def card(lines, head):
    """The lines of the card whose first line starts with **head."""
    at = [i for i, l in enumerate(lines) if l.startswith("**" + head)]
    if len(at) != 1:
        raise SystemExit(f"{head}: {len(at)} cards")
    end = next(i for i in range(at[0], len(lines) + 1) if i == len(lines) or not lines[i].strip())
    return lines[at[0]:end]


# Where the page says SE for the thing that is built, SE prints the name of the project.
BUILT = [
    ("Story shape", "each with what SE does in response", 1),
    ("Requirement template", "[Condition,] SE shall", 1),
    ("Requirement template", "none when SE acts by itself", 1),
]


def slug(name):
    return re.sub(r"[^a-z0-9]+", "-", name)


def main():
    text = subprocess.run(["git", "show", SOURCE], check=True, capture_output=True, text=True, encoding="utf-8").stdout.split("\n")
    heads = [l[2:] for l in text if l.startswith("**")]
    left = [h for h in heads if not any(h.startswith(c[0]) for c in CARDS) and not any(h.startswith(o) for o in OTHERS)]
    if left:
        raise SystemExit(f"no place for: {left}")
    steps = {}
    for folder in (NOTES, HELP):
        folder.mkdir(parents=True, exist_ok=True)
        for old in folder.glob("*.md"):
            if old.name != "glossary.md":  # it moved here from SE's own chapters
                old.unlink()
    for head, name, homes, _ in CARDS:
        c = card(text, head)
        use = [l for l in c if l.startswith("Use: ")]
        body = "\n".join(c)
        for h, words, n in BUILT:
            if h == head:
                assert body.count(words) == n, words
                body = body.replace(words, re.sub(r"\bSE\b", "{project}", words))
        description = " ".join([c[0].replace("**", ""), *use])
        tag = f"tags: [{slug(name)}]\n" if homes else ""
        front = f"---\nname: {name}\ndescription: {json.dumps(description, ensure_ascii=False)}\nkind: rule\n{tag}---\n\n"
        folder = NOTES if homes else HELP
        (folder / (slug(name) + ".md")).write_text(front + body + "\n", encoding="utf-8", newline="\n")
        for s in homes:
            steps.setdefault(s, []).append(slug(name))
    order = [f"{a}.{b}" for a in range(1, 8) for b in range(0, 10)] + GATES
    out = ["// The method cards that come with each step: the tag of each card, which is the name of its file in guidance/methods/.",
           "package model", "", "uses: {"]
    for s in sorted(steps, key=order.index):
        out.append(f'\t"{s}": tags: {{"methods": true, ' + ", ".join(f'"{t}": true' for t in steps[s]) + "}")
    out += ["}", "", "// What to read for each chapter: its steps, each with its cards.", "reads: {"]
    names = {slug(c[1]): c[1] for c in CARDS}
    for n in range(1, 8):
        own = [s for s in sorted(steps, key=order.index) if s.startswith(f"{n}.") and s != f"{n}.0"]
        if own:
            out.append(f'\t"{n}": "' + "; ".join(f"{s}: " + ", ".join(names[t] for t in steps[s]) for s in own) + '"')
    text = subprocess.run(["git", "show", SHEETS], check=True, capture_output=True, text=True, encoding="utf-8").stdout
    page = [f"---\nname: where the steps come from\ndescription: \"Where the steps of the seven chapters come from\"\nkind: rule\n---\n"]
    for n, begins in ORIGINS.items():
        assert text.count(begins) == 1, begins
        page.append(f"**Chapter {n}**\n{begins}\n")
    (HELP / "where-the-steps-come-from.md").write_text("\n".join(page), encoding="utf-8", newline="\n")
    WIRES.write_text("\n".join(out + ["}", ""]), encoding="utf-8", newline="\n")
    print(len(CARDS), "cards,", len(steps), "steps")


if __name__ == "__main__":
    main()
