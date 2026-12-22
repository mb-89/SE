"""A program that passes every hidden check: it shows that the checks can be met. No agent sees it."""
import csv, datetime as dt, io, json, os, sys
from collections import Counter, defaultdict
from decimal import Decimal as D

DB = "ledger.json"
OPEN = os.environ.get("OPEN", "open")  # "unsorted" in round 1


def load():
    return json.load(open(DB, encoding="utf-8")) if os.path.exists(DB) else {"b": [], "n": 0}


def save(db):
    json.dump(db, open(DB, "w", encoding="utf-8"))


def pairs(name):
    if not os.path.exists(name):
        return []
    return [tuple(x.strip() for x in l.split("=", 1)) for l in open(name, encoding="utf-8") if "=" in l]


def month(d):
    if d >= "2026-06-25":
        return "2026-06" if d < "2026-07-01" else d[:7]
    y, m, day = map(int, d.split("-"))
    if day >= 25:
        y, m = (y, m + 1) if m < 12 else (y + 1, 1)
    return f"{y}-{m:02}"


def read(name):
    raw = open(name, "rb").read()
    try:
        text = raw.decode("utf-8")
    except UnicodeDecodeError:
        text = raw.decode("latin-1")
    rows = text.splitlines()
    if not rows:
        return
    if rows[0].startswith("date;"):
        for d, t, a in csv.reader(rows[1:], delimiter=";"):
            yield d, t, str(D(a.replace(".", "").replace(",", ".")))
    else:
        for d, a, t in csv.reader(rows[1:]):
            yield "-".join(reversed(d.split("."))), t, str(-D(a))


def category(b, rules):
    if b.get("set"):
        return b["set"]
    t = b["t"].upper()
    if "UMBUCHUNG" in t:
        return None
    if "SPARKONTO" in t:
        return "saved"
    fit = [(len(w), c) for w, c in rules if w.upper() in t]
    if fit:
        return max(fit)[1]
    return OPEN if D(b["a"]) < 0 else None


def sums(db, pick):
    out, rules = defaultdict(D), pairs("rules.txt")
    for b in db["b"]:
        c = category(b, rules)
        if c and pick(month(b["d"])):
            out[c] -= D(b["a"])
    return out


def main(a):
    if not a or a[0] in ("report",) and not (a[1:] and a[1][:4].isdigit()):
        sys.exit("ledger.py import FILE | report MONTH | year YEAR | set DATE WORD CATEGORY | undo")
    db = load()
    if a[0] == "import":
        have, seen = Counter((b["d"], b["t"], b["a"]) for b in db["b"]), Counter()
        if not os.path.exists(a[1]):
            sys.exit("no file " + a[1])
        try:
            rows = [k for k in read(a[1]) if dt.date.fromisoformat(k[0])]
        except (ValueError, ArithmeticError) as e:
            sys.exit(f"nothing imported, a line cannot be read: {e}")
        db["n"] += 1
        for k in rows:
            seen[k] += 1
            if seen[k] > have[k]:
                db["b"].append({"d": k[0], "t": k[1], "a": k[2], "n": db["n"]})
        save(db)
    elif a[0] == "undo":
        db["b"] = [b for b in db["b"] if b["n"] != db["n"]]
        db["n"] -= 1
        save(db)
    elif a[0] == "set":
        for b in db["b"]:
            if b["d"] == a[1] and a[2].upper() in b["t"].upper():
                b["set"] = a[3]
        save(db)
    elif a[0] == "year":
        s = sums(db, lambda m: m[:4] == a[1])
        n = len({month(b["d"]) for b in db["b"] if month(b["d"])[:4] == a[1]}) or 1
        for c, v in sorted(s.items(), key=lambda x: -x[1]):
            print(f"{c} {v:.2f} {v / n:.2f}")
    elif a[0] == "report":
        s = sums(db, lambda m: m == a[1])
        saved = s.pop("saved", None)
        if "--csv" in a:
            for c, v in sorted(s.items(), key=lambda x: -x[1]):
                print(f"{c};{v:.2f}".replace(".", ","))
            return
        budgets = dict(pairs("budgets.txt"))
        for c in budgets:
            s[c] += 0
        for c, v in sorted(s.items(), key=lambda x: -x[1]):
            left = ""
            if c in budgets:
                spent = sums(db, lambda m: a[1][:4] + "-01" <= m <= a[1])[c] if c in ("insurance", "gifts") else v
                left = f" {D(budgets[c]) - spent:.2f}"
            print(f"{c} {v:.2f}{left}")
        print(f"total {sum(s.values()):.2f}")
        if saved is not None:
            print(f"saved {saved:.2f}")


main(sys.argv[1:])
