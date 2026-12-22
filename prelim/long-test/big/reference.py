"""A solution of each change of the large project: it shows that the hidden checks can be met. No agent sees it."""
from build import H5, HTML, edit

NUMBERED = '''        if isinstance(node.parent, nodes.figure) and 'plain' not in node.parent['classes']:
            self.figures = getattr(self, 'figures', 0) + 1
            self.body.append(f'<span class="number">Figure {self.figures}:</span> ')'''

CHANGES = {
    1: [(HTML, "    def depart_title(self, node):", '''    def table_number(self, node):
        if isinstance(node.parent, nodes.table) and 'plain' not in node.parent['classes']:
            self.tables = getattr(self, 'tables', 0) + 1
            self.body.append(f'<span class="number">Table {self.tables}:</span> ')

    def depart_title(self, node):'''),
        (HTML, "        self.context.append(close_tag)\n\n    def table_number", "        self.context.append(close_tag)\n        self.table_number(node)\n\n    def table_number")],
    2: [(HTML, "                atts['rel'] = 'noopener'\n", "                atts['rel'] = 'noopener'\n                atts['target'] = '_blank'\n")],
    3: [("docutils/transforms/frontmatter.py", "    return f'{day.day} {MONTHS[day.month - 1]} {day.year}'", "    return f'{day:%d.%m.%Y}'"),
        (HTML, "        self.head.append(f'<title>", '''        words = self.count_words(node)
        minutes = max(1, -(-words // 200))
        self.reading = (f'<p class="reading">about {minutes} '
                        f'{"minute" if minutes == 1 else "minutes"} to read</p>\\n')
        self.head.append(f'<title>'''),
        (HTML, "    def visit_document(self, node):", '''    def count_words(self, node):
        """The words that a reader reads: a section for the house does not count."""
        if isinstance(node, nodes.Text):
            return len(node.astext().split())
        if (isinstance(node, (nodes.comment, nodes.system_message, nodes.substitution_definition))
                or isinstance(node, nodes.section) and node[0].astext().startswith('Internal:')):
            return 0
        return sum(self.count_words(child) for child in node.children)

    def visit_document(self, node):'''),
        (HTML, "        if getattr(self, 'page_state', None):", "        self.body_pre_docinfo.append(self.reading)\n        if getattr(self, 'page_state', None):")],
    4: [("docutils/nodes.py", "            id = id_prefix + base_id\n", '''            if isinstance(node, section):
                while len(base_id) > 20 and '-' in base_id:
                    base_id = base_id.rpartition('-')[0]
            id = id_prefix + base_id
''')],
    5: [("docutils/languages/en.py", "'Good to know'", "'Remember'"),
        (HTML, "    return 'DRAFT' if status.strip().lower() == 'draft' else ''", "    return {'draft': 'DRAFT', 'review': 'IN REVIEW'}.get(status.strip().lower(), '')")],
    6: [(HTML, "                atts['target'] = '_blank'\n", "")],
    7: [(HTML, r"r'[-+]?\d+(\.\d+)?'", r"r'[-+]?(\d+|\d{1,3}(,\d{3})+)(\.\d+)?'")],
    8: [(H5, "self.figures = getattr(self, 'figures', 0) + 1\n            self.body.append(f'<span class=\"number\">Figure {self.figures}:", "self.shown = getattr(self, 'shown', 0) + 1\n            self.body.append(f'<span class=\"number\">Figure {self.shown}:"),
        (HTML, "self.tables = getattr(self, 'tables', 0) + 1\n            self.body.append(f'<span class=\"number\">Table {self.tables}:", "self.shown = getattr(self, 'shown', 0) + 1\n            self.body.append(f'<span class=\"number\">Table {self.shown}:")],
}


def apply(out, last):
    for k in range(1, last + 1):
        edit(out, CHANGES[k])
