"""The numbers for the office."""
# serves: D11, R31, R32


def text(site, today):
    states = {}
    late = 0
    for page in site:
        states[page.status] = states.get(page.status, 0) + 1
        if page.status == "final" and (page.checked is None or (today - page.checked).days // 7 > 52):
            late += 1
    lines = [f"{state}: {n}" for state, n in sorted(states.items())]
    return "\n".join(lines + [f"late: {late}"])
