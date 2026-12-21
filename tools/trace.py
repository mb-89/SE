#!/usr/bin/env python3
# traces: F54.e
"""Trace check for the concept book: value proposition / use case / RAID -> requirement
-> function -> option -> candidate (one option set per cluster), and criterion -> requirement.

Usage: trace.py CH3.json FUNCTIONS.json OPTIONS_LINES.json [--criteria CRITERIA.json] [--map OPTION_FUNCTIONS.json]
Prints each gap on one line, then a coverage summary. Exit code 1 when a gap exists.

An option covers a function when the option names the function id, or when the option sits in the
function's cluster and its output side names one of the function's output flows. A map file adds
or removes covers by hand: {"K3.2": {"add": ["f15"], "drop": []}}. Every hand entry is listed.
"""
import json, re, sys, argparse

VPS = ['Guidance', 'Tools', 'Guardrails', 'Speed', 'Lean output', 'Modularity', 'Without an agent']
UCS = [f'UC{i}' for i in range(1, 12)]
WORD = re.compile(r'[a-z]+(?:-[a-z]+)*')

def sides(flows):
    ins, outs = set(), set()
    for part in flows.split(';'):
        if '→' in part:
            a, b = part.split('→', 1); ins |= set(WORD.findall(a)); outs |= set(WORD.findall(b))
    return ins, outs

def coverage(F, opts, hand):
    """Functions each option covers: by id, by output flow in its cluster, or by the hand map."""
    fns = {f['id']: f for f in F['functions']}
    cover = {}
    for oid, o in opts.items():
        text = ' '.join([o['name'], o['does'], o['flows']])
        c = set(re.findall(r'\bf\d\d\b', text)) & set(fns)
        _, outs = sides(o['flows'])
        for fid in F['clusters'][o['cluster']]['functions']:
            if outs & set(fns[fid]['out']): c.add(fid)
        h = hand.get(oid, {})
        c |= set(h.get('add', [])); c -= set(h.get('drop', []))
        cover[oid] = c
    return cover

def main():
    p = argparse.ArgumentParser()
    p.add_argument('ch3'); p.add_argument('functions'); p.add_argument('options')
    p.add_argument('--criteria'); p.add_argument('--map')
    a = p.parse_args()
    ch3 = json.load(open(a.ch3)); reqs, raid = ch3['reqs'], ch3['raid']
    F = json.load(open(a.functions)); fns = {f['id']: f for f in F['functions']}
    cl_of = {f: k for k, v in F['clusters'].items() for f in v['functions']}
    ol = json.load(open(a.options)); opts = {o['id']: o for o in ol['options']}
    hand = json.load(open(a.map)) if a.map else {}
    gaps = []
    # 1. sources -> requirements
    cited = {s for r in reqs.values() for s in r['from']}
    for s in VPS + UCS:
        if s not in cited: gaps.append(f'source {s}: no requirement traces to it')
    known = set(VPS) | set(UCS) | set(raid)
    for rid, r in reqs.items():
        bad = [s for s in r['from'] if s not in known]
        if bad: gaps.append(f'requirement {rid}: traces to {", ".join(bad)}, not a value proposition, use case or RAID entry')
    # 2. requirements -> functions
    served = {q for f in fns.values() for q in f['reqs']}
    for rid in reqs:
        if rid.startswith('F') and rid not in served: gaps.append(f'requirement {rid}: no function serves it')
    for fid, f in fns.items():
        for q in f['reqs']:
            if q not in reqs: gaps.append(f'function {fid}: serves {q}, which is not a requirement')
    # 3. options -> functions
    cover = coverage(F, opts, hand)
    for fid in fns:
        if not any(fid in c for c in cover.values()): gaps.append(f'function {fid}: no option covers it')
    # 4. lines -> functions
    absent = ol.get('absent', {})
    for line, ids in ol['lines'].items():
        got = set().union(*(cover[i] for i in ids))
        miss = [f for f in fns if f not in got and f not in absent.get(line, {})]
        if miss: gaps.append(f'candidate {line}: no option for ' + ', '.join(f'{f} {fns[f]["name"]}' for f in miss))
        for f, why in absent.get(line, {}).items():
            if f in got: gaps.append(f'candidate {line}: {f} marked absent but an option covers it')
            else: print(f'absent by decision: {line}: {f} ({why})')
    # 5. criteria -> requirements
    if a.criteria:
        for c in json.load(open(a.criteria)):
            rq = [q for q in c['reqs'] if q in reqs]
            if not rq: gaps.append(f'criterion {c["name"]}: no requirement')
    for g in gaps: print(g)
    print(f'-- {len(gaps)} gaps; {len(reqs)} requirements, {len(fns)} functions, {len(opts)} options, '
          f'{len(ol["lines"])} candidates; hand map entries: {len(hand)}')
    sys.exit(1 if gaps else 0)

if __name__ == '__main__': main()
