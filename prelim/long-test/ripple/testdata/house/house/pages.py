"""One HTML file per page, whole in itself."""
# serves: D2, R2, R3, R4, R5, R6
import base64
import html
import mimetypes
import os
import re

from docutils.core import publish_string

from . import source

HEAD = '<p class="line">Emergency line: <a href="tel:+498005550100">0800 555 01 00</a></p>'
HIDDEN = r'<dt class="(author|changed|since|theme|poster|confirm)">.*?</dd>\n'
PICTURE = re.compile(r'(<img [^>]*src=")([^":]+)(")')


def write(site, out, today):
    for page in site:
        source.put(out, page.name + ".html", whole(page))


def whole(page):
    text = publish_string(page.text, writer_name="html5", settings_overrides={
        "embed_stylesheet": False, "stylesheet_path": "", "output_encoding": "unicode", "input_encoding": "unicode",
        "report_level": 5})
    text = PICTURE.sub(lambda m: m[1] + inside(page, m[2]) + m[3], text)
    text = re.sub(HIDDEN, "", text, flags=re.S)
    text = re.sub(r'<meta name="author"[^>]*>\n', "", text)
    text = re.sub(r"(<body[^>]*>\n)", lambda m: m[1] + HEAD + "\n", text, count=1)
    return text.replace("</body>", foot(page) + "\n</body>")


def inside(page, name):
    path = os.path.join(page.folder, name)
    if not os.path.exists(path):
        return name
    kind = mimetypes.guess_type(path)[0] or "application/octet-stream"
    with open(path, "rb") as f:
        return f"data:{kind};base64," + base64.b64encode(f.read()).decode("ascii")


def foot(page):
    parts = []
    if page.author:
        parts.append("Written by " + html.escape("".join(w[0] + "." for w in page.author.split())))
    if page.checked:
        until = page.checked.replace(year=page.checked.year + 1, day=min(page.checked.day, 28))
        parts.append(f"valid until {until.day} {until:%B} {until.year}")
    return f'<footer>{", ".join(parts)}</footer>'
