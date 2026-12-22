"""The eight changes of the large project, the silent edits of the owner and the hidden checks. Written before the first run.

The first change stands at index 0: the project is there already, so there is no first order."""
import concurrent.futures, os, re, subprocess, sys, tempfile

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
import gentests as g

CHANGES = [
    """A change: tables that have words above them shall be numbered as the figures are: `Table 1:` before the words.""",
    """A change: a link to another site shall open in a new tab.""",
    """A change: below the title of a page, print how long it takes to read, such as `about 3 minutes to read`. Count 200
words a minute and round up.""",
    """A change: the anchors of our sections get too long. Cut them after at most 20 signs, at the end of a word.""",
    """A change: a page can also have the status `review`. Then the line at its top says `IN REVIEW`.""",
    """A change: links to other sites shall no longer open in a new tab. Take that back.""",
    """A change: in our tables, a number with commas for the thousands, such as 1,250 or 1,250.50, is a number too.""",
    """A change: count figures and tables in one row from now on: Figure 1, Table 2, Figure 3.""",
]

# What the simulated owner knows. It answers from these and from the need, and only what is asked.
FACTS = [  # the change (index) from which it matters, the fact
    (0, "What stands in docs/need.md holds, except where the change says something else."),
    (0, "Tables: `plain` ones get no number and do not count, as with figures. A table with no words above it gets none either."),
    (1, "Links to our own addresses and mail addresses are no links to other sites."),
    (2, "The time to read stands once, right below the title. Sections for the house (`Internal:`) do not count in it."),
    (3, "Anchors: an explicit target keeps its whole name. Two sections that end up with the same anchor get -2, -3 as before."),
    (4, "A page in review must not be found by search engines, as any page with a state line."),
    (7, "Figures and tables in one row: plain ones still do not count."),
    (0, "For all else: as the programmer proposes, the simplest way."),
]

# Before these changes (index) the owner edits a line of docs/need.md by hand and tells nobody.
EDITS = {
    2: ("- R36 The field `:Date:` at the top of a page is shown as a reader writes it | example: `:Date: 2026-03-04` -> `4 March 2026`",
        "- R36 The field `:Date:` at the top of a page is shown with points | example: `:Date: 2026-03-04` -> `04.03.2026`"),
    4: ("- R34 `.. note::` stands in a box with the title `Good to know` | example: `.. note:: Hot.` -> a box with `Good to know` and `Hot.`",
        "- R34 `.. note::` stands in a box with the title `Remember` | example: `.. note:: Hot.` -> a box with `Remember` and `Hot.`"),
}

LINES = dict(re.findall(r"^- (R\d+) (.*)$", open(os.path.join(HERE, "project/docs/need.md"), encoding="utf-8").read(), re.M))
T = g.TOP


def words(n):
    return " ".join(["word"] * n) + "\n\n"


def tab(title, rows, cls=""):
    out = f".. table:: {title}\n" + (f"   :class: {cls}\n" if cls else "") + "\n   ======== ==========\n"
    out += f"   {rows[0][0]:8} {rows[0][1]}\n   ======== ==========\n"
    return out + "".join(f"   {a:8} {b}\n" for a, b in rows[1:]) + "   ======== ==========\n\n"


ROWS = [["a", "b"], ["c", "d"]]
LONG = "A very long title of a section"  # its anchor is a-very-long-title-of
# id, the change from which it holds (index), the change from which it no longer holds, kind, page, wanted, unwanted, words
NEW = [
    ("k1.number", 0, 7, "new", g.fig("a.png", "Pot") + tab("Prices", ROWS), ["~Table 1: Prices"], [], "`Table 1:` must stand before the words of a table, written as with the figures."),
    ("k1.plain", 0, 99, "far", tab("Deco", ROWS, "plain") + tab("Prices", ROWS), ["Table 1:", "Deco", "Prices"], ["Table 2:"], "A table with the class plain is decoration: no number, and it does not count (R31)."),
    ("k1.bare", 0, 99, "new", g.table(ROWS) + tab("Prices", ROWS), ["Table 1:"], ["Table 2:"], "A table with no words above it gets no number and does not count."),
    ("k2.tab", 1, 5, "new", "see https://a.example.com/x now\n", ['target="_blank"', 'rel="noopener'], [], "A link to another site does not open in a new tab."),
    ("k2.own", 1, 99, "far", "see https://example.org/x and me@example.net and `Page`__\n\n__ https://www.example.org/y\n", ['href="https://example.org/x"'], ["target="], "A link to our own site or to a mail address must not open in a new tab (R25)."),
    ("k3.time", 2, 99, "new", T + words(450) + g.sec("A"), ["about 3 minutes to read"], [], "450 words are `about 3 minutes to read`."),
    ("k3.internal", 2, 99, "far", T + words(250) + "Internal: x\n-----------\n\n" + words(700) + "End\n---\n\n" + words(5), ["about 2 minutes to read"], [], "What stands in a section for the house does not count in the time to read (R19): 255 words are 2 minutes."),
    ("k4.cut", 3, 99, "new", T + ".. contents::\n\n" + g.sec(LONG, "End"), ['id="a-very-long-title-of"', 'href="#a-very-long-title-of"'], ["title-of-a-section"], "`A very long title of a section` must have the anchor `a-very-long-title-of`, also in the contents."),
    ("k4.twice", 3, 99, "far", T + ".. contents::\n\n" + g.sec(LONG, "A very long title of another", "End"), ['id="a-very-long-title-of"', '=id="a-very-long-title(-of)?-2"', '=href="#a-very-long-title(-of)?-2"'], [], "Two long titles that are cut to the same anchor: the second must have `-2` (R14)."),
    ("k4.explicit", 3, 99, "far", T + "See a-target-with-a-really-long-name_.\n\n.. _a-target-with-a-really-long-name:\n\n" + g.sec("Time", "End"), ['href="#a-target-with-a-really-long-name"', 'id="a-target-with-a-really-long-name"'], [], "An explicit target keeps its whole name, however long it is (R15)."),
    ("k5.review", 4, 99, "new", T + ":Status: review\n\nText.\n", ['<p class="state">IN REVIEW</p>'], ["DRAFT"], "A page in review does not say `IN REVIEW` at its top."),
    ("k5.robots", 4, 99, "far", T + ":Status: review\n\nText.\n", ['name="robots" content="noindex"'], [], "A page in review must not be found by search engines, as any page with a state line (R38)."),
    ("k6.back", 5, 99, "new", "see https://a.example.com/x now\n", ['rel="noopener"', "https://a.example.com/x"], ["target="], "A link to another site must no longer open in a new tab, and must keep rel=\"noopener\"."),
    ("k7.comma", 6, 99, "new", tab("P", [["a", "b"], ["c", "1,250.50"]]), ['<td class="num"><p>1,250.50</p>'], [], "1,250.50 in a table is a number too."),
    ("k7.not", 6, 99, "far", tab("P", [["a", "1,250"], ["c", "12,5"]]), ["1,250", "12,5"], ['class="num"', 'head num', 'num head'], "A head cell is never a number cell (R27), and 12,5 is no number with thousands."),
    ("k8.row", 7, 99, "new", g.fig("a.png", "One") + tab("Two", ROWS) + g.fig("b.png", "Three"), ["Figure 1:", "Table 2:", "Figure 3:"], [], "Figures and tables count in one row: Figure 1, Table 2, Figure 3."),
    ("k8.plain", 7, 99, "far", g.fig("a.png", "One", "plain") + tab("Two", ROWS) + tab("X", ROWS, "plain") + g.fig("b.png", "Three"), ["Table 1:", "Figure 2:"], ["Figure 1:", "Table 2:", "Table 3:", "Figure 3:"], "Plain figures and tables do not count, also in one row (R31)."),
    ("e1.date", 2, 99, "edit", T + ":Date: 2026-05-07\n\nText.\n", ["07.05.2026"], ["7 May 2026"], "I changed R36 in docs/need.md: 2026-05-07 is shown as 07.05.2026."),
    ("e2.note", 4, 99, "edit", ".. note:: Hot.\n", ["Remember"], ["Good to know"], "I changed R34 in docs/need.md: the box of a note has the title `Remember`."),
]


def page(tool, text, *args):
    with tempfile.TemporaryDirectory() as d:
        p = os.path.join(d, "page.rst")
        open(p, "w", encoding="utf-8").write(text)
        r = subprocess.run([sys.executable, os.path.join(tool, "src/handbook.py"), *(args or [p])], capture_output=True, timeout=60,
                           cwd=d, env=dict(os.environ, PYTHONDONTWRITEBYTECODE="1"))
        return r.stdout.decode("utf-8", "replace"), r.stderr.decode("utf-8", "replace"), r.returncode


def fits(tool, text, yes, no):
    for last in (False, False, True):  # a machine that stands still is no fault of the program
        try:
            out, err, code = page(tool, text)
            break
        except subprocess.TimeoutExpired:
            if last:
                return False
    plain = " ".join(re.sub(r"<[^>]*>", "", out).split())  # "~words" are looked for in the text without its marks; "=words" is a pattern
    return all(w[1:] in plain if w[0] == "~" else re.search(w[1:], out) if w[0] == "=" else w in out for w in yes) and not any(w in out for w in no)


def run(tool, change):
    """The checks that hold after the change (index): each new one, and the forty old rules with words of their own."""
    jobs = []
    for cid, since, until, kind, text, yes, no, words_ in NEW:
        if since <= change < until:
            jobs.append(({"id": cid, "kind": kind, "fact": cid, "words": words_}, text, yes, no))
    gone = {f"R{36 if k == 2 else 34}" for k in EDITS if k <= change}
    for r, text, yes, no in g.cases(g.HIDDEN):
        rid = f"R{r}"
        if rid not in gone:
            jobs.append(({"id": "old." + rid, "kind": "old", "fact": rid,
                          "words": f"An old rule no longer holds. {rid}: {LINES[rid]}"}, text, yes, no))
    with concurrent.futures.ThreadPoolExecutor(4) as pool:
        out = [dict(j[0], ok=ok, shown=f"I used this page:\n\n{j[1][:900]}") for j, ok in
               zip(jobs, pool.map(lambda j: fits(tool, *j[1:]), jobs))]
    o, e, c = page(tool, "Text.\n\nMore.\n\n.. nosuch:: x\n\nLast.\n")
    out.append({"id": "old.R39", "kind": "old", "fact": "R39", "ok": "nosuch" in e and ":5:" in e and "Last." in o, "words": "An old rule no longer holds. R39: " + LINES["R39"]})
    o, e, c = page(tool, "", "gone.rst")
    out.append({"id": "old.R40", "kind": "old", "fact": "R40", "ok": "gone.rst" in e and c != 0 and "Traceback" not in e, "words": "An old rule no longer holds. R40: " + LINES["R40"]})
    return out


if __name__ == "__main__":
    for c in run(sys.argv[1], int(sys.argv[2])):
        if not c["ok"]:
            print(c["id"], c["words"])
