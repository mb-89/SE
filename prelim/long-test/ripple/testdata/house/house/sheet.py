"""sheet.html: all pages in one, to print for the cars."""
# serves: D7, R18, R19, R20, R21
import calendar

from docutils.core import publish_parts

from . import source


def write(site, out, today):
    parts = []
    for page in site:
        if page.status == "retired":
            continue
        mark = '<p class="mark">NOT APPROVED YET</p>\n' if page.status == "draft" else ""
        body = publish_parts(page.body(), writer_name="html5", settings_overrides={
            "input_encoding": "unicode", "report_level": 5})["html_body"]
        parts.append(f'<section class="sheet">\n{mark}{body}\n</section>')
    source.put(out, "sheet.html", "<!DOCTYPE html>\n<html><head><title>For the car</title></head><body>\n"
               f"<h1>For the car, as of {today.day} {calendar.month_name[today.month]} {today.year}</h1>\n"
               '<p class="big">0800 / 555 0100</p>\n' + "\n".join(parts) + "\n</body></html>\n")
