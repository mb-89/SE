# traces: F54.e
"""The side-by-side marks of W and O, with the later fresh-agent deltas applied to W in order (ad hoc, F54.e)."""
import json, os
D = os.path.dirname(os.path.abspath(__file__))
DELTAS = ['marks-9a-delta.json', 'marks-4d-delta.json']

def load():
    m = json.load(open(os.path.join(D, 'scoring', 'marks-W-vs-O.json')))
    for f in DELTAS:
        for c, v in json.load(open(os.path.join(D, 'scoring', f)))['W'].items():
            if v['new'] != m['W'][c]['mark']:
                m['W'][c] = dict(m['W'][c], mark=v['new'], because=f"{v['because']} (delta, `scoring/{f}`)")
    return m
