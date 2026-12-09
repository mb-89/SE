#!/usr/bin/env python3
"""6.2 collect: one HTML page per element, the design next to what exists already.
Usage: ch6/pages.py  -> ch6/pages/index.html and ch6/pages/E1.html .. E9.html. Deterministic."""
import json, html, os, re
D = json.load(open('ch6/designs.json'))['designs']
C = json.load(open('ch6/contracts.json'))['contracts']
f = json.load(open('ch4/functions.json')); m = json.load(open('ch5/measure.json')); a = json.load(open('ch5/allocation.json'))
R = json.load(open('ch4/ch3.json'))['reqs']; raid = json.load(open('ch5/raid-decisions.json'))
fn = {x['id']: x for x in f['functions']}
gate = [l for l in open('gate-reviews/gate5-first-pass.md') if re.match(r'^\| *\d+ ', l)]
gate6 = [l for l in open('gate-reviews/gate6-first-pass.md') if re.match(r'^\| *\d+ ', l)] if os.path.exists('gate-reviews/gate6-first-pass.md') else []
e = html.escape
CSS = """body{font:15px/1.5 system-ui,sans-serif;max-width:980px;margin:2em auto;padding:0 1em;color:#1d1d1f}
h1{font-size:1.6em}h2{font-size:1.15em;margin-top:1.6em;border-bottom:1px solid #ddd}table{border-collapse:collapse;width:100%}
td,th{border:1px solid #ddd;padding:4px 8px;vertical-align:top;text-align:left}th{background:#f5f5f7}code{background:#f5f5f7;padding:0 3px}
.tag{display:inline-block;padding:1px 8px;border-radius:9px;background:#e8f0fe;font-size:.85em}.full{background:#fde8e8}
.gap{color:#b00}.ref{color:#555;font-size:.9em}nav a{margin-right:.8em}"""
def ul(xs): return '<ul>' + ''.join(f'<li>{e(x)}</li>' for x in xs) + '</ul>' if xs else '<p>none</p>'
def contract(cid):
    k = C[cid]
    rows = [('Owner', k['owner']), ('Users', ', '.join(k.get('users', [])) or 'none'), ('Flows', ', '.join(k['flows'])), ('What crosses', k['crosses'])]
    if k.get('standard'): rows.append(('Standard', k['standard']))
    t = ''.join(f'<tr><th>{a}</th><td>{e(b)}</td></tr>' for a, b in rows)
    t += f'<tr><th>Usage</th><td>{ul(k["uses"])}</td></tr><tr><th>Errors and refusals</th><td>{ul(k["errors"])}</td></tr>'
    if k.get('notes'): t += f'<tr><th>Notes</th><td>{e(k["notes"])}</td></tr>'
    return f'<h3 id="{cid}">{cid} {e(k["name"])}</h3><table>{t}</table>'
nav = '<nav>' + ''.join(f'<a href="{el.split()[0]}.html">{e(el)}</a>' for el in D) + '</nav>'
os.makedirs('ch6/pages', exist_ok=True)
for el, d in D.items():
    eid = el.split()[0]; v = m['elements'][el]
    need = sorted({r for x in v['functions'] for r in fn[x]['reqs']} | {q for q, b in a.items() if el in b['on']}, key=lambda r: (r[0], int(re.sub(r'\D', '', r))))
    clusters = sorted({o.split('.')[0] for o in v['options']})
    decs = [r for r in raid if r[0].startswith('DEC') and any(r[2].startswith(k + ' ') for k in clusters)]
    risks = [r for r in raid if not r[0].startswith('DEC') and re.search(rf'\b{eid}\b', r[2])]
    gpts = [g for g in gate if re.search(rf'\b{eid}\b', g)]
    g6 = [g for g in gate6 if re.search(rf'\b{eid}\b', g)]
    p = [f'<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>{e(el)}: design</title><style>{CSS}</style></head><body>{nav}',
         f'<h1>{e(el)} <span class="tag {d["depth"]}">{d["depth"]} design</span></h1><p>{e(d["why_depth"])}</p>',
         '<h2>Design</h2>']
    if d['depth'] == 'full':
        p += [f'<h3>Principle of operation</h3><p>{e(d["principle"])}</p>', f'<h3>Behaviour</h3>{ul(d["behaviour"])}',
              f'<h3>Alternatives considered</h3>{ul(d["alternatives"])}',
              f'<h3>Design evidence</h3><p><code>{e(d["evidence"]["file"])}</code>: {e(d["evidence"]["result"])}</p>']
    p += [f'<h3>Owns (in the person&#39;s project)</h3><p>{", ".join(f"<code>{e(o)}</code>" for o in d["owns"]) or "Nothing"}. No other element changes these.</p>',
          f'<h3>Code (in SE&#39;s installation)</h3><p>{", ".join(f"<code>{e(o)}</code>" for o in d.get("code", [])) or "None"}. Never in the person&#39;s project.</p>',
          f'<h3>Constraints</h3>{ul(d["constraints"])}', f'<h3>Does not do</h3>{ul(d["not_done"])}',
          '<h3>Requirements and how the design meets them</h3><table><tr><th>Req</th><th>Requirement</th><th>In the design</th></tr>' +
          ''.join(f'<tr><td>{r}</td><td class="ref">{e(R[r]["text"])}</td><td class="{"gap" if d["covers"].get(r, "").startswith("gap") else ""}">{e(d["covers"].get(r, "MISSING"))}</td></tr>' for r in need) + '</table>',
          '<h2>Contracts it offers</h2>' + ''.join(contract(c) for c in d['offers']),
          '<h2>Contracts it uses</h2><p class="ref">Full text, so the implementer needs no other page (Gate 6 point 22).</p>' + ''.join(contract(c) for c in d['uses']),
          '<h2>What exists already (collected, not new)</h2>',
          '<h3>Functions</h3><table><tr><th>ID</th><th>Function</th><th>In</th><th>Out</th></tr>' + ''.join(f'<tr><td>{x}</td><td>{e(fn[x]["name"])}</td><td class="ref">{e(", ".join(fn[x]["in"]))}</td><td class="ref">{e(", ".join(fn[x]["out"]))}</td></tr>' for x in v['functions']) + '</table>',
          f'<h3>Options of the winner</h3><p>{e(", ".join(v["options"]))}</p>',
          '<h3>Decision records</h3>' + ul([f'{r[0]}: {r[2]}' for r in decs]),
          '<h3>Budgets</h3>' + ul([f'{q}: {json.dumps(b["budget"], ensure_ascii=False)}' for q, b in a.items() if el in b['on'] and b.get('budget')]),
          '<h3>RAID entries naming it</h3>' + ul([f'{r[0]} ({r[1]}, P{r[3]} I{r[4]}): {r[2]}' for r in risks]),
          '<h3>Gate 5 points naming it</h3>' + ul([g.strip() for g in gpts]),
          '<h3>Gate 6 points naming it</h3>' + ul([g.strip() for g in g6]),
          '<p class="ref">Generated by <code>ch6/pages.py</code> from ch4, ch5 and ch6 data.</p></body></html>']
    open(f'ch6/pages/{eid}.html', 'w').write('\n'.join(p))
rows = ''.join(f'<tr><td><a href="{el.split()[0]}.html">{e(el)}</a></td><td>{d["depth"]}</td><td>{", ".join(d["offers"])}</td><td>{", ".join(d["uses"])}</td></tr>' for el, d in D.items())
open('ch6/pages/index.html', 'w').write(f'<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Chapter 6 designs</title><style>{CSS}</style></head><body><h1>Chapter 6: element designs</h1><table><tr><th>Element</th><th>Depth</th><th>Offers</th><th>Uses</th></tr>{rows}</table><h2>All contracts</h2>{"".join(contract(c) for c in C)}</body></html>')
print('pages:', sorted(os.listdir('ch6/pages')))
