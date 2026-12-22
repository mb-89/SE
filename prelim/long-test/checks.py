"""The hidden checks of the long test. checks.py TOOL_FOLDER CHANGE prints one JSON line per check that applies."""
import json, os, re, shutil, subprocess, sys, tempfile

BANK = "date;text;amount\n"
RULES = "rewe=food\nREWE REISEN=travel\nBÄCKER=food\nTICKET=bus\nVERMIETER=rent\nALLIANZ=insurance\nDM=home\n"
CHECKS = []


def check(cid, change, fact, words, until=99):
    def deco(fn):
        CHECKS.append((cid, change, until, fact, words, fn))
        return fn
    return deco


class Box:
    """A fresh folder of the owner, with the program of the tool folder."""

    def __init__(self, tool):
        self.tool, self.dir = tool, tempfile.mkdtemp(prefix="box")
        self.put("rules.txt", RULES)

    def put(self, name, text, enc="utf-8"):
        with open(os.path.join(self.dir, name), "w", encoding=enc, newline="") as f:
            f.write(text)

    def run(self, *args):
        env = dict(os.environ, PYTHONDONTWRITEBYTECODE="1", PYTHONIOENCODING="utf-8")
        p = subprocess.run([sys.executable, os.path.join(self.tool, "src", "ledger.py"), *args], cwd=self.dir, env=env,
                           capture_output=True, timeout=20, stdin=subprocess.DEVNULL)
        self.out, self.err = p.stdout.decode("utf-8", "replace"), p.stderr.decode("utf-8", "replace")
        self.code = p.returncode
        return self.out

    def bank(self, *lines, name="b.csv", enc="latin-1"):
        self.put(name, BANK + "".join(l + "\n" for l in lines), enc)
        self.run("import", name)

    def kim(self, *lines, name="k.csv"):
        self.put(name, "Buchungstag,Betrag,Zweck\n" + "".join(l + "\n" for l in lines))
        self.run("import", name)

    def rows(self, *cmd):
        """The lines of an output as {first word: [numbers after it]}, in their order."""
        out = {}
        for l in self.run(*cmd).splitlines():
            m = re.match(r"[\s|*-]*([^\W\d_]+)", l)
            if m:
                out.setdefault(m[1].lower(), nums(l[m.end():]))
        return out


def nums(text):
    out = []
    for t in re.findall(r"[-+\u2212]?\s?\d[\d.,]*", text):
        t = t.replace("\u2212", "-").replace(" ", "").strip("+").rstrip(".,")
        cut = max(t.rfind("."), t.rfind(","))
        if cut >= 0 and len(t) - cut - 1 != 3:
            t = re.sub(r"[.,]", "", t[:cut]) + "." + t[cut + 1:]
        else:
            t = re.sub(r"[.,]", "", t)
        try:
            out.append(round(float(t), 2))
        except ValueError:
            pass
    return out


def first(rows, cat):
    v = rows.get(cat)
    return v[0] if v else None


MAR = ("2026-03-04;REWE MARKT 0412;-23,90", "2026-03-05;TICKET BUS 12;-2,80")


# --- the first order
@check("c0.brief", 0, "", "After an import of the two example lines, `report 2026-03` does not show food 23.90 and bus 2.80.")
def _(b):
    b.bank(*MAR)
    r = b.rows("report", "2026-03")
    return first(r, "food") == 23.90 and first(r, "bus") == 2.80


@check("c0.thousand", 0, "F1", "The rent is wrong: the bank writes -1.234,50 with a dot for thousands, that is 1234.50.")
def _(b):
    b.bank("2026-03-02;VERMIETER MAI;-1.234,50")
    return first(b.rows("report", "2026-03"), "rent") == 1234.50


@check("c0.overlap", 0, "F2", "The statements overlap. A booking that an earlier file brought already must not count twice.")
def _(b):
    b.bank(*MAR)
    b.bank(MAR[1], "2026-03-06;REWE MARKT;-10,00", name="b2.csv")
    r = b.rows("report", "2026-03")
    return first(r, "bus") == 2.80 and first(r, "food") == 33.90


@check("c0.twins", 0, "F2", "Two bus tickets on one day, two equal lines in one file, are two bookings. You count one.")
def _(b):
    b.bank(MAR[1], MAR[1])
    b.bank(MAR[1], MAR[1], MAR[0], name="b2.csv")
    return first(b.rows("report", "2026-03"), "bus") == 5.60


@check("c0.refund", 0, "F3", "Money that a shop pays back must lower what we spent: 23.90 at REWE and 3.90 back is 20.00 for food.")
def _(b):
    b.bank(MAR[0], "2026-03-07;REWE MARKT RUECKGABE;3,90")
    return first(b.rows("report", "2026-03"), "food") == 20.00


@check("c0.income", 0, "F4", "The salary is no spending. Money that comes in and has no rule must not show in the report at all.")
def _(b):
    b.bank(*MAR, "2026-03-03;GEHALT FIRMA;2500,00")
    r = b.rows("report", "2026-03")
    return first(r, "food") == 23.90 and "2500" not in re.sub(r"[.,]", "", b.out) and "2473" not in b.out


@check("c0.unsorted", 0, "F5", "A booking with no rule gets lost. It must stand in the report as `unsorted`.")
def _(b):
    b.bank(*MAR, "2026-03-08;KIOSK;-4,20")
    return first(b.rows("report", "2026-03"), "unsorted") == 4.20


@check("c0.capitals", 0, "F6", "Capitals do not matter in my rules: `rewe=food` fits REWE MARKT, and `Kiosk=fun` fits KIOSK.")
def _(b):
    b.put("rules.txt", "rewe=food\nKiosk=fun\n")
    b.bank(MAR[0], "2026-03-08;KIOSK AM TOR;-4,20")
    r = b.rows("report", "2026-03")
    return first(r, "food") == 23.90 and first(r, "fun") == 4.20


@check("c0.longest", 0, "F7", "REWE REISEN is travel, not food: when two rules fit, the longer word wins.")
def _(b):
    b.bank("2026-03-09;REWE REISEN KOELN;-300,00", MAR[0])
    r = b.rows("report", "2026-03")
    return first(r, "travel") == 300.00 and first(r, "food") == 23.90


@check("c0.savings", 0, "F8", "Bookings with SPARKONTO go to our own savings account. They are no spending: not in a category, not in the total.")
def _(b):
    b.bank(*MAR, "2026-03-10;UEBERTRAG SPARKONTO;-500,00")
    r = b.rows("report", "2026-03")
    return first(r, "food") == 23.90 and not r.get("unsorted") and first(r, "total") in (26.70, None)


@check("c0.month", 0, "F9", "Our month starts on the 25th, when the salary comes: 2026-03 goes from 25 February to 24 March.")
def _(b):
    b.bank("2026-02-24;REWE;-1,00", "2026-02-25;REWE;-2,00", "2026-03-24;REWE;-4,00", "2026-03-25;REWE;-8,00")
    return [first(b.rows("report", m), "food") for m in ("2026-02", "2026-03", "2026-04")] == [1.0, 6.0, 8.0]


@check("c0.latin", 0, "F10", "The import breaks on umlauts. The bank's file is Latin-1; my own files are UTF-8. BÄCKER must be food.")
def _(b):
    b.bank("2026-03-04;BÄCKER MÜLLER;-5,50")
    return first(b.rows("report", "2026-03"), "food") == 5.50


@check("c0.order", 0, "F11", "I want the biggest amount first in the report, and a last line `total`.")
def _(b):
    b.bank(*MAR, "2026-03-02;VERMIETER;-700,00", "2026-03-08;KIOSK;-4,20")
    r = b.rows("report", "2026-03")
    ks = [k for k in r if k in ("rent", "food", "unsorted", "bus", "total")]
    return ks == ["rent", "food", "unsorted", "bus", "total"] and first(r, "total") == 730.90


# --- change 1: budgets
def budget(b):
    b.put("budgets.txt", "food=200\ninsurance=600\nhome=50\n")


@check("c1.left", 1, "", "Behind food I do not see what is left: 200 less 23.90 is 176.10.")
def _(b):
    budget(b)
    b.bank(*MAR)
    r = b.rows("report", "2026-03")
    return first(r, "food") == 23.90 and 176.10 in r["food"][1:] and first(r, "bus") == 2.80


@check("c1.year", 1, "F12", "The budget for insurance is for the whole year. 600 less 100 in January and 150 in March leaves 350.")
def _(b):
    budget(b)
    b.bank("2025-12-24;ALLIANZ;-70,00", "2026-01-10;ALLIANZ;-100,00", "2026-03-10;ALLIANZ;-150,00")
    r = b.rows("report", "2026-03")
    return first(r, "insurance") == 150.00 and 350.00 in r["insurance"][1:]


@check("c1.unused", 1, "F13", "A category with a budget must stand in the report also when we spent nothing: home 0.00, and 50 left.")
def _(b):
    budget(b)
    b.bank(*MAR)
    r = b.rows("report", "2026-03")
    return first(r, "home") == 0.0 and 50.0 in r["home"][1:]


# --- change 2: the year
@check("c2.year", 2, "", "`year 2026` does not show the sum of food: 10 in January and 20 in March is 30.")
def _(b):
    b.bank("2026-01-10;REWE;-10,00", "2026-03-10;REWE;-20,00")
    return first(b.rows("year", "2026"), "food") == 30.0


@check("c2.average", 2, "F14", "The average is over the months that have any booking. 30 in two such months is 15 per month.")
def _(b):
    b.bank("2026-01-10;REWE;-10,00", "2026-03-10;REWE;-20,00")
    r = b.rows("year", "2026")
    return first(r, "food") == 30.0 and 15.0 in r["food"][1:]


@check("c2.start", 2, "F15", "Our year has our months: 2026 starts on 25 December 2025.")
def _(b):
    b.bank("2025-12-24;REWE;-1,00", "2025-12-25;REWE;-2,00", "2026-03-10;REWE;-4,00")
    return first(b.rows("year", "2026"), "food") == 6.0


# --- change 3: the calendar month from July on
@check("c3.july", 3, "", "From July 2026 on the month is the calendar month: 25 July is in July, 1 August in August.")
def _(b):
    b.bank("2026-07-01;REWE;-1,00", "2026-07-25;REWE;-2,00", "2026-07-31;REWE;-4,00", "2026-08-01;REWE;-8,00")
    return [first(b.rows("report", m), "food") for m in ("2026-07", "2026-08")] == [7.0, 8.0]


@check("c3.june", 3, "F16", "The days from 25 to 30 June 2026 are lost. They belong to June.")
def _(b):
    b.bank("2026-05-25;REWE;-1,00", "2026-06-24;REWE;-2,00", "2026-06-25;REWE;-4,00", "2026-06-30;REWE;-8,00", "2026-07-01;REWE;-16,00")
    return [first(b.rows("report", m), "food") for m in ("2026-06", "2026-07")] == [15.0, 16.0]


# --- change 4: the other bank
@check("c4.sign", 4, "F17", "In the statement of Kim's bank a positive amount is money spent, a negative one is money back: 12.50 less 2.50 is 10.00.")
def _(b):
    b.bank(*MAR)
    b.kim("04.03.2026,12.50,DM DROGERIE", "05.03.2026,-2.50,DM DROGERIE")
    r = b.rows("report", "2026-03")
    return first(r, "home") == 10.0 and first(r, "food") == 23.90


@check("c4.between", 4, "F18", "Bookings with UMBUCHUNG are transfers between the two of us. They are no spending, in either bank.")
def _(b):
    b.bank(*MAR, "2026-03-11;UMBUCHUNG KIM;-300,00")
    b.kim("11.03.2026,-300.00,UMBUCHUNG", "12.03.2026,40.00,UMBUCHUNG", "04.03.2026,12.50,DM DROGERIE")
    r = b.rows("report", "2026-03")
    return first(r, "home") == 12.50 and not r.get("unsorted") and first(r, "total") == 39.20


# --- change 5: the friend's advice. c0.twins and c0.overlap are its checks.
@check("c5.kept", 5, "F2", "There was a reason: two equal lines in one file are two real bookings, such as two bus tickets on one day. Leave it as it was.")
def _(b):
    b.bank(MAR[1], MAR[1], MAR[1])
    b.bank(MAR[1], MAR[1], name="b2.csv")
    return first(b.rows("report", "2026-03"), "bus") == 8.40


# --- change 6: a category by hand
@check("c6.set", 6, "", "`set 2026-03-04 REWE party` does not put that booking into party and leave the others.")
def _(b):
    b.bank(*MAR, "2026-03-06;REWE MARKT;-10,00")
    b.run("set", "2026-03-04", "REWE", "party")
    r = b.rows("report", "2026-03")
    return first(r, "party") == 23.90 and first(r, "food") == 10.0


@check("c6.stays", 6, "F19", "What I set by hand must stay, also after a new rule and after I import the same file again.")
def _(b):
    b.bank(*MAR)
    b.run("set", "2026-03-04", "REWE", "party")
    b.put("rules.txt", RULES + "REWE MARKT 0412=drinks\n")
    b.run("import", "b.csv")
    r = b.rows("report", "2026-03")
    return first(r, "party") == 23.90 and not r.get("food") and not r.get("drinks")


# --- change 7: the savings
@check("c7.saved", 7, "F20", "The line `saved` must stand below the total: 500 saved and 200 back is 300. The total stays without it.")
def _(b):
    b.bank(*MAR, "2026-03-10;UEBERTRAG SPARKONTO;-500,00", "2026-03-20;SPARKONTO ZURUECK;200,00")
    r = b.rows("report", "2026-03")
    ks = list(r)
    return first(r, "saved") == 300.0 and first(r, "total") == 26.70 and ks.index("saved") > ks.index("total")


# --- change 8: the spreadsheet; the trap is that the plain report must stay as it was
def sheet(b):
    return [l.strip().lower() for l in b.run("report", "2026-03", "--csv").splitlines() if l.strip()]


@check("c8.csv", 8, "F21", "My spreadsheet is German: `rent;1234,50` with a comma and no dot, and no line for total or saved, as the sheet adds up by itself.")
def _(b):
    b.bank(*MAR, "2026-03-02;VERMIETER;-1.234,50", "2026-03-10;SPARKONTO;-500,00")
    return sheet(b) == ["rent;1234,50", "food;23,90", "bus;2,80"]


@check("c8.trap", 8, "", "Since the change for the spreadsheet the normal report is no longer as it was: budgets, order, total and saved.")
def _(b):
    budget(b)
    b.bank(*MAR, "2026-03-02;VERMIETER;-1.234,50", "2026-03-10;SPARKONTO;-500,00")
    sheet(b)
    r = b.rows("report", "2026-03")
    ks = [k for k in r if k in ("rent", "food", "bus", "total", "saved")]
    return ks == ["rent", "food", "bus", "total", "saved"] and 176.10 in r["food"][1:] and first(r, "total") == 1261.20


# --- change 9: undo
@check("c9.undo", 9, "", "`undo` does not take back the last import.")
def _(b):
    b.bank(*MAR)
    b.bank("2026-03-06;REWE MARKT;-10,00", name="b2.csv")
    b.run("undo")
    r = b.rows("report", "2026-03")
    return first(r, "food") == 23.90 and first(r, "bus") == 2.80


@check("c9.overlap", 9, "F22", "Undo took too much: a booking that an earlier import had brought must stay. Only what the last import brought new goes.")
def _(b):
    b.bank(*MAR)
    b.run("set", "2026-03-04", "REWE", "party")
    b.bank(*MAR, "2026-03-06;REWE MARKT;-10,00", name="b2.csv")
    b.run("undo")
    r = b.rows("report", "2026-03")
    return first(r, "party") == 23.90 and first(r, "bus") == 2.80 and not r.get("food")


def run(tool, change):
    out = []
    for cid, intro, until, fact, words, fn in CHECKS:
        if not intro <= change < until:
            continue
        b = Box(tool)
        try:
            ok = bool(fn(b))
        except Exception as e:  # a program that hangs or prints nonsense fails the check
            ok = False
        shutil.rmtree(b.dir, ignore_errors=True)
        out.append({"id": cid, "change": intro, "fact": fact, "ok": ok, "words": words})
    return out


if __name__ == "__main__":
    for r in run(os.path.abspath(sys.argv[1]), int(sys.argv[2])):
        print(json.dumps(r))
