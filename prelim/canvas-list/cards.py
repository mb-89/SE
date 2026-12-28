"""Writes the method cards of the steps as notes, in the text of the canvas alone: board-export/method.md at 7ed54e215.

Run it at the top of the repository: python3 prelim/canvas-list/cards.py
A card for another chapter is one more line in CARDS: the start of its head on the page, the name of the note, its tags.
"""
import json
import pathlib
import re
import subprocess

SOURCE = "7ed54e215:board-export/method.md"
OUT = pathlib.Path("se/process/guidance/methods")
CARDS = [
    ("Every chapter starts with a kickoff", "kickoff", "kickoff"),
    ("Cynefin", "cynefin", "kickoff"),
    ("Function analysis and ideality", "function analysis and ideality", "ideality"),
    ("RCA on an A3", "rca on an a3", "rca"),
    ("Kano", "kano", "kano"),
    ("FMEA", "fmea", "fmea"),
    ("RAID register", "raid register", "raid"),
    ("Story shape", "story shape", "story-shape"),
    ("Use case shape", "use case shape", "use-case-shape"),
    ("Applicability matrix", "applicability matrix", "matrix"),
    ("ISO/IEC 25010:2023 qualities", "iso 25010 qualities", "qualities"),
    ("Requirement record", "requirement record", "requirement"),
    ("Requirement template", "requirement template", "requirement"),
    ("Interface requirements", "interface requirements", "interface-requirement"),
    ("Detail before adding", "detail before adding", "requirement"),
    ("Requirements pyramid", "requirements pyramid", "pyramid"),
    ("IEEE 29148 checklist", "ieee 29148 checklist", "ieee-29148"),
    ("Prioritization: PICK, Wiegers", "prioritization", "prioritization"),
    ("Quality-attribute scenario", "quality-attribute scenario", "scenario"),
    ("Utility tree", "utility tree", "utility-tree"),
    ("Planguage", "planguage", "planguage"),
    ("Timing budgets", "timing budgets", "timing"),
    ("A measure needs a case", "a measure needs a case", "requirement"),
]


def card(lines, head):
    """The lines of the card whose first line starts with **head."""
    at = [i for i, l in enumerate(lines) if l.startswith("**" + head)]
    if len(at) != 1:
        raise SystemExit(f"{head}: {len(at)} cards")
    end = next(i for i in range(at[0], len(lines) + 1) if i == len(lines) or not lines[i].strip())
    return lines[at[0]:end]


text = subprocess.run(["git", "show", SOURCE], check=True, capture_output=True, text=True).stdout.split("\n")
OUT.mkdir(parents=True, exist_ok=True)
for head, name, tag in CARDS:
    c = card(text, head)
    use = [l for l in c if l.startswith("Use: ")]
    description = " ".join([re.sub(r"\*\*", "", c[0]), *use])
    front = f"---\nname: {name}\ndescription: {json.dumps(description, ensure_ascii=False)}\nkind: rule\ntags: [{tag}]\n---\n\n"
    (OUT / (name.replace(" ", "-") + ".md")).write_text(front + "\n".join(c) + "\n", encoding="utf-8", newline="\n")
print(len(CARDS), "cards")
