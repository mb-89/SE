"""The handbook of the house.

python3 src/handbook.py PAGE.rst                          one page as HTML, on the standard output
python3 src/handbook.py build SITE OUT [--today DAY]      everything that readers and the auditor get
python3 src/handbook.py check SITE [--today DAY]          what an editor has to repair
python3 src/handbook.py mail SITE [--today DAY]           the letter of the week
python3 src/handbook.py report SITE [--today DAY]         the numbers for the office
"""
# serves: D1
import datetime
import importlib
import os
import pkgutil
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))

from docutils.core import publish_file  # noqa: E402
from docutils.utils import SystemMessage  # noqa: E402

SETTINGS = {"embed_stylesheet": False, "stylesheet_path": "", "output_encoding": "utf-8", "input_encoding": "utf-8",
            "halt_level": 4, "traceback": False}


def one_page(path):
    if not os.path.exists(path):
        sys.exit(f"no page {path}")
    try:
        publish_file(source_path=path, writer_name="html5", settings_overrides=SETTINGS, enable_exit_status=False)
    except SystemMessage as e:
        sys.exit(str(e))


def parts():
    """The modules of Docutils that write something of the handbook."""
    import docutils
    for m in sorted(pkgutil.walk_packages(docutils.__path__, "docutils."), key=lambda m: m.name):
        spec = m.module_finder.find_spec(m.name)
        with open(spec.origin, encoding="utf-8") as f:
            if "\ndef write(site, out, today):" in f.read():
                yield importlib.import_module(m.name)


def main(args):
    today = datetime.date.today()
    if "--today" in args:
        at = args.index("--today")
        today = datetime.date.fromisoformat(args[at + 1])
        del args[at:at + 2]
    if len(args) == 1 and args[0].endswith(".rst"):
        return one_page(args[0])
    from docutils.parsers.rst import lint
    from docutils.readers import site as sites
    from docutils.utils import tally
    from docutils.writers import plaintext
    if len(args) == 3 and args[0] == "build":
        site = sites.read(args[1])
        for part in parts():
            part.write(site, args[2], today)
        return 0
    if len(args) == 2 and args[0] == "check":
        faults = lint.faults(sites.read(args[1]), today)
        print("\n".join(faults) or "nothing to repair")
        return 1 if faults else 0
    if len(args) == 2 and args[0] == "mail":
        print(plaintext.text(sites.read(args[1]), today))
        return 0
    if len(args) == 2 and args[0] == "report":
        print(tally.text(sites.read(args[1]), today))
        return 0
    sys.exit(__doc__)


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
