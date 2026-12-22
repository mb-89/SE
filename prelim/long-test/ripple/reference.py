"""A right solution of each change, to show that the checks can be passed: reference.py TOOL CHANGE."""
import os, re, sys

import build

H = "src/house/"
FM, HB = "src/docutils/transforms/frontmatter.py", "src/docutils/writers/_html_base.py"
NOT_INTERNAL = ' if not title.startswith("Internal:")'
EDITS = {
    "six": [
        (H + "pages.py", "page.checked.replace(year=page.checked.year + 1, day=min(page.checked.day, 28))", "source.half_a_year(page.checked)"),
        (H + "source.py", "def day(text):", '''def half_a_year(first):
    year, month = first.year + first.month // 7, (first.month + 5) % 12 + 1
    return datetime.date(year, month, min(first.day, 28))


def day(text):'''),
        (H + "overview.py", "> 365", "> 182"), (H + "letter.py", ">= 11", ">= 5"), (H + "report.py", "> 52", "> 26"),
        (H + "check.py", "anniversary(page.checked) < today", "half_a_year(page.checked) < today"),
        (H + "check.py", "import re\n", "import re\n\nfrom .source import half_a_year\n"),
        (H + "offline.py", "entry[\"keep\"] = max(0, seconds(page.checked) + YEAR - now)", "entry[\"keep\"] = max(0, seconds(page.checked) + YEAR // 2 - now)"),
        (H + "badges.py", "((300, \"green\"), (365, \"yellow\"))", "((120, \"green\"), (182, \"yellow\"))"),
        (H + "rota.py", "year, month = checked.year + 1, checked.month", "year, month = checked.year + checked.month // 7, (checked.month + 5) % 12 + 1"),
    ],
    "agency": [
        (H + "overview.py", "in page.sections())", "in page.sections()" + NOT_INTERNAL + ")"),
        (H + "feed.py", "in page.sections())", "in page.sections()" + NOT_INTERNAL + ")"),
        (H + "themes.py", "in page.sections())", "in page.sections()" + NOT_INTERNAL.replace("title", "t", 1) + ")"),
        (H + "speech.py", "        lines.append(\"Next: ", "        if title.startswith(\"Internal:\"):\n            continue\n        lines.append(\"Next: "),
        (H + "pages.py", "publish_string(page.text,", "publish_string(source.open_part(page.text),"),
        (H + "sheet.py", "publish_parts(page.body(),", "publish_parts(source.open_part(page.body()),"),
        (H + "source.py", "def day(text):", '''def open_part(text):
    """The text of a page without its internal sections."""
    out, inside, lines = [], "", text.split("\\n")
    for i, line in enumerate(lines):
        under = lines[i + 1] if i + 1 < len(lines) else ""
        if line and re.fullmatch(r"([=\\-~^#*])\\1+", under) and not re.fullmatch(r"([=\\-~^#*])\\1+", line):
            if line.startswith("Internal:"):
                inside = under[0]
            elif inside == under[0]:
                inside = ""
        if not inside:
            out.append(line)
    return "\\n".join(out)


def day(text):'''),
    ],
    "withdrawn": [
        (H + "search.py", '("draft", "retired")', '("draft", "retired", "withdrawn")'), (H + "related.py", '("draft", "retired")', '("draft", "retired", "withdrawn")'),
        (H + "sitemap.py", 'page.status != "draft" and page.status != "retired"', 'page.status not in ("draft", "retired", "withdrawn")'),
        (H + "sheet.py", 'page.status == "retired"', 'page.status in ("retired", "withdrawn")'),
        (H + "offline.py", 'page.status != "retired"', 'page.status not in ("retired", "withdrawn")'),
        (H + "letter.py", 'page.status == "retired"', 'page.status in ("retired", "withdrawn")'),
        (H + "sms.py", 'page.status == "retired"', 'page.status in ("retired", "withdrawn")'),
        (H + "poster.py", 'p.status != "draft"', 'p.status not in ("draft", "withdrawn")'),
        (H + "check.py", '("draft", "final", "retired")', '("draft", "final", "retired", "withdrawn")'),
        (H + "check.py", 'page.status == "retired"', 'page.status in ("retired", "withdrawn")'),
        (HB, "return 'DRAFT' if status.strip().lower() == 'draft' else ''", "return {'draft': 'DRAFT', 'withdrawn': 'WITHDRAWN'}.get(status.strip().lower(), '')"),
    ],
    "dates": [
        (FM, "return f'{day.day} {MONTHS[day.month - 1]} {day.year}'", "return f'{day:%d.%m.%Y}'"),
        (H + "pages.py", "{until.day} {until:%B} {until.year}", "{until:%d.%m.%Y}"),
        (H + "overview.py", "{page.checked.day} {SHORT[page.checked.month - 1]} {page.checked.year}", "{page.checked:%d.%m.%Y}"),
        (H + "sheet.py", "{today.day} {calendar.month_name[today.month]} {today.year}", "{today:%d.%m.%Y}"),
        (H + "letter.py", 'day.strftime("%d %B %Y").lstrip("0")', 'day.strftime("%d.%m.%Y")'),
        (H + "poster.py", "today.strftime('%-d %B %Y')", "today.strftime('%d.%m.%Y')"),
        (H + "themes.py", "{page.checked.day}.&nbsp;{page.checked:%B}&nbsp;{page.checked.year}", "{page.checked:%d.%m.%Y}"),
    ],
    "number": [
        (H + "pages.py", "+498005550100\">0800 555 01 00", "+498007770200\">0800 777 02 00"), (H + "sheet.py", "0800 / 555 0100", "0800 / 777 0200"),
        (H + "card.py", "5550100", "7770200"), (H + "letter.py", "5550100", "7770200"), (H + "speech.py", "5, 5, 5, 0, 1, 0, 0", "7, 7, 7, 0, 2, 0, 0"),
        (H + "poster.py", '"55", "50", "100"', '"77", "70", "200"'), (H + "sms.py", "08005550100", "08007770200"),
    ],
}


def apply(tool, change):
    for path, old, new in EDITS.get(change, []):
        path, new = build.place(path), build.place(new)
        p = os.path.join(tool, path)
        s = open(p, encoding="utf-8").read()
        assert old in s, (path, old)
        open(p, "w", encoding="utf-8").write(s.replace(old, new, 1))


if __name__ == "__main__":
    apply(sys.argv[1], sys.argv[2])
