import json, html
d = json.load(open("box.json")); L = d["lines"]
cols = {"A": "#64748b", "B": "#0284c7", "C": "#16a34a", "D": "#d97706", "E": "#9333ea"}
h = ['<html><head><meta charset="utf-8"><style>body{font-family:Segoe UI,Arial,sans-serif;margin:24px;color:#0f172a;width:1900px}'
     'table{border-collapse:collapse;width:100%}td{border:1px solid #e2e8f0;padding:4px 6px;font-size:12px;vertical-align:top}'
     'td.r{background:#f1f5f9;font-weight:700;width:150px}td.s{width:130px;font-weight:600;background:#f8fafc}'
     '.c{display:inline-block;border:1px solid #cbd5e1;border-radius:6px;padding:3px 6px;margin:2px;background:white}'
     '.dot{display:inline-block;width:14px;height:14px;border-radius:7px;color:white;font-size:10px;text-align:center;line-height:14px;margin-left:2px;font-weight:700}'
     'h1{font-size:22px;margin:0 0 4px}p{margin:2px 0 12px;font-size:13px;color:#475569}</style></head><body>']
h.append('<h1>Step 4.4: the morphological box (iteration 2)</h1>')
h.append('<p>Fixed blocks in every line: the hub (embedded NATS), the RUNME script, the call listener, Go, Git, YAML, no CI, child sessions. '
         'Rows are the modules of 4.1, found by clustering once the five bus types (request, answer, item, settings, finding) are taken out as design rules; each sub-row is a facet, its cells the alternatives from the searches (IDs from rows/row-N.md, numbered by the subject group that searched them). '
         'Dots mark the candidate lines: ' + " ".join(f'<span class="dot" style="background:{cols[k[0]]}">{k[0]}</span> {html.escape(k[2:])}' for k in L) + '</p><table>')
for r, subs in d["rows"]:
    for j, (s, cells) in enumerate(subs):
        k = s.split()[0]
        row = '<tr>' + (f'<td class="r" rowspan="{len(subs)}">{html.escape(r)}</td>' if j == 0 else '') + f'<td class="s">{html.escape(s)}</td><td>'
        for i, c in enumerate(cells):
            dots = "".join(f'<span class="dot" style="background:{cols[n[0]]}">{n[0]}</span>' for n, line in L.items() if line[k] == i)
            row += f'<span class="c">{html.escape(c)}{dots}</span>'
        h.append(row + '</td></tr>')
h.append('</table><p style="margin-top:12px"><b>Excluded pair</b></p><table>')
for a, b, why in d["excluded"]:
    h.append(f'<tr><td>{html.escape(a)}</td><td>{html.escape(b)}</td><td>{html.escape(why)}</td></tr>')
h.append('</table><p style="margin-top:12px"><b>Conditions on one cell</b> (a line that picks the cell must meet it)</p><table>')
for c, need, why, _ in d["conditions"]:
    h.append(f'<tr><td>{html.escape(c)}</td><td>needs: {html.escape(need)}</td><td>{html.escape(why)}</td></tr>')
h.append('</table></body></html>')
open("box.html", "w").write("".join(h))
