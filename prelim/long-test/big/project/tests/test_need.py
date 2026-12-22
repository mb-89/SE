"""One test or more per line of docs/need.md, with its number in the name."""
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

    def test_r1_emphasis(self):
        self.has('tea *water* **tea**\n',
                 ['tea <em>water</em> <strong>tea</strong>'])

    def test_r2_literal(self):
        self.has('see ``tea < water  x`` now\n',
                 ['&lt;'],
                 ['<em>water'])

    def test_r3_signs(self):
        self.has('tea < water & x > y\n',
                 ['tea &lt; water &amp; x &gt; y'])

    def test_r4_bullets(self):
        self.has('- tea\n- water\n\n  - 3\n',
                 ['<ul', '<li><p>tea</p>', '3'],
                 ['<ol'])

    def test_r5_numbered_list(self):
        self.has('3. tea\n4. water\n',
                 ['<ol', 'start="3"'])

    def test_r6_definitions(self):
        self.has('tea\n  the water\n',
                 ['<dt>tea', '<dd>'])

    def test_r7_quote(self):
        self.has('Said:\n\n   tea water\n\n   -- Tea\n',
                 ['<blockquote', 'class="attribution"', 'Tea'])

    def test_r8_literal_block(self):
        self.has('tea::\n\n    tea  water\n      x\n',
                 ['<pre', 'tea  water\n  x'])

    def test_r9_line_block(self):
        self.has('| tea\n| water\n',
                 ['class="line-block"', '>tea</div>', '>water</div>'])

    def test_r10_comment(self):
        self.has('tea\n\n.. secret water\n\nend\n',
                 ['tea', 'end'],
                 ['<p>secret water', '>secret water'])

    def test_r11_page_title(self):
        self.has('Tea\n=========\n\nText.\n\nWater\n-------\n\nText.\n\n',
                 ['<h1 class="title">Tea</h1>'])

    def test_r12_browser_title(self):
        self.has('Tea Water\n==================\n\nText.\n\nA\n---\n\nText.\n\n',
                 ['<title>Tea Water · Handbook</title>'])

    def test_r13_anchor(self):
        self.has('Page\n====\n\nTea Water\n-----------\n\nText.\n\nEnd\n-----\n\nText.\n\n',
                 ['id="tea-water"'])

    def test_r14_same_title(self):
        self.has('Page\n====\n\nTea\n-----\n\nText.\n\nTea\n-----\n\nText.\n\nWater\n-------\n\nText.\n\nTea\n-----\n\nText.\n\n',
                 ['id="tea"', 'id="tea-2"', 'id="tea-3"', 'id="water"'],
                 ['id="tea-4"'])

    def test_r15_explicit_target(self):
        self.has('Page\n====\n\nSee tea-water-tea-water-tea_.\n\n.. _tea-water-tea-water-tea:\n\nWater\n-------\n\nText.\n\nEnd\n-----\n\nText.\n\n',
                 ['href="#tea-water-tea-water-tea"', 'id="tea-water-tea-water-tea"'])

    def test_r16_contents(self):
        self.has('Page\n====\n\n.. contents::\n\nTea\n-----\n\nText.\n\nWater\n-------\n\nText.\n\n',
                 ['On this page', 'href="#tea"', 'href="#water"'])

    def test_r17_depth(self):
        self.has('Page\n====\n\n.. contents::\n   :depth: 1\n\nTea\n-----\n\nText.\n\nWater\n~~~~~~~\n\nText.\n\nEnd\n-----\n\nText.\n\n',
                 ['href="#tea"', 'href="#end"'],
                 ['href="#water"'])

    def test_r18_sectnum(self):
        self.has('Page\n====\n\n.. sectnum::\n\n.. contents::\n\nTea\n-----\n\nText.\n\nWater\n~~~~~~~\n\nText.\n\n',
                 ['<span class="sectnum">1.1 </span>Water</a></h3>', '<span class="sectnum">1.1 </span>Water</a></p>'])

    def test_r19_internal_section(self):
        self.has('Page\n====\n\n.. sectnum::\n\n.. contents::\n\nTea\n-----\n\nText.\n\nInternal: water\n-----------------\n\nText.\n\nEnd\n-----\n\nText.\n\n',
                 ['<h2>Internal: water</h2>', '<span class="sectnum">2 </span>End</a></h2>'],
                 ['Internal: water</a>'])

    def test_r20_auto_footnotes(self):
        self.has('tea [#]_ and water [#]_\n\n.. [#] one\n.. [#] two\n',
                 ['href="#footnote-1"', 'href="#footnote-2"', 'href="#footnote-reference-2"'])

    def test_r21_own_footnote_number(self):
        self.has('tea [1]_ and water [#]_\n\n.. [1] one\n.. [#] two\n',
                 ['<span class="fn-bracket">[</span>2<span'])

    def test_r22_citation(self):
        self.has('tea [Tea3]_\n\n.. [Tea3] the water\n',
                 ['href="#tea3"', 'id="tea3"'])

    def test_r23_replacement(self):
        self.has('the |tea| here\n\n.. |tea| replace:: Water Company\n',
                 ['the Water Company here'])

    def test_r24_other_site(self):
        self.has('see https://tea.example.com/water now\n',
                 ['rel="noopener"', 'href="https://tea.example.com/water"', 'external'])

    def test_r25_own_site(self):
        self.has('see https://example.org/tea and https://www.example.org/water and tea@example.net\n',
                 ['<a class="reference internal" href="https://example.org/tea"', '<a class="reference internal" href="https://www.example.org/water"', 'mailto:'],
                 ['noopener', 'target='])

    def test_r26_grid_table(self):
        self.has('+-------+-------+\n| tea   | water |\n+=======+=======+\n| a     | b     |\n+-------+-------+\n',
                 ['<thead>', '<tbody>', '<th class="head">'])

    def test_r27_number_cell(self):
        self.has('.. csv-table::\n   :header-rows: 1\n\n   tea, 2026\n   water, 3.5\n   x, 14\n\n',
                 ['<td class="num">'],
                 ['head num', 'num head', '<th class="head num'])

    def test_r28_table_words(self):
        self.has('.. table:: Tea Water\n\n   === ===\n   a   b\n   === ===\n   c   d\n   === ===\n',
                 ['<caption', 'Tea Water'])

    def test_r29_csv_table(self):
        self.has('.. csv-table::\n\n   tea, 3\n   water, x\n',
                 ['<table', 'tea', 'water', '<td'])

    def test_r30_figure_number(self):
        self.has('.. figure:: a.png\n\n   Tea\n\n.. figure:: b.png\n\n   Water\n\n',
                 ['Figure 1:', 'Figure 2:', 'Tea', 'Water'],
                 ['Figure 3:'])

    def test_r31_plain_figure(self):
        self.has('.. figure:: a.png\n   :figclass: plain\n\n   Deco\n\n.. figure:: b.png\n\n   Water\n\n',
                 ['Figure 1:', 'Deco', 'Water'],
                 ['Figure 2:'])

    def test_r32_picture_name(self):
        self.has('.. image:: pics/tea-water_x.png\n',
                 ['alt="tea water x"'])

    def test_r33_picture_words(self):
        self.has('.. image:: tea.png\n   :alt: A water\n',
                 ['alt="A water"'])

    def test_r34_note(self):
        self.has('.. note:: Tea is water.\n',
                 ['Good to know', 'Tea is water.'])

    def test_r35_warning(self):
        self.has('.. warning:: Tea.\n',
                 ['Warning!', 'Tea.'])

    def test_r36_date(self):
        self.has('Page\n====\n\n:Date: 2026-03-14\n\nText.\n',
                 ['14 March 2026'],
                 ['2026-03'])

    def test_r37_draft(self):
        self.has('Page\n====\n\n:Status: draft\n\nText.\n',
                 ['<p class="state">DRAFT</p>'])

    def test_r38_robots(self):
        self.has('Page\n====\n\n:Status: draft\n\nText.\n',
                 ['name="robots" content="noindex"'])

    def test_r38_robots_2(self):
        self.has('Page\n====\n\n:Status: final\n\nText.\n',
                 ['Text.'],
                 ['noindex', 'class="state"'])

    def test_r39_fault_is_told(self):
        out, err, code = page("Text.\n\n.. nonsense::\n\nMore.\n")
        self.assertIn("nonsense", err)
        self.assertIn(":3:", err)
        self.assertIn("More.", out)

    def test_r40_no_page(self):
        p = subprocess.run([sys.executable, MAIN, "none.rst"], capture_output=True, text=True)
        self.assertIn("none.rst", p.stderr)
        self.assertNotEqual(p.returncode, 0)


if __name__ == "__main__":
    unittest.main()
