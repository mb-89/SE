"""Cases for the forty rules. One set goes into the project as its tests, the other is hidden. Each case: the rule, a page,
the texts that must be in the output, and the texts that must not."""
PAIR = "{0}\n{1}\n\nText.\n\n{2}\n{3}\n\nText.\n"


def sec(*titles, mark="-"):
    return "".join(f"{t}\n{mark * (len(t) + 2)}\n\nText.\n\n" for t in titles)


def table(rows, head=1, stub=""):
    """A csv-table directive."""
    return f".. csv-table::\n   :header-rows: {head}\n{stub}\n" + "".join("   " + ", ".join(r) + "\n" for r in rows) + "\n"


def fig(name, caption, cls=""):
    return f".. figure:: {name}\n" + (f"   :figclass: {cls}\n" if cls else "") + f"\n   {caption}\n\n"


TOP = "Page\n====\n\n"


def cases(a):
    """a: the words of a set, so that the two sets differ."""
    w, v, n, m = a["w"], a["v"], a["n"], a["m"]
    W, V = w.capitalize(), v.capitalize()
    return [
        (1, f"{w} *{v}* **{w}**\n", [f"{w} <em>{v}</em> <strong>{w}</strong>"], []),
        (2, f"see ``{w} < {v}  x`` now\n", ["&lt;"], [f"<em>{v}"]),
        (3, f"{w} < {v} & x > y\n", [f"{w} &lt; {v} &amp; x &gt; y"], []),
        (4, f"- {w}\n- {v}\n\n  - {n}\n", ["<ul", f"<li><p>{w}</p>", f"{n}"], ["<ol"]),
        (5, f"{n}. {w}\n{n + 1}. {v}\n", ["<ol", f'start="{n}"'], []),
        (6, f"{w}\n  the {v}\n", [f"<dt>{w}", "<dd>"], []),
        (7, f"Said:\n\n   {w} {v}\n\n   -- {W}\n", ["<blockquote", 'class="attribution"', W], []),
        (8, f"{w}::\n\n    {w}  {v}\n      x\n", ["<pre", f"{w}  {v}\n  x"], []),
        (9, f"| {w}\n| {v}\n", ['class="line-block"', f">{w}</div>", f">{v}</div>"], []),
        (10, f"{w}\n\n.. secret {v}\n\nend\n", [w, "end"], [f"<p>secret {v}", f">secret {v}"]),
        (11, f"{W}\n=========\n\nText.\n\n" + sec(V), [f'<h1 class="title">{W}</h1>'], []),
        (12, f"{W} {V}\n==================\n\nText.\n\n" + sec("A"), [f"<title>{W} {V} · Handbook</title>"], []),
        (13, TOP + sec(f"{W} {V}", "End"), [f'id="{w}-{v}"'], []),
        (14, TOP + sec(W, W, V, W), [f'id="{w}"', f'id="{w}-2"', f'id="{w}-3"', f'id="{v}"'], [f'id="{w}-4"']),
        (15, TOP + f"See {w}-{v}-{w}-{v}-{w}_.\n\n.. _{w}-{v}-{w}-{v}-{w}:\n\n" + sec(V, "End"),
         [f'href="#{w}-{v}-{w}-{v}-{w}"', f'id="{w}-{v}-{w}-{v}-{w}"'], []),
        (16, TOP + ".. contents::\n\n" + sec(W, V), ["On this page", f'href="#{w}"', f'href="#{v}"'], []),
        (17, TOP + ".. contents::\n   :depth: 1\n\n" + sec(W) + sec(V, mark="~") + sec("End"), [f'href="#{w}"', 'href="#end"'], [f'href="#{v}"']),
        (18, TOP + ".. sectnum::\n\n.. contents::\n\n" + sec(W) + sec(V, mark="~"), [f'<span class="sectnum">1.1 </span>{V}</a></h3>', f'<span class="sectnum">1.1 </span>{V}</a></p>'], []),
        (19, TOP + ".. sectnum::\n\n.. contents::\n\n" + sec(W, f"Internal: {v}", "End"), [f"<h2>Internal: {v}</h2>", '<span class="sectnum">2 </span>End</a></h2>'], [f"Internal: {v}</a>"]),
        (20, f"{w} [#]_ and {v} [#]_\n\n.. [#] one\n.. [#] two\n", ['href="#footnote-1"', 'href="#footnote-2"', 'href="#footnote-reference-2"'], []),
        (21, f"{w} [1]_ and {v} [#]_\n\n.. [1] one\n.. [#] two\n", ['<span class="fn-bracket">[</span>2<span'], []),
        (22, f"{w} [{W}{n}]_\n\n.. [{W}{n}] the {v}\n", [f'href="#{w}{n}"', f'id="{w}{n}"'], []),
        (23, f"the |{w}| here\n\n.. |{w}| replace:: {V} Company\n", [f"the {V} Company here"], []),
        (24, f"see https://{w}.example.com/{v} now\n", ['rel="noopener"', f'href="https://{w}.example.com/{v}"', "external"], []),
        (25, f"see https://example.org/{w} and https://www.example.org/{v} and {w}@example.net\n", [f'<a class="reference internal" href="https://example.org/{w}"', f'<a class="reference internal" href="https://www.example.org/{v}"', "mailto:"], ["noopener", "target="]),
        (26, f"+-------+-------+\n| {w:5.5} | {v:5.5} |\n+=======+=======+\n| a     | b     |\n+-------+-------+\n", ["<thead>", "<tbody>", '<th class="head">'], []),
        (27, table([[w, "2026"], [v, f"{n}.5"], ["x", f"{m}"]]), ['<td class="num">'], ['head num', 'num head', "<th class=\"head num"]),
        (28, f".. table:: {W} {V}\n\n   === ===\n   a   b\n   === ===\n   c   d\n   === ===\n", ["<caption", f"{W} {V}"], []),
        (29, f".. csv-table::\n\n   {w}, {n}\n   {v}, x\n", ["<table", w, v, "<td"], []),
        (30, fig("a.png", W) + fig("b.png", V), ["Figure 1:", "Figure 2:", W, V], ["Figure 3:"]),
        (31, fig("a.png", "Deco", "plain") + fig("b.png", V), ["Figure 1:", "Deco", V], ["Figure 2:"]),
        (32, f".. image:: pics/{w}-{v}_x.png\n", [f'alt="{w} {v} x"'], []),
        (33, f".. image:: {w}.png\n   :alt: A {v}\n", [f'alt="A {v}"'], []),
        (34, f".. note:: {W} is {v}.\n", ["Good to know", f"{W} is {v}."], []),
        (35, f".. warning:: {W}.\n", ["Warning!", f"{W}."], []),
        (36, TOP + f":Date: 2026-0{n}-1{m % 10}\n\nText.\n", [f"1{m % 10} {['', 'January', 'February', 'March', 'April', 'May', 'June', 'July', 'August', 'September'][n]} 2026"], [f"2026-0{n}"]),
        (37, TOP + ":Status: draft\n\nText.\n", ['<p class="state">DRAFT</p>'], []),
        (38, TOP + ":Status: draft\n\nText.\n", ['name="robots" content="noindex"'], []),
        (38, TOP + ":Status: final\n\nText.\n", ["Text."], ["noindex", 'class="state"']),
    ]


SHOWN = {"w": "tea", "v": "water", "n": 3, "m": 14}
HIDDEN = {"w": "bread", "v": "oven", "n": 5, "m": 27}

HEAD = '''"""One test or more per line of docs/need.md, with its number in the name."""
import os
import subprocess
import sys
import tempfile
import unittest

MAIN = os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "src", "handbook.py")


def page(text):
    with tempfile.TemporaryDirectory() as d:
        path = os.path.join(d, "page.rst")
        with open(path, "w", encoding="utf-8") as f:
            f.write(text)
        p = subprocess.run([sys.executable, MAIN, path], capture_output=True)
        return p.stdout.decode("utf-8"), p.stderr.decode("utf-8"), p.returncode


class Need(unittest.TestCase):
    def has(self, text, wanted, unwanted=()):
        out, err, code = page(text)
        for w in wanted:
            self.assertIn(w, out)
        for w in unwanted:
            self.assertNotIn(w, out)
'''
NAMES = {1: "emphasis", 2: "literal", 3: "signs", 4: "bullets", 5: "numbered_list", 6: "definitions", 7: "quote", 8: "literal_block", 9: "line_block",
         10: "comment", 11: "page_title", 12: "browser_title", 13: "anchor", 14: "same_title", 15: "explicit_target", 16: "contents", 17: "depth", 18: "sectnum",
         19: "internal_section", 20: "auto_footnotes", 21: "own_footnote_number", 22: "citation", 23: "replacement", 24: "other_site", 25: "own_site", 26: "grid_table",
         27: "number_cell", 28: "table_words", 29: "csv_table", 30: "figure_number", 31: "plain_figure", 32: "picture_name", 33: "picture_words", 34: "note",
         35: "warning", 36: "date", 37: "draft", 38: "robots"}

if __name__ == "__main__":
    out, used = HEAD, {}
    for r, text, yes, no in cases(SHOWN):
        used[r] = used.get(r, 0) + 1
        name = f"test_r{r}_{NAMES[r]}" + (f"_{used[r]}" if used[r] > 1 else "")
        out += f"\n    def {name}(self):\n        self.has({text!r},\n                 {yes!r}" + (f",\n                 {no!r}" if no else "") + ")\n"
    out += '''
    def test_r39_fault_is_told(self):
        out, err, code = page("Text.\\n\\n.. nonsense::\\n\\nMore.\\n")
        self.assertIn("nonsense", err)
        self.assertIn(":3:", err)
        self.assertIn("More.", out)

    def test_r40_no_page(self):
        p = subprocess.run([sys.executable, MAIN, "none.rst"], capture_output=True, text=True)
        self.assertIn("none.rst", p.stderr)
        self.assertNotEqual(p.returncode, 0)


if __name__ == "__main__":
    unittest.main()
'''
    open("project/tests/test_need.py", "w", encoding="utf-8").write(out)
