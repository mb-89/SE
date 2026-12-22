"""badges/NAME.svg: a small light for the screen in the office, one per page."""
# serves: D14, R41, R42
from . import source

LIGHTS = ((300, "green"), (365, "yellow"))


def write(site, out, today):
    for page in site:
        if page.status == "final" and page.checked:
            source.put(out, f"badges/{page.name}.svg", badge(light((today - page.checked).days), page.checked))


def light(days):
    for limit, colour in LIGHTS:
        if days <= limit:
            return colour
    return "red"


def badge(colour, day):
    return (f'<svg xmlns="http://www.w3.org/2000/svg" width="120" height="20"><rect width="120" height="20" fill="{colour}"/>'
            f'<text x="6" y="14">{day.month}/{day.year}</text></svg>\n')
