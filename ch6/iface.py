#!/usr/bin/env python3
"""6.1 list tool: every flow that crosses an element edge, every outside-actor flow, every store.

Usage: ch6/iface.py list            -> ch6/iface-list.json and a summary
       ch6/iface.py check CONTRACTS [DESIGNS] -> report: each listed flow and store has one contract and one owner;
                                       both ends name the same contract; the users of each contract are
                                       the elements whose designs use it. (Versions: not checked; Gate 6 point 4.)
Inputs: ch4/functions.json (flows, functions), ch5/measure.json (elements and their functions).
Deterministic: same input, same output.
"""
import json, sys, collections

def load():
    f = json.load(open('ch4/functions.json'))
    m = json.load(open('ch5/measure.json'))
    owner = {fn: el for el, v in m['elements'].items() for fn in v['functions']}
    return f, m, owner

def build():
    f, m, owner = load()
    prod, cons = collections.defaultdict(set), collections.defaultdict(set)
    for fn in f['functions']:
        el = owner.get(fn['id'])
        for x in fn['out']: prod[x].add(el)
        for x in fn['in']: cons[x].add(el)
    out = {'element_flows': [], 'actor_flows': [], 'stores': []}
    for name, fl in sorted(f['flows'].items()):
        if fl['kind'] == 'T':
            out['stores'].append({'store': name, 'type': fl['type'], 'writers': sorted(prod[name]), 'readers': sorted(cons[name] - prod[name])})
            continue
        if 'from' in fl or 'to' in fl:
            actor = fl.get('from') or fl.get('to')
            direction = 'in' if 'from' in fl else 'out'
            els = sorted(cons[name] if direction == 'in' else prod[name])
            out['actor_flows'].append({'flow': name, 'kind': fl['kind'], 'type': fl['type'], 'actor': actor, 'direction': direction, 'elements': els})
            continue
        for p in sorted(prod[name]):
            for c in sorted(cons[name] - {p}):
                out['element_flows'].append({'flow': name, 'kind': fl['kind'], 'type': fl['type'], 'from': p, 'to': c})
    return out

def cmd_list():
    out = build()
    json.dump(out, open('ch6/iface-list.json', 'w'), indent=1)
    print(f"element flows {len(out['element_flows'])}, actor flows {len(out['actor_flows'])}, stores {len(out['stores'])}")
    for s in out['stores']:
        note = '  <- more than one writer' if len(s['writers']) > 1 else ('  <- no writer' if not s['writers'] else '')
        print(f"store {s['store']}: writers {s['writers']} readers {s['readers']}{note}")

def cmd_check(path):
    out = build(); c = json.load(open(path))
    contracts = c['contracts']
    by_flow = collections.defaultdict(list)
    for cid, k in contracts.items():
        for fl in k.get('flows', []): by_flow[fl].append(cid)
    errs = []
    need = {x['flow'] for x in out['element_flows']} | {x['flow'] for x in out['actor_flows']} | {x['store'] for x in out['stores']}
    for n in sorted(need):
        if len(by_flow[n]) != 1: errs.append(f'{n}: {len(by_flow[n])} contracts {by_flow[n]}')
    for cid, k in contracts.items():
        if not k.get('owner'): errs.append(f'{cid}: no owner')
        for fl in k.get('flows', []):
            if fl not in need: errs.append(f'{cid}: unknown flow {fl}')
        if not (k.get('uses') or k.get('standard')): errs.append(f'{cid}: no usage example and no standard')
    # both ends: each element that produces or consumes a flow names the contract in its design (6.2 'offers'/'uses')
    designs = json.load(open(sys.argv[3]))['designs'] if len(sys.argv) > 3 else {}
    if designs:
        for x in out['element_flows']:
            cid = (by_flow[x['flow']] or [None])[0]
            for el in (x['from'], x['to']):
                d = designs.get(el, {})
                if cid and cid not in d.get('offers', []) + d.get('uses', []):
                    errs.append(f"{el}: does not name {cid} ({x['flow']})")
        for cid, k in contracts.items():
            o = k['owner']
            if o in designs and cid not in designs[o]['offers']: errs.append(f'{o}: owns {cid} but does not offer it')
            for el, d in designs.items():
                if cid in d['offers'] and el != o: errs.append(f'{el}: offers {cid}, owned by {o}')
            listed = {u for u in k.get('users', []) if u in designs}        # Gate 6: users agree with the designs
            using = {el for el, d in designs.items() if cid in d['uses']}
            for el in sorted(listed - using): errs.append(f'{cid}: lists {el} as a user; its design does not use it')
            for el in sorted(using - listed): errs.append(f'{cid}: used by {el}, not in its users')
    print(f'contracts {len(contracts)}; flows and stores covered {len(need) - sum(1 for n in need if len(by_flow[n]) != 1)}/{len(need)}; errors {len(errs)}')
    for e in errs: print(' ', e)
    return 1 if errs else 0

if __name__ == '__main__':
    if sys.argv[1] == 'list': cmd_list()
    else: sys.exit(cmd_check(sys.argv[2]))
