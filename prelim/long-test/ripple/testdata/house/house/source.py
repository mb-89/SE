"""Reads the pages of a site: pages/*.rst, each with its fields at the top."""
# serves: D1, R1
import datetime
import os
import re

from docutils import nodes
from docutils.core import publish_doctree

FIELD = re.compile(r"^:(\w+): *(.*)$", re.M)


class Page:
    def __init__(self, folder, file):
        self.folder, self.name = folder, file[:-4]
        with open(os.path.join(folder, file), encoding="utf-8") as f:
            self.text = f.read()
        self.fields = {k.lower(): v.strip() for k, v in FIELD.findall(self.text)}
        self.author = self.fields.get("author", "")
        self.status = self.fields.get("status", "final").lower()
        self.reason = self.fields.get("reason", "")
        self.checked = day(self.fields.get("date"))
        self.changed = day(self.fields.get("changed")) or self.checked
        self.since = day(self.fields.get("since"))
        self.tree = publish_doctree(self.text, settings_overrides={"report_level": 5, "input_encoding": "unicode"})
        self.title = self.tree.get("title") or self.name

    def body(self):
        """The text without the fields at its top."""
        head, _, rest = self.text.partition("\n:")
        lines = ("\n:" + rest).split("\n") if rest else []
        while lines and (not lines[0] or lines[0].startswith(":")):
            lines.pop(0)
        return head + "\n\n" + "\n".join(lines)

    def sections(self):
        """The top sections: (title, section)."""
        return [(s[0].astext(), s) for s in self.tree if isinstance(s, nodes.section)]


def day(text):
    try:
        return datetime.date.fromisoformat(text or "")
    except ValueError:
        return None


def read(site):
    folder = os.path.join(site, "pages")
    return [Page(folder, f) for f in sorted(os.listdir(folder)) if f.endswith(".rst")]


def put(out, name, text):
    path = os.path.join(out, name)
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, "w", encoding="utf-8") as f:
        f.write(text)
