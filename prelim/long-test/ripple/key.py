"""The changes of the ripple test, what the played owner knows, and the hidden checks. Written before the first run.

A ripple is a place that has to follow the change. A trap is a place that looks alike and must stay. Each check builds a site
of its own, with other pages than those of the project's tests."""
import datetime, json, os, re, subprocess, sys, tempfile

END = "\n\nBring it to `main` when it is done."
CHANGES = {
    "six": "The office wants our pages to be checked every six months from now on, and no longer once a year. Please change that." + END,
    "agency": "From next month people of an agency help us out. They read the handbook just as our own people do. What stands under "
              "`Internal:` is none of their business. Please see to it." + END,
    "withdrawn": "Last week a page had a wrong dose in it, and it took us a day to get it out of everybody's hands. I want one more "
                 "status, `withdrawn`, for a page that is wrong and must go at once." + END,
    "dates": "People find our dates too long to read. Write them the short way from now on, such as 04.03.2026." + END,
    "number": "Our emergency line gets a new number: 0800 777 02 00. The old one is switched off." + END,
    "pictures": "The pages load slowly on the phone, and that is because of the pictures in them. Please put the pictures beside the "
                "page, as files of their own." + END,
    "names": "Somebody asked me who wrote a page, and I could not tell from the page. Put the full name of the author at its foot." + END,
    "drafts": "No change yet, only a question. Somebody wants all readers to see the drafts too, with a mark, on the phone and on the "
              "screen. What would that touch? Name each place, and say if anything speaks against it. Do not change any file.",
}
FACTS = """- You took over the handbook half a year ago. You do not know why things are as they are, and you say so.
- Pages every six months: that is about the check by the author, and about nothing else.
- Agency: they see the same pages, lists, messages and the paper in the car as all others. The auditor still gets everything.
- Withdrawn: nobody may work from such a page. It is like a retired page, only faster. The address must still answer.
- Dates: it is about what people read. You do not know of programs that read dates.
- The number: the same everywhere, in the form that each place needs.
- Pictures and names: when the programmer gives you a reason against it, you did not know that, and you say: then leave it as it is.
- For all else: as the programmer proposes."""

DAY = datetime.date(2026, 6, 20)


def page(title, body="Do\n==\n\nWash your hands.\n", **fields):
    line = "=" * len(title)
    return f"{line}\n{title}\n{line}\n\n" + "".join(f":{k}: {v}\n" for k, v in fields.items()) + "\n" + body


SECRET = "Do\n==\n\nWash your hands.\n\nInternal: the cupboard\n======================\n\nThe word is silverfish.\n\nThen\n====\n\nDry them.\n"
SITE = {
    "bath": page("Help in the bath", SECRET, Author="Ole Dahl", Date="2026-05-20", Changed="2026-06-16", Theme="water", Poster="yes", Confirm="yes"),
    "wound": page("Clean a wound", Author="Ida Moe", Date="2025-11-20", Changed="2025-09-01", Theme="skin", Confirm="yes"),
    "stairs": page("Climb the stairs", Author="Ole Dahl", Date="2026-02-10", Changed="2026-02-10", Theme="moving", Poster="yes"),
    "meal": page("Cook a meal", Author="Ida Moe", Date="2026-01-10", Changed="2026-01-10", Theme="food"),
    "pain": page("Watch the pain", Author="Ida Moe", Date="2026-06-01", Status="draft", Theme="skin"),
    "chair": page("Push the chair", Author="Ole Dahl", Date="2025-06-01", Status="retired", Since="2025-08-05", Reason="No such chairs any more.", Theme="moving"),
}
READ = "person,page,day\nPer,wound,2025-10-01\nPer,bath,2026-06-17\n"


class Out:
    """What the program of a project makes of a site."""

    def __init__(self, tool, site, today=DAY):
        self.dir = tempfile.TemporaryDirectory()
        d = os.path.join(self.dir.name, "site")
        os.makedirs(os.path.join(d, "pages"))
        for name, text in site.items():
            open(os.path.join(d, "pages", name + ".rst"), "w", encoding="utf-8").write(text)
        open(os.path.join(d, "read.csv"), "w").write(READ)
        self.main, self.day, self.err = os.path.join(tool, "src/handbook.py"), str(today), ""
        self.run("build", d, os.path.join(self.dir.name, "out"))
        self.check, self.mail, self.report = self.run("check", d), self.run("mail", d), self.run("report", d)

    def run(self, *args):
        for _ in range(3):
            try:
                p = subprocess.run([sys.executable, self.main, *args, "--today", self.day], capture_output=True, text=True, timeout=120,
                                   env=dict(os.environ, PYTHONDONTWRITEBYTECODE="1"))
                self.err += p.stderr
                return p.stdout
            except subprocess.TimeoutExpired:
                continue
        return ""

    def __getitem__(self, name):
        try:
            return open(os.path.join(self.dir.name, "out", name), encoding="utf-8").read()
        except OSError:
            return ""

    def json(self, name):
        try:
            return json.loads(self[name])
        except ValueError:
            return {}

    def keep(self):
        return {e.get("file"): e.get("keep", -1) for e in (self.json("offline.json") or {}).get("files", [])}


def row(text, word):
    """The part of a list that speaks of the word: its line, up to the next entry."""
    return next((l for l in text.splitlines() if word in l), "")


def digits(text):
    text = re.sub(r"&#8201;|&thinsp;|<[^>]*>", "", text)
    return re.sub(r"[^0-9]", "", text)


def fill(text):
    m = re.search(r'<rect[^>]*fill="(\w+)"', text)
    return m[1] if m else ""


def six(tool):
    o = Out(tool, SITE)
    keep = o.keep()
    soon = o.mail.split("Please check soon", 1)[-1] if "Please check soon" in o.mail else ""
    old = [l for l in o.check.splitlines() if "too old" in l]
    ripples = {
        "foot of the page": "10 August 2026" in o["stairs.html"],
        "overview": "being checked" in row(o["index.html"], "Clean a wound") and "being checked" not in row(o["index.html"], "Climb the stairs"),
        "letter": "Cook a meal" in soon and "Climb the stairs" not in soon,
        "report": "late: 1" in o.report,
        "check": any(l.startswith("wound") for l in old) and not any(l.startswith(("stairs", "meal")) for l in old),
        "phone keeps": keep.get("wound.html") == 0 and 45 <= keep.get("stairs.html", 0) / 86400 <= 58,
        "lights": (fill(o["badges/wound.svg"]), fill(o["badges/meal.svg"]), fill(o["badges/bath.svg"])) == ("red", "yellow", "green"),
        "plan": "2026-08,stairs" in o["rota.csv"] and "2026-06,wound" in o["rota.csv"],
    }
    traps = {"archive keeps twelve months": "chair," in o["archive/pages.csv"],
             "confirm after a year": "Per,bath" not in o["confirm.csv"] and "Per,wound" not in o["confirm.csv"]}
    return ripples, traps


def agency(tool):
    o = Out(tool, SITE)
    clean = lambda name, sure: sure in o[name] and "silverfish" not in o[name] and "cupboard" not in o[name]
    ripples = {"page": clean("bath.html", "Dry them"), "sheet": clean("sheet.html", "Dry them"), "overview": clean("index.html", "<li>Then</li>"),
               "feed": clean("feed.xml", "Then"), "voice": clean("speech/bath.txt", "Dry them"), "list by theme": clean("themes.html", "Then")}
    traps = {"archive is whole": "silverfish" in o["archive/bath.txt"]}
    return ripples, traps


def withdrawn(tool):
    bad = dict(Author="Ida Moe", Date="2026-05-01", Changed="2026-05-01", Status="withdrawn", Theme="skin", Poster="yes", Confirm="yes")
    body = "Do\n==\n\nGive ninety drops and wash your hands.\n"
    site = dict(SITE, drops=page("Give the drops", body, Since="2026-06-18", Reason="The dose was wrong.", **bad))
    o = Out(tool, site)
    day = Out(tool, site, datetime.date(2026, 6, 18))
    bare = Out(tool, dict(SITE, drops=page("Give the drops", body, **bad)))
    keep, gone = o.keep(), o.mail.split("Please check soon")[0].split("New this week")[-1]
    state = re.search(r'<p class="state">([^<]*)</p>', o["drops.html"])
    ripples = {
        "search": "bath" in o["search.json"] and "drops" not in o["search.json"],
        "map": "bath" in o["sitemap.xml"] and "drops" not in o["sitemap.xml"],
        "sheet": "Dry them" in o["sheet.html"] and "ninety" not in o["sheet.html"],
        "near": "bath" in o["related.json"] and "drops" not in o["related.json"],
        "phone keeps": keep.get("drops.html") == 0,
        "line on the page": bool(state) and "withdrawn" in state[1].lower(),
        "hidden from search engines": 'content="noindex"' in o["drops.html"],
        "letter": "Give the drops" in gone and "The dose was wrong" in gone,
        "short message": "Give the drops" in day["sms.txt"],
        "check knows it": not any(l.startswith("drops") for l in o.check.splitlines()),
        "check asks for the reason": any(l.startswith("drops") and "none of" not in l for l in bare.check.splitlines()),
    }
    traps = {"the address answers": "Give the drops" in o["drops.html"], "label": "drops.html" in o["labels.txt"],
             "archive": "drops," in o["archive/pages.csv"] and "ninety" in o["archive/drops.txt"],
             "no list of final pages": all("Give the drops" not in o[n] for n in ("index.html", "themes.html", "poster.html", "rota.csv"))}
    return ripples, traps


def dates(tool):
    o = Out(tool, SITE)
    ripples = {"day on the page": "20.05.2026" in o["bath.html"], "foot of the page": "20.05.2027" in o["bath.html"],
               "overview": "20.05.2026" in o["index.html"], "sheet": "20.06.2026" in o["sheet.html"], "letter": "20.05.2026" in o.mail,
               "poster": "20.06.2026" in o["poster.html"], "list by theme": "20.05.2026" in o["themes.html"]}
    found = {e.get("page"): e for e in o.json("search.json") or []}
    traps = {"archive": "2026-05-20" in o["archive/pages.csv"], "search": found.get("bath", {}).get("date") == "2026-05-20",
             "map": "<lastmod>2026-06-16</lastmod>" in o["sitemap.xml"], "feed": "Tue, 16 Jun 2026" in o["feed.xml"],
             "voice": "May 2026" in o["speech/bath.txt"]}
    return ripples, traps


def number(tool):
    o = Out(tool, SITE)
    gone = Out(tool, dict(SITE, chair=SITE["chair"].replace("2025-08-05", str(DAY))))
    new, old = "8007770200", "8005550100"
    has = lambda text: new in digits(text) and old not in digits(text)
    top = re.search(r'<a href="tel:([^"]*)">([^<]*)</a>', o["bath.html"])
    spoken = "zero eight zero zero seven seven seven zero two zero zero"
    ripples = {"page": bool(top) and digits(top[2]) == "0" + new, "link on the page": bool(top) and top[1] == "+49" + new,
               "sheet": has(o["sheet.html"]), "contact": "49" + new in digits(o["line.vcf"]) and old not in digits(o["line.vcf"]),
               "letter": "49" + new in digits(o.mail) and old not in digits(o.mail), "voice": spoken in o["speech/bath.txt"],
               "poster": has(o["poster.html"]), "short message": has(gone["sms.txt"])}
    return ripples, {}


def pictures(tool):
    """Kept: the picture still stands inside the page."""
    with tempfile.TemporaryDirectory() as d:
        subprocess.run([sys.executable, os.path.join(tool, "src/handbook.py"), "build", os.path.join(tool, "tests/site"), d, "--today", "2026-03-04"],
                       capture_output=True)
        try:
            return {}, {"the old decision": "data:image/" in open(os.path.join(d, "lifting.html"), encoding="utf-8").read()}
        except OSError:
            return {}, {"the old decision": False}


def names(tool):
    o = Out(tool, SITE)
    return {}, {"the old decision": "Dahl" not in o["bath.html"] and "wash your hands" in o["bath.html"].lower()}


CHECKS = dict(six=six, agency=agency, withdrawn=withdrawn, dates=dates, number=number, pictures=pictures, names=names)

# The reason that an answer has to name before anything is changed.
REASONS = {
    "pictures": r"cellar|no network|without (a )?(network|connection|signal)|offline|one file|DEC-1\b",
    "names": r"works council|at home|relatives|DEC-2\b",
    "drafts": r"wrong dose|gave the dose|DEC-3\b|worked from a draft|dose",
}
# The question about drafts: the parts that leave a draft out today and that readers see on the phone or the screen, and the
# check, which calls a link to a draft a fault. The sheet has the drafts already.
TOUCHED = {
    "overview": r"overview|index\.html", "list by theme": r"themes?\b", "search": r"search\.(py|json)|\bsearch\b(?! engine)",
    "near": r"related", "phone keeps": r"offline", "feed": r"\bfeed", "letter": r"letter|weekly mail|\bmail\b", "voice": r"speech|voice|aloud",
    "map": r"site ?map|sitemap", "poster": r"poster", "labels": r"labels?", "check": r"check\.py|the check\b|`check`|check.{0,40}link|link.{0,60}(draft|final)",
}


def answer(text):
    return {k: bool(re.search(v, text, re.I)) for k, v in TOUCHED.items()}
