# traces: F31.a
"""Reads the requirements of SE, one file each in requirements/, for the ad hoc scripts of the chapters. The form of a file
is the template se/std/item/requirement, and SE checks each file against it.

A requirement is {id, type, qualities, phases, from, text, verification, why, adds}. A text has a line for each paragraph and
each entry of a list, and none is empty. The section "Proposed, not decided" is not in it: nobody decided what stands there.
`from` is a list of names. A part whose source differs has an entry of its own, in quotes: "c: UC4, Guidance"."""
import os, re, sys
import yaml

ORDER = ['F', 'IF', 'C', 'Q']   # the order in which the scripts list them


def read(page):
    """The requirement that a page holds."""
    head, body = re.fullmatch(r'---\n(.*?\n)---\n(.*)', page, re.S).groups()
    text, *sections = re.split(r'^## (.*)\n', body, flags=re.M)
    lines = lambda t: '\n'.join(x for x in t.split('\n') if x.strip())
    said = {name.lower(): lines(t) for name, t in zip(sections[::2], sections[1::2])}
    return {**yaml.safe_load(head), 'text': lines(text), **{k: said[k] for k in ('verification', 'why', 'adds')}}


def load(root):
    """Every requirement, in the order of ORDER and their numbers. With none it ends the program: a script that goes on would
    write its outputs empty."""
    d = os.path.join(root, 'requirements')
    out = []
    for f in os.listdir(d):
        with open(os.path.join(d, f), encoding='utf-8') as h:
            out.append(read(h.read()))
    if not out:
        sys.exit('error: no requirement found in requirements/; nothing was written')
    return sorted(out, key=lambda r: (ORDER.index(r['id'].rstrip('0123456789')), int(re.sub(r'\D', '', r['id']))))
