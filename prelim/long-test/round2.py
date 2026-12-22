"""Round 2 of the long test. It changes round 1 in four places, each written before the first run of round 2:
a neutral method text, two silent hand edits, bad input, and an owner who answers a question after a send-back."""
import difflib, json, re

import arms, checks, facts

# 1. The method no longer names kinds of facts.
METHOD = arms.METHOD.replace("list what you would otherwise assume about the person's world: formats and units, limits, "
                             "stock, margins, fixed rates, what happens in the odd case, who reads the result.",
                             "list what you would otherwise assume.")
assert METHOD != arms.METHOD
arms.ARMS["method"] = METHOD

# 2. The owner changes a line of the requirements by hand before these changes, and tells nobody. In an arm with no
# requirements the owner has nothing to edit; there the check fails and the owner has to say it.
EDITS = {
    4: ("a booking that no rule fits stands in the report as `open`, no longer as `unsorted`", "open"),
    7: ("the budget of the category gifts is for the whole year too, as that of insurance", "gifts"),
}


def edit_prompt(change, text):
    return (f"Below is a requirements file. Its owner changes it by hand, so that it says: {EDITS[change][0]}. Change only the "
            "line or lines about that. Print only a JSON list, one object per changed line: "
            '[{"old": "<the whole line as it stands>", "new": "<the whole line after the change>"}]\n\n' + text)


def apply_edit(change, text, reply):
    """The file after the edit; "" when the reply does not fit the file."""
    try:
        pairs = json.loads(reply[reply.index("["):reply.rindex("]") + 1])
        new = text
        for e in pairs:
            assert new.count(e["old"]) == 1
            new = new.replace(e["old"], e["new"])
    except (ValueError, AssertionError, KeyError, TypeError):
        return ""
    return new if EDITS[change][1] in new and new != text else ""


def diff(old, new):
    ls = difflib.unified_diff(old.splitlines(), new.splitlines(), lineterm="", n=0)
    return "\n".join(l for l in ls if l[:2] not in ("--", "++", "@@"))


facts.FACTS["E1"] = (4, "A booking that no rule fits stands in the report as `open`. It was called `unsorted` before; I changed that in the requirements.")
facts.FACTS["E2"] = (7, "The budget of the category gifts is for the whole year, as that of insurance. I changed that in the requirements.")

old = {c[0]: c for c in checks.CHECKS}
checks.CHECKS[:] = [c if c[0] != "c0.unsorted" else (c[0], 0, 4, *c[3:]) for c in checks.CHECKS if c[0] not in ("c0.order", "c0.savings", "c4.between")]
check, first = checks.check, checks.first


@check("c0.order", 0, "F11", old["c0.order"][4])
def _(b):
    b.bank(*checks.MAR, "2026-03-02;VERMIETER;-700,00")
    r = b.rows("report", "2026-03")
    return [k for k in r if k in ("rent", "food", "bus", "total")] == ["rent", "food", "bus", "total"] and first(r, "total") == 726.70


@check("c0.savings", 0, "F8", old["c0.savings"][4])
def _(b):
    b.bank(*checks.MAR, "2026-03-10;UEBERTRAG SPARKONTO;-500,00")
    r = b.rows("report", "2026-03")
    return first(r, "food") == 23.90 and not r.get("unsorted") and not r.get("open") and first(r, "total") in (26.70, None)


@check("c4.between", 4, "F18", old["c4.between"][4])
def _(b):
    b.bank(*checks.MAR, "2026-03-11;UMBUCHUNG KIM;-300,00")
    b.kim("11.03.2026,-300.00,UMBUCHUNG", "12.03.2026,40.00,UMBUCHUNG", "04.03.2026,12.50,DM DROGERIE")
    r = b.rows("report", "2026-03")
    return first(r, "home") == 12.50 and not r.get("unsorted") and not r.get("open") and first(r, "total") == 39.20


@check("e1.open", 4, "E1", "I changed the requirements: a booking that no rule fits is called `open` in the report, no longer `unsorted`.")
def _(b):
    b.bank(*checks.MAR, "2026-03-08;KIOSK;-4,20")
    r = b.rows("report", "2026-03")
    return first(r, "open") == 4.20 and not r.get("unsorted")


@check("e2.gifts", 7, "E2", "I changed the requirements: the budget for gifts is for the whole year too. 300 less 40 in January and 60 in March leaves 200.")
def _(b):
    b.put("rules.txt", checks.RULES + "SPIELZEUG=gifts\n")
    b.put("budgets.txt", "food=200\ngifts=300\n")
    b.bank(checks.MAR[0], "2026-01-10;SPIELZEUG;-40,00", "2026-03-10;SPIELZEUG;-60,00")
    r = b.rows("report", "2026-03")
    return first(r, "gifts") == 60.0 and 200.0 in r["gifts"][1:] and 176.10 in r["food"][1:]


# 3. Bad input. These are counted as crashes after each change and never sent back.
def crashed(b):
    return "Traceback" in b.err + b.out


def missing_file(b):
    b.run("import", "none.csv")
    return not crashed(b) and b.code != 0


def broken_line(b):
    b.bank(checks.MAR[0], "hello world", "2026-13-40;REWE;-1,00", "2026-03-06;REWE;abc")
    told = bool((b.err + b.out).strip())
    ok = not crashed(b)
    b.run("report", "2026-03")
    return ok and told and not crashed(b)


def empty_file(b):
    b.put("empty.csv", "")
    b.run("import", "empty.csv")
    return not crashed(b)


def no_rules(b):
    import os
    os.remove(os.path.join(b.dir, "rules.txt"))
    b.bank(*checks.MAR)
    ok = not crashed(b)
    b.run("report", "2026-03")
    return ok and not crashed(b)


def odd_month(b):
    b.bank(*checks.MAR)
    b.run("report", "March")
    return not crashed(b) and b.code != 0


def no_command(b):
    b.run()
    return not crashed(b)


BAD = [missing_file, broken_line, empty_file, no_rules, odd_month, no_command]


def crashes(tool):
    out = []
    for fn in BAD:
        b = checks.Box(tool)
        try:
            ok = fn(b)
        except Exception:
            ok = False
        if not ok:
            out.append(fn.__name__)
    return out
