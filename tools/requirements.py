# traces: F31.a
"""Reads the requirements of SE, one file each in requirements/, for the ad hoc scripts of the chapters. The form of a
file is the template se/process/templates/requirement/requirement.cue, and SE checks each file against it."""
import os, re
import yaml

ORDER = ['F', 'IF', 'C', 'Q']   # the order in which the scripts list them


def load(root):
    """The fields of each requirement, in the order of ORDER and their numbers."""
    d = os.path.join(root, 'requirements')
    out = []
    for f in os.listdir(d):
        with open(os.path.join(d, f), encoding='utf-8') as h:
            out.append(yaml.safe_load(h.read().split('---\n')[1]))
    return sorted(out, key=lambda r: (ORDER.index(r['id'].rstrip('0123456789')), int(re.sub(r'\D', '', r['id']))))


def lettered(r):
    """The facets of a requirement that have a letter; none where it is one sentence."""
    return [f for f in r['facets'] if 'letter' in f]


def waits(x):
    """Whether a requirement or a facet is backlogged."""
    return x.get('state') == 'backlogged'
