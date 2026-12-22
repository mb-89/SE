"""Builds the project of the ripple test: build.py SDIST OUT records|bare|se. The program is the cut Docutils of ../big with
the house's own parts; the records stand in testdata/records.txt. bare leaves out the records and each word of them."""
import base64, os, re, shutil, sys

HERE = os.path.dirname(os.path.abspath(__file__))
BIG = os.path.join(HERE, "..", "big")
sys.path[:0] = [HERE, BIG]
DATA = os.path.join(HERE, "testdata")
PNG = base64.b64decode("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==")
# where the parts of the house stand: among the modules of Docutils, each with its kind. The first pilot had them in one folder
# of 560 lines, and the plain agent read them all at once.
PLACES = {
    "source": "readers/site", "pages": "writers/html5_polyglot/standalone", "overview": "writers/html5_polyglot/listing", "search": "readers/wordlist",
    "sitemap": "writers/addresses", "feed": "writers/rss", "sheet": "writers/onepage", "card": "writers/vcard", "archive": "utils/ledger",
    "letter": "writers/plaintext", "report": "utils/tally", "check": "parsers/rst/lint", "offline": "utils/cache", "badges": "writers/svg",
    "confirm": "readers/readers_list", "rota": "utils/schedule", "labels": "writers/labels", "speech": "writers/voice", "poster": "writers/wall",
    "sms": "writers/shorttext", "related": "transforms/nearness", "themes": "transforms/grouping"}


def place(text):
    """Puts the new place of each part into a text of the house: its imports and its paths."""
    for name, at in PLACES.items():
        text = text.replace(f"src/house/{name}.py", f"src/docutils/{at}.py")
        folder, _, new = at.rpartition("/")
        text = text.replace(f"from .{name} import", f"from docutils.{folder.replace('/', '.')}.{new} import")
    line = lambda m: "\n".join("from docutils.{} import {} as {}".format(*((PLACES[n].rpartition("/")[0].replace("/", ".")), PLACES[n].rpartition("/")[2], n))
                               for n in m[1].split(", "))
    return re.sub(r"^from \. import (.*)$", line, text, flags=re.M)


MODULES = """format: modules/1
module:
  - {name: docutils, folder: src/docutils, io: false, suite: tests/test_text.py, blocks: []}
"""
STEPS = """package model

uses: {
	usecases:     #Step & {name: "Use cases and reasons", owns: ["docs/usecases/", "docs/reasons/"]}
	requirements: #Step & {name: "Requirements", inputs: ["usecases"], owns: ["docs/requirements/"]}
	design:       #Step & {name: "Design", inputs: ["requirements"], owns: ["docs/design/"]}
	tests:        #Step & {name: "Tests", inputs: ["requirements"], owns: ["tests/"]}
	code:         #Step & {name: "Code", inputs: ["design", "tests"], owns: ["src/"]}
}
"""
README = """# The handbook of the house

Makes the pages of our handbook, and all that we draw from them: lists, the search, the letter, the sheet for the car, the
archive and more. A site is a folder with `pages/*.rst`; `tests/site` is a small one.

    python3 src/handbook.py build tests/site out
    python3 src/handbook.py check tests/site
    python3 src/handbook.py mail tests/site
    python3 src/handbook.py report tests/site
    python3 src/handbook.py PAGE.rst > PAGE.html

The text of a page goes through Docutils 0.21.2 (see `LICENSE`) in `src/docutils`, with parts of our own among
its modules. The tests run with `python3 -m unittest discover -s tests`.
"""
RECORDS = """
`docs/` says why the program is as it is. Each file is one item and names the items it comes from in `traces`:
`docs/usecases` what people do, `docs/reasons` what was decided and why, `docs/requirements` what must hold, and
`docs/design` which part does it. Code and tests name the items they serve.
"""


def records():
    """(id, kind, folder, traces, title, text) for each item."""
    out = []
    for block in open(os.path.join(DATA, "records.txt"), encoding="utf-8").read().strip().split("\n\n"):
        head, title, text = block.split("\n", 2)
        rid, kind, folder, *to = head.split()
        out.append((rid, kind, folder, [t for t in to if t != "-"], title, text.strip()))
    need = open(os.path.join(BIG, "project/docs/need.md"), encoding="utf-8").read()
    for n, line in re.findall(r"^- R(\d+) (.*)$", need, re.M):
        words, example = line.split(" | example: ", 1)
        if n == "19":
            words = "A section whose title starts with `Internal:` is for our own people: it is on the page, but it takes no number and is not in the contents"
        to = {"37": ["UC4"], "38": ["UC4", "DEC-3"], "19": ["UC7"], "24": ["UC2"], "36": ["UC2", "UC8"]}.get(n, ["UC2"])
        out.append((f"T{n}", "requirement", "requirements", to, f"The text of a page, rule {n}", f"{words}\n\nExample: {example}"))
    return out


def write(path, text):
    os.makedirs(os.path.dirname(path), exist_ok=True)
    open(path, "w", encoding="utf-8").write(text)


def build(sdist, out, way):
    big = load_big()
    big.build(sdist, out)
    shutil.rmtree(os.path.join(out, "docs"))
    text_tests = open(os.path.join(out, "tests/test_need.py"), encoding="utf-8").read()
    os.remove(os.path.join(out, "tests/test_need.py"))
    shutil.copy(os.path.join(DATA, "house/handbook.py"), os.path.join(out, "src/handbook.py"))
    for name, at in PLACES.items():
        write(os.path.join(out, "src/docutils", at + ".py"), place(open(os.path.join(DATA, "house/house", name + ".py"), encoding="utf-8").read()))
    shutil.copytree(os.path.join(DATA, "site"), os.path.join(out, "tests/site"))
    open(os.path.join(out, "tests/site/pages/bed.png"), "wb").write(PNG)
    house_tests = open(os.path.join(DATA, "test_house.txt"), encoding="utf-8").read()
    if way == "bare":
        house_tests = re.sub(r"^ *# serves: .*\n", "", house_tests, flags=re.M)
        text_tests = re.sub(r"def test_r\d+_", "def test_", text_tests)
        for n in range(2, 9):  # two rules can share a name now
            text_tests = text_tests.replace(f"_{n}(self)", f"_case_{n}(self)")
        for f in ["handbook.py"] + [f"docutils/{at}.py" for at in PLACES.values()]:
            p = os.path.join(out, "src", f)
            write(p, re.sub(r"^# serves: .*\n", "", open(p, encoding="utf-8").read(), flags=re.M))
        write(os.path.join(out, "README.md"), README)
    else:
        text_tests = re.sub(r"( +)def test_r(\d+)_", r"\1# serves: T\2\n\1def test_", text_tests)
        for rid, kind, folder, to, title, text in records():
            write(os.path.join(out, "docs", folder, rid + ".md"),
                  f"---\nid: {rid}\nkind: {kind}\ntraces: [{', '.join(to)}]\n---\n\n# {title}\n\n{place(text)}\n")
        write(os.path.join(out, "README.md"), README + RECORDS)
    text_tests = re.sub(r'\A""".*?"""', '"""What the text of a page becomes."""', text_tests, flags=re.S)
    write(os.path.join(out, "tests/test_text.py"), text_tests)
    write(os.path.join(out, "tests/test_house.py"), house_tests)
    if way == "se":
        write(os.path.join(out, "process/steps.cue"), STEPS)
        write(os.path.join(out, "modules.yaml"), MODULES)


def load_big():
    import importlib.util
    spec = importlib.util.spec_from_file_location("big_build", os.path.join(BIG, "build.py"))
    m = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(m)
    return m


if __name__ == "__main__":
    build(sys.argv[1], sys.argv[2], sys.argv[3])
