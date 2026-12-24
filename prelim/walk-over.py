"""Writes walk-over-small.md: the provisional decisions in the commit messages since main that walk-over.md does not ask.

python3 prelim/walk-over.py   (run it in the repository, with the branches fetched)
"""
import re
import subprocess

HERE = "prelim/walk-over-small.md"
# The branches that wait: their decisions are not in this one yet.
WAITING = ["looks-less", "test-speed", "MOD2", "act-hooks", "stories", "overhaul-2", "ovh-rehearsal-2"]
# Later work took these over, so nobody has to answer them.
GONE = {
    "no web server": r"web server|serves no page|DEC-U54|word \"browser\"",
    "se config is gone": r"se config|/se-config",
    "looks at designs and packages, prepared looks": r"prepared? look|looks? at designs|waits? for your yes; instead|prepares its look|word of an agent (closes|prepares)",
    "the old item templates": r"se/process/templates|@extends|one template system",
    "numbers that a later commit made anew": r"most: |unreached|list of (the )?imports|count of the imports|goes up by one to 118|starts, and no more|budget",
    "the owner decided it since": r"the owner decided this one|older version beside this one",
}
# walk-over.md asks these, by the names in its brackets.
ASKED = (r"\((#2574|#2622|#2516|#2985|#2528|#2572|#2632|#2606|#2560|#2575|#2568)\)|Provisional (IN1\.6|no-big-files|2574|PG12|PG15|PG8|PG2\.3|PS5\.2|"
         r"BM1\.3|LN2\.4|LN2\.11)|earlier versions of the templates|CK5\.9: a push stops|six sessions|SE_PAID|person's own terminal is never stopped|"
         r"names the features before the start|F37\.c names|no compiled program|A note stays open until|agent may close a note|follows what SE does since stories-4")


def git(*args):
    return subprocess.run(["git", *args], capture_output=True, text=True, check=True).stdout


def decisions(revs):
    """Each commit with its decisions: the bullets that say what a no changes."""
    for entry in git("log", "--reverse", "--format=%x1e%h%x1f%s%x1f%b", *revs).split("\x1e")[1:]:
        sha, subject, body = entry.split("\x1f")
        points = []
        for line in body.split("\n"):
            if re.match(r"\s*[-*] ", line):
                points.append(line.strip()[2:])
            elif points and line.startswith("  "):
                points[-1] += " " + line.strip()
            elif not line.strip():
                points.append("")
        points = [p for p in points if re.search(r"(?i)instead of|if no\b|with a no|a no |owner says no", p)]
        yield sha, subject, points


def main():
    seen, left, gone, asked, small = [], [], dict.fromkeys(GONE, 0), 0, 0
    parts = [("In provisional/dev", ["origin/main..HEAD"])]
    parts += [(f"Waits on provisional/{b}", [f"origin/provisional/{b}", "--not", "HEAD", "origin/main"]) for b in WAITING]
    for title, revs in parts:
        rows = []
        for sha, subject, points in decisions(revs):
            keep = []
            for p in points:
                words = frozenset(re.findall(r"\w{5,}", p.lower()))
                if len(words) > 3 and any(len(words & s) > 0.7 * min(len(words), len(s)) for s in seen):
                    continue
                seen.append(words)
                why = next((w for w, r in GONE.items() if re.search(r, p)), "")
                if why:
                    gone[why] += 1
                elif re.search(ASKED, subject + " " + p):
                    asked += 1
                else:
                    keep.append(p)
            if keep:
                small += len(keep)
                rows.append(f"**{subject}** ({sha})\n\n" + "".join(f"- {p}\n" for p in keep))
        if rows:
            left.append(f"## {title}\n\n" + "\n".join(rows))
    head = (f"# The small ones\n\nThese {small} decisions are not in [the walk-over](walk-over.md): nobody will notice them, or a word changes them later at no cost. "
            f"{asked} more belong to a question there. {sum(gone.values())} fell out, for later work took them over: "
            + "; ".join(f"{w} ({n})" for w, n in gone.items() if n) + ".\n\n`prelim/walk-over.py` writes this file from the commit messages.\n\n")
    open(HERE, "w").write(head + "\n".join(left))
    print(len(seen), "decisions:", asked, "asked,", sum(gone.values()), "overtaken,", small, "small")


main()
