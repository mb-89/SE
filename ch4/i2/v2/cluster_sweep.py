# Picture of the sweep in cluster3.py: Q and the reads of bus types as types move onto the bus; our choice marked.
import subprocess
txt = subprocess.run(["python3", "-I", "cluster3.py"], capture_output=True, text=True).stdout
D = []
for l in txt.split("\n\n")[0].split("\n")[1:]:
    c = [x.strip() for x in l.strip("|").split("|")]; D.append((c[0], float(c[1]), int(c[6])))
W, H, L, T = 1100, 540, 90, 70; pw, ph = 900, 330
x = lambda i: L + pw * i / (len(D) - 1); yq = lambda v: T + ph - ph * v / 0.7; yr = lambda v: T + ph - ph * v / 55
o = [f'<svg xmlns="http://www.w3.org/2000/svg" width="{W}" height="{H}" font-family="Segoe UI, Arial, sans-serif"><rect width="{W}" height="{H}" fill="white"/>',
     '<text x="20" y="32" font-size="20" font-weight="700">Moving message types onto the bus: the score rises, and so does what everyone depends on</text>']
for v in (0, 0.2, 0.4, 0.6):
    o.append(f'<line x1="{L}" x2="{L+pw}" y1="{yq(v)}" y2="{yq(v)}" stroke="#f1f5f9"/><text x="{L-8}" y="{yq(v)+4}" font-size="11" text-anchor="end" fill="#2563eb">{v}</text>')
for k in (0, 20, 40):
    o.append(f'<text x="{L+pw+8}" y="{yr(k)+4}" font-size="11" fill="#dc2626">{k}</text>')
o.append(f'<text x="{L-60}" y="{T-14}" font-size="12" fill="#2563eb">modularity Q (solid)</text><text x="{L+pw-60}" y="{T-14}" font-size="12" fill="#dc2626">reads of bus types (dashed)</text>')
o.append(f'<polyline points="{" ".join(f"{x(i)},{yq(d[1])}" for i, d in enumerate(D))}" fill="none" stroke="#2563eb" stroke-width="3"/>')
o.append(f'<polyline points="{" ".join(f"{x(i)},{yr(d[2])}" for i, d in enumerate(D))}" fill="none" stroke="#dc2626" stroke-width="3" stroke-dasharray="6 4"/>')
for i, d in enumerate(D):
    o.append(f'<circle cx="{x(i)}" cy="{yq(d[1])}" r="4" fill="#2563eb"/><text transform="translate({x(i)+4},{T+ph+14}) rotate(40)" font-size="12" fill="#334155">{d[0]}</text>')
# our choice: request, answer, item, settings, finding on the bus (5 types): Q 0.387, 34 reads
o.append(f'<circle cx="{x(5)}" cy="{yq(0.387)}" r="8" fill="none" stroke="#16a34a" stroke-width="3"/><circle cx="{x(5)}" cy="{yr(34)}" r="8" fill="none" stroke="#16a34a" stroke-width="3"/>')
o.append(f'<text x="{x(5)+14}" y="{yq(0.387)+26}" font-size="13" fill="#166534" font-weight="700">our choice: request, answer, item, settings, finding</text>')
o.append(f'<text x="{x(5)+14}" y="{yq(0.387)+44}" font-size="13" fill="#166534">Q 0.39 with 34 reads of bus types</text>')
o.append(f'<text x="20" y="{H-14}" font-size="13" fill="#475569">Left to right: the type that raises Q most moves next. At the far right everything is on the bus: one module, Q = 0, a shared database.</text></svg>')
s = "\n".join(o); open("cluster-sweep.html", "w").write('<html><body style="margin:0">' + s + "</body></html>")
