"""What an editor has to repair before the pages go out."""
# serves: D12, R33, R34, R35, R36, R37
import re

STATES = ("draft", "final", "retired")
LINK = re.compile(r"`[^`<]*<([\w-]+)\.html>`_")


def faults(site, today):
    out = []
    by_name = {p.name: p for p in site}
    for page in site:
        def say(words):
            out.append(f"{page.name}: {words}")
        if page.status not in STATES:
            say(f"the status {page.status} is none of {', '.join(STATES)}")
        if not page.author:
            say("it names no author")
        if page.status == "final":
            if not page.checked:
                say("it names no day of the last check")
            elif anniversary(page.checked) < today:
                say("the last check is too old")
        if page.status == "retired" and not (page.reason and page.since):
            say("a retired page needs its reason and the day, :Reason: and :Since:")
        for name in LINK.findall(page.text):
            other = by_name.get(name)
            if other is None:
                say(f"it links to {name}, which is no page")
            elif other.status != "final" and page.status == "final":
                say(f"it links to {name}, which is {other.status}")
    return out


def anniversary(day):
    try:
        return day.replace(year=day.year + 1)
    except ValueError:
        return day.replace(year=day.year + 1, day=28)
