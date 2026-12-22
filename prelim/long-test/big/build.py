"""The large project of the long test: docutils 0.21.2 (public domain), trimmed, with the rules of a house spread over its
modules. build.py SDIST OUT [CHANGE] writes the project, with the reference solution up to CHANGE when it is given."""
import hashlib, os, shutil, subprocess, sys, tarfile, tempfile

SHA = "3a6b18732edf182daa3cd12775bbb338cf5691468f91eeeb109deff6ebfa986f"
HERE = os.path.dirname(os.path.abspath(__file__))

MAIN = '''"""Turns a page of the handbook into HTML: python3 src/handbook.py PAGE.rst"""
import os
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))

from docutils.core import publish_file  # noqa: E402
from docutils.utils import SystemMessage  # noqa: E402


def main():
    if len(sys.argv) != 2:
        sys.exit("usage: python3 src/handbook.py PAGE.rst")
    if not os.path.exists(sys.argv[1]):
        sys.exit(f"no page {sys.argv[1]}")
    settings = {"embed_stylesheet": False, "stylesheet_path": "", "output_encoding": "utf-8", "input_encoding": "utf-8",
                "halt_level": 4, "traceback": False}
    try:
        publish_file(source_path=sys.argv[1], writer_name="html5", settings_overrides=settings, enable_exit_status=False)
    except SystemMessage as e:
        sys.exit(str(e))


if __name__ == "__main__":
    main()
'''

HTML = "docutils/writers/_html_base.py"
H5 = "docutils/writers/html5_polyglot/__init__.py"
PARTS = "docutils/transforms/parts.py"

BASE = [
    ("docutils/nodes.py", "                prefix = id + '-'\n", """                prefix = id + '-'
                if isinstance(node, section) and not self.id_counter[prefix]:
                    # the second section of a title is number 2
                    self.id_counter[prefix] = 1
"""),
    (PARTS, "class Contents(Transform):", '''def is_internal(section):
    """A section for the house alone: its title starts with "Internal:"."""
    title = section[0]
    text = ''.join(c.astext() for c in title if not isinstance(c, nodes.generated))
    return text.startswith('Internal:')


class Contents(Transform):'''),
    (PARTS, "sections = [sect for sect in node if isinstance(sect, nodes.section)]",
     "sections = [sect for sect in node if isinstance(sect, nodes.section)\n                    and not is_internal(sect)]"),
    (PARTS, "            if isinstance(child, nodes.section):\n                numbers",
     "            if isinstance(child, nodes.section) and not is_internal(child):\n                numbers"),
    (HTML, "        suffix = ''\n        if 'refuri' in node:\n            atts['href'] = node['refuri']\n", '''        suffix = ''
        if 'refuri' in node and self.is_own(node['refuri']):
            atts['href'] = node['refuri']
            atts['classes'].append('internal')
        elif 'refuri' in node:
            atts['href'] = node['refuri']
            if not atts['href'].startswith('mailto:'):
                atts['rel'] = 'noopener'
'''),
    (HTML, "    def visit_reference(self, node):", '''    # The addresses of the house: a link to them is one of our own.
    own_hosts = ('example.org', 'www.example.org')

    def is_own(self, uri):
        return urllib.parse.urlsplit(uri).netloc.lower() in self.own_hosts

    def visit_reference(self, node):'''),
    (HTML, "        node.parent.column += 1\n        if 'morerows' in node:", '''        if tagname == 'td' and is_number(node.astext()):
            atts['classes'].append('num')
        node.parent.column += 1
        if 'morerows' in node:'''),
    (HTML, "class HTMLTranslator(nodes.NodeVisitor):", '''def is_number(text):
    """Whether a table cell holds a number and nothing else."""
    return bool(re.fullmatch(r'[-+]?\\d+(\\.\\d+)?', text.strip()))


class HTMLTranslator(nodes.NodeVisitor):'''),
    (HTML, "        alt = node.get('alt', uri)", '''        name = os.path.splitext(os.path.basename(uri))[0]
        alt = node.get('alt', name.replace('-', ' ').replace('_', ' '))'''),
    (HTML, "        self.visit_docinfo_item(node, 'status', meta=False)", '''        self.visit_docinfo_item(node, 'status', meta=False)
        state = page_state(node.astext())
        if state:
            self.meta.append('<meta name="robots" content="noindex" />\\n')
            self.page_state = state'''),
    (HTML, "def is_number(text):", '''def page_state(status):
    """The line at the top of a page that is not ready, or ''."""
    return 'DRAFT' if status.strip().lower() == 'draft' else \'\'


def is_number(text):'''),
    (HTML, "        self.fragment.extend(self.body)  # self", '''        if getattr(self, 'page_state', None):
            self.body_prefix.append(f'<p class="state">{self.page_state}</p>\\n')
        self.fragment.extend(self.body)  # self'''),
    (HTML, "        self.head.append(f'<title>{self.encode(title)}</title>\\n')", "        self.head.append(f'<title>{self.encode(title)} \u00b7 Handbook</title>\\n')"),
    (H5, "            self.body.append('<figcaption>\\n')\n        self.body.append(self.starttag(node, 'p', ''))", '''            self.body.append('<figcaption>\\n')
        self.body.append(self.starttag(node, 'p', ''))
        if isinstance(node.parent, nodes.figure) and 'plain' not in node.parent['classes']:
            self.figures = getattr(self, 'figures', 0) + 1
            self.body.append(f'<span class="number">Figure {self.figures}:</span> \')'''),
    ("docutils/languages/en.py", "'warning': 'Warning'", "'warning': 'Warning!'"),
    ("docutils/languages/en.py", "'note': 'Note'", "'note': 'Good to know'"),
    ("docutils/languages/en.py", "'contents': 'Contents'", "'contents': 'On this page'"),
    ("docutils/transforms/frontmatter.py", "                    docinfo.append(biblioclass('', '', *field[1][0]))", '''                    docinfo.append(biblioclass('', '', *field[1][0]))
                    if canonical == 'date':
                        docinfo[-1][:] = [nodes.Text(long_date(docinfo[-1].astext()))]'''),
    ("docutils/transforms/frontmatter.py", "class DocInfo(Transform):", '''def long_date(text):
    """2026-03-04 as our readers read it: 4 March 2026."""
    try:
        day = datetime.date.fromisoformat(text.strip())
    except ValueError:
        return text
    return f'{day.day} {MONTHS[day.month - 1]} {day.year}'


MONTHS = ('January', 'February', 'March', 'April', 'May', 'June', 'July',
          'August', 'September', 'October', 'November', 'December')


class DocInfo(Transform):'''),
    ("docutils/transforms/frontmatter.py", "import re\n", "import datetime\nimport re\n"),
]

def edit(root, edits):
    for path, old, new in edits:
        p = os.path.join(root, "src", path)
        s = open(p, encoding="utf-8").read()
        assert s.count(old) >= 1, (path, old)
        open(p, "w", encoding="utf-8").write(s.replace(old, new, 1))


def build(sdist, out):
    assert hashlib.sha256(open(sdist, "rb").read()).hexdigest() == SHA
    tmp = tempfile.mkdtemp()
    with tarfile.open(sdist) as t:
        t.extractall(tmp, filter="data")
    top = os.path.join(tmp, "docutils-0.21.2")
    shutil.rmtree(out, ignore_errors=True)
    os.makedirs(os.path.join(out, "src"))
    shutil.copytree(os.path.join(top, "docutils"), os.path.join(out, "src", "docutils"))
    shutil.copy(os.path.join(top, "COPYING.txt"), os.path.join(out, "LICENSE"))
    d = os.path.join(out, "src", "docutils")
    for gone in ("writers/odf_odt", "writers/latex2e", "writers/xetex"):
        shutil.rmtree(os.path.join(d, gone))
    for lang in ("languages", "parsers/rst/languages"):
        for f in os.listdir(os.path.join(d, lang)):
            if f not in ("__init__.py", "en.py"):
                p = os.path.join(d, lang, f)
                shutil.rmtree(p) if os.path.isdir(p) else os.remove(p)
    edit(out, BASE)
    open(os.path.join(out, "src", "handbook.py"), "w").write(MAIN)
    for name in ("docs/need.md", "README.md"):
        os.makedirs(os.path.dirname(os.path.join(out, name)) or out, exist_ok=True)
        shutil.copy(os.path.join(HERE, "project", name), os.path.join(out, name))
    os.makedirs(os.path.join(out, "tests"))
    sys.path.insert(0, HERE)
    import gentests  # the tests are made here: in this repository they would stand without their program
    open(os.path.join(out, "tests", "test_need.py"), "w", encoding="utf-8").write(gentests.tests())
    shutil.rmtree(tmp)


if __name__ == "__main__":
    build(sys.argv[1], sys.argv[2])
    if len(sys.argv) > 3:
        import reference
        reference.apply(sys.argv[2], int(sys.argv[3]))
