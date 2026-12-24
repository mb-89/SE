# traces: F54.e
"""The side-by-side marks of W and O, with the later fresh-agent deltas applied to W in order (ad hoc, F54.e)."""
import os, yaml
D = os.path.dirname(os.path.abspath(__file__))
DELTAS = ['marks-9a-delta.yaml', 'marks-4d-delta.yaml']

def load():
    m = yaml.safe_load(open(os.path.join(D, 'scoring', 'marks-W-vs-O.yaml')))
    for f in DELTAS:
        for c, v in yaml.safe_load(open(os.path.join(D, 'scoring', f)))['W'].items():
            if v['new'] != m['W'][c]['mark']:
                m['W'][c] = dict(m['W'][c], mark=v['new'], because=f"{v['because']} (delta, `scoring/{f}`)")
    return m
