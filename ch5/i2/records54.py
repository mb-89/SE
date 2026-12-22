#!/usr/bin/env python3
# traces: F54.e
"""Draft the 5.4 decision records: one per facet of the winner's line W that had more than one option.

The tool fills what the box and the marks know: the choice, each rejected option with its points and its
weakest mark, the criterion that forced the choice, the evidence. The agent's part (consequences, back-check,
probability, impact, tripwire, fallback) comes from records-agent.json. Writes records.md (decisions without a RAID entry), records-raid.json
(the full text of each decision that lives in the RAID register, for the board) and records.json (data for tools).
"""
import json, os, glob
D = os.path.dirname(os.path.abspath(__file__)); R = os.path.dirname(os.path.dirname(D))
box = json.load(open(os.path.join(R, 'ch4', 'i2', 'box', 'box.json')))
walk = json.load(open(os.path.join(D, 'walk.json')))
crit = {c['name']: c for c in json.load(open(os.path.join(D, 'criteria.json')))}
marks = {}
for p in sorted(glob.glob(os.path.join(D, 'facets', 'g*.json'))):
    marks.update(json.load(open(p)))
agent_p = os.path.join(D, 'records-agent.json')
agent = json.load(open(agent_p)) if os.path.exists(agent_p) else {}
el_p = os.path.join(D, 'elements', 'chosen.json')
element = {d: e['element'] for e in json.load(open(el_p))['elements'] for d in e['decisions']} if os.path.exists(el_p) else {}

def pts(f, opt):
    return sum(v['mark'] * crit[c]['weight'] for c, v in marks.get(f, {}).get(opt, {}).items())

def match(f, pick, opts):
    """The box option the person picked, or None for an option found in the walk."""
    for o in opts:
        if pick == o or pick.startswith(o.split(':')[0]) or o.startswith(pick.split(' (')[0]):
            return o
    return None

def excluded(f, opt):
    return [why for a, b, why in box['excluded'] if a.startswith(f'{f} ') and opt.startswith(a[len(f) + 1:])
            or b.startswith(f'{f} ') and opt.startswith(b[len(f) + 1:])]

raid_rows = []
out, md = [], ["# 5.4 Decision records", "",
               "One record per facet of the chosen line W that had more than one option. "
               "Points are weighted marks against what exists today (`facets/`); the person's reason is from the walk (`walk.json`).", ""]
n = 0
for mod, fs in box['rows']:
    md += [f"## {mod}", ""]
    for name, opts in fs:
        f = name.split()[0]
        if len(opts) < 2:
            continue
        n += 1
        w = walk[f]; chosen = match(f, w['pick'], opts)
        rej = []
        cp = pts(f, chosen) if chosen else None
        for o in opts:
            if o == chosen or o.split()[0] in w['pick'].replace('+', ' ').split():
                continue
            m = marks.get(f, {}).get(o, {})
            worst = min(m.items(), key=lambda kv: kv[1]['mark'] * crit[kv[0]]['weight'], default=None)
            why = excluded(f, o)
            po = pts(f, o)
            reason = ('excluded: ' + why[0]) if why else (
                f"scored {po} against {cp} for the choice; the person chose otherwise (see Why)" if cp is not None and po > cp else
                f"the person chose an option outside the box (see Why)" if cp is None else
                f"{crit[worst[0]]['label']} {worst[1]['mark']:+d}: {worst[1]['because']}" if worst and worst[1]['mark'] < 0 else
                f"scored {po} against {cp} for the choice")
            rej.append({'option': o, 'points': pts(f, o), 'reason': reason})
        cm = marks.get(f, {}).get(chosen, {}) if chosen else {}
        forced = max(cm.items(), key=lambda kv: kv[1]['mark'] * crit[kv[0]]['weight'], default=None)
        opt = json.load(open(os.path.join(D, 'optimal.json')))['line'].get(f)
        forced = (f"{crit[forced[0]]['label']} {forced[1]['mark']:+d}: {forced[1]['because']}" if forced and forced[1]['mark'] > 0
                  else "the person's call in the walk, over the best-marked option" if chosen != opt
                  else 'nothing marked better than what exists today, so what exists stays (tie rule)')
        src = sorted({v['basis'] for v in cm.values()}) if cm else []
        a = agent.get(f, {})
        rec = {'id': f'DEC-{f}', 'facet': name, 'element': element.get(f, mod), 'choice': w['pick'], 'in_box': chosen is not None,
               'points': pts(f, chosen) if chosen else None, 'why': w['note'], 'forced_by': forced,
               'evidence': ', '.join(src) or 'the walk', 'rejected': rej, **a}
        out.append(rec)
        if a.get('raid'):
            rej_t = '; '.join(f"{r['option']} ({r['reason']})" for r in rej) or 'none'
            parts = [f"{w['pick']} ({rec['element']}).", f"Why: {w['note']}", f"Binds: {a.get('consequences', '')}",
                     f"Rejected: {rej_t}.", f"Back-check: {a['back_check']}" if a.get('back_check') else '', f"Tripwire: {a.get('tripwire', '')}",
                     f"Fallback: {a.get('fallback', '')}" if a.get('fallback') else '', f"Watch: {a['watch']}" if a.get('watch') else '']
            raid_rows.append({'id': rec['id'], 'old': a['raid'], 'c3': '\n'.join(x for x in parts if x), 'p': a['p'], 'i': a['i'],
                              'from': f"5.4, facet {name}"})
            continue
        md += [f"### {rec['id']} {name}: {w['pick']}", "",
               f"- **Element:** {rec['element']}", f"- **Choice:** {w['pick']}" + (f" ({rec['points']} points)" if chosen else " (found in the walk, not in the box)"),
               f"- **Why:** {w['note']}", f"- **Forced by:** {forced}", f"- **Evidence:** marks {rec['evidence']}",
               "- **Rejected:**"] + [f"  - {r['option']} ({r['points']} points): {r['reason']}" for r in rej]
        for k, label in (('consequences', 'Binds'), ('back_check', 'Back-check'), ('p', 'Probability wrong'),
                         ('i', 'Impact if wrong'), ('tripwire', 'Tripwire'), ('fallback', 'Fallback'), ('watch', 'Watch')):
            if a.get(k) not in (None, ''):
                md.append(f"- **{label}:** {a[k]}")
        md.append("")
md += ["## In the RAID register", "", "These decisions carry a tripwire, so they live only in the RAID register (each entry's From names its record):", ""] + [
    f"- {r['id']}: RAID {r['old']}" for r in raid_rows] + [""]
rated = sorted([r for r in out if 'p' in r and not r.get('raid')], key=lambda r: -r['p'] * r['i'])
md[4:4] = ["## Ratings", "", "P = how likely the choice proves wrong, I = impact if it does (1 to 5). A tripwire and fallback where I is 4 or more, or P times I is 9 or more (dec-007). A tripwire that only watches (a double-check) states its purpose like any rule; if it has not fired for a while, the next sunset review removes it.", "",
           "| Record | Choice | P | I | Tripwire |", "|---|---|---|---|---|"] + [
           f"| {r['id']} | {r['choice']} | {r['p']} | {r['i']} | {r.get('tripwire', '')} |" for r in rated] + [""]
json.dump(out, open(os.path.join(D, 'records.json'), 'w'), indent=1, ensure_ascii=False)
json.dump(raid_rows, open(os.path.join(D, 'records-raid.json'), 'w'), indent=1, ensure_ascii=False)
# Changes after 5.4 are kept by hand below this heading; the tool keeps them as they are.
MARK = '## Changes after 5.4'
md_p = os.path.join(D, 'records.md')
kept = open(md_p).read().split(MARK, 1) if os.path.exists(md_p) else ['']
open(md_p, 'w').write("\n".join(md) + (MARK + kept[1] if len(kept) == 2 else ''))
print(n, 'records;', sum(1 for r in out if not r['in_box']), 'picks not in the box;', sum(1 for r in out if 'p' in r), 'rated')
