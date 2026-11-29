# se:template se/python-module 1.0.0
"""SE's request guards under GitHub Copilot: each path where SE, under Copilot, would make Copilot
call its model more often than the person's own prompts, and the se.toml setting that turns that
guard off. docs/copilot.md "What a session costs" owns the costs and their sources.

    [copilot]
    refuse_stop = false     # built in: the Stop hook never refuses; it says what is undelivered

The project's se.toml can override the default: false keeps the guard on, true turns it off.
Under Claude Code nothing reads it. A pure module: the project's root in, the settings and the
lines that name the behaviour each causes out.
"""

from __future__ import annotations

import tomllib
from pathlib import Path

TABLE = "copilot"
#: Each guard's setting and the behaviour each of its values causes under Copilot; false is the
#: guard on.
GUARDS = {
    "refuse_stop": {
        False: "the Stop hook never refuses a stop; it says what is undelivered",
        True: "the Stop hook refuses a stop while the work is undelivered, [stop] refusals times in a row",
    },
}
DEFAULTS = {"refuse_stop": False}


def settings(root: Path | None) -> dict[str, bool]:
    """Each guard's setting in the project's se.toml `[copilot]`, built-in default where unset. Raises
        ValueError for a `copilot` value that is not a table, a setting that is not true or false, or
        an se.toml that does not parse."""
    table: object = {}
    path = root / "se.toml" if root is not None else None
    if path is not None and path.is_file():
        try:
            table = tomllib.loads(path.read_text(encoding="utf-8")).get(TABLE, {})
        except (OSError, UnicodeError, tomllib.TOMLDecodeError) as error:
            raise ValueError(f"cannot read {path}: {error}") from error
    if not isinstance(table, dict):
        raise ValueError(f"{TABLE} in {path} must be a table; fix it or remove it for the built-in "
                         "defaults")
    found = {}
    for name, default in DEFAULTS.items():
        value = table.get(name, default)
        if not isinstance(value, bool):
            raise ValueError(f"{TABLE}.{name} in {path} must be true or false; fix it or remove it "
                             f"for the built-in {str(default).lower()}")
        found[name] = value
    return found


def guarded(root: Path | None, name: str) -> bool:
    """Whether the guard `name` is on under Copilot: its effective setting is false. An unreadable
    setting keeps the guard on, so a typo never spends requests."""
    try:
        return not settings(root)[name]
    except ValueError:
        return True


def state(root: Path | None) -> list[str]:
    """One line per guard: its setting, whether that is the built-in value, and the behaviour it
    causes; an unreadable se.toml says so and names the behaviour of each guard kept on."""
    try:
        found = settings(root)
        broken = ""
    except ValueError as error:
        found, broken = dict.fromkeys(GUARDS, False), f" ({error}; every guard stays on)"
    return [f"[{TABLE}] {name} = {str(value).lower()}"
            + (" (built in)" if value == DEFAULTS[name] and not broken else "")
            + f": {GUARDS[name][value]}{broken}"
            for name, value in found.items()]


def greeting(root: Path | None, host: str) -> list[str]:
    """The start context's line under Copilot that names what each guard makes SE do; none
    elsewhere, so Claude Code's greeting stays as it is."""
    if host != "copilot":
        return []
    return ["Copilot guards: " + "; ".join(state(root))
            + ". docs/copilot.md \"What a session costs\" says what each costs."]
