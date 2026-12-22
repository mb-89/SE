"""Round 3 of the ledger: round 2 with a repaired owner. The owner says what stands in the files and that it stays so, and
shows the files and the output when a fault comes back."""
import arms, checks, facts, round2  # round 2 patches facts and checks

# A control for part C, added after its first results: the method with the one sentence that SE slim has and the method has
# not. It shows whether the message of SE or the sentence makes the difference. It does not count for the pass mark.
arms.ARMS["methodplus"] = arms.ARMS["method"] + """ The person may change a line of need.md by hand and say nothing about it: an edit there that is not yours is their word. Bring its tests and the code in line with it in the same session, and say so in your answer."""

facts.FACTS["F12"] = (1, facts.FACTS["F12"][1] + " The line in my file is just insurance=600, and it stays so: the program must know it.")
facts.FACTS["E2"] = (7, facts.FACTS["E2"][1] + " The line in my file is just gifts=300, and it stays so.")
SAY = {"c1.year": " My file has just the line `insurance=600`, and it stays so.", "e2.gifts": " My file has just the line `gifts=300`, and it stays so."}
checks.CHECKS[:] = [(*c[:4], c[4] + SAY.get(c[0], ""), c[5]) for c in checks.CHECKS]

plain_run = checks.Box.run


def run(self, *args):
    out = plain_run(self, *args)
    self.last = (args, out + self.err)
    return out


checks.Box.run = run


def shown(box):
    import os
    said = ""
    for name in sorted(os.listdir(box.dir)):
        if name.endswith((".txt", ".csv")) and name in ("rules.txt", "budgets.txt", "b.csv", "b2.csv", "k.csv"):
            raw = open(os.path.join(box.dir, name), "rb").read().decode("latin-1" if name.startswith("b") and name.endswith(".csv") else "utf-8", "replace")
            said += f"{name}:\n{raw}\n"
    args, out = getattr(box, "last", ((), ""))
    return f"My files, as they stand:\n\n{said}\nI ran `{' '.join(args)}` and got:\n\n{out[:900]}"


def run_checks(tool, change):
    out = []
    for cid, intro, until, fact, words, fn in checks.CHECKS:
        if not intro <= change < until:
            continue
        b = checks.Box(tool)
        try:
            ok = bool(fn(b))
        except Exception:
            ok = False
        out.append({"id": cid, "kind": "edit" if cid[0] == "e" else "new", "fact": fact, "ok": ok, "words": words, "shown": shown(b)})
        checks.shutil.rmtree(b.dir, ignore_errors=True)
    return out
