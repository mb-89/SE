import json, math, html
d = json.load(open("model.json")); fns = d["functions"]
W, Hh = 1800, 1480; cx, cy = 820, 640
doors = [f for f in fns if f["kind"] == "door"]; core = [f for f in fns if f["kind"] == "core"]; hub = fns[0]
out = []
def box(x, y, w, h, fill, stroke, lines, bold=0):
    out.append(f'<rect x="{x-w/2}" y="{y-h/2}" width="{w}" height="{h}" rx="8" fill="{fill}" stroke="{stroke}" stroke-width="1.5"/>')
    n = len(lines); 
    for i, (t, size, weight, col) in enumerate(lines):
        out.append(f'<text x="{x}" y="{y - (n-1)*8 + i*16 + 4}" font-size="{size}" font-weight="{weight}" fill="{col}" text-anchor="middle">{html.escape(t)}</text>')
def place(items, a0, a1, r):
    res = []
    for i, f in enumerate(items):
        a = math.radians(a0 + (a1 - a0) * (i + 0.5) / len(items)); res.append((f, cx + r * math.cos(a), cy + r * math.sin(a), a))
    return res
P = place(doors, 120, 240, 420) + place(core, -78, 78 + 0.01, 0) 
# core: two columns on the right instead of a ring, to keep labels readable
P = place(doors, 115, 245, 430)
cols = [core[:7], core[7:]]
for ci, col in enumerate(cols):
    for i, f in enumerate(col):
        P.append((f, cx + 330 + ci * 330, 150 + ci * 75 + i * 150, None))
for f, x, y, a in P:
    out.insert(0, f'<line x1="{cx}" y1="{cy}" x2="{x}" y2="{y}" stroke="#94a3b8" stroke-width="2"/>')
    pub = "puts: " + ", ".join(f["pub"]); sub = "takes: " + ", ".join(f["sub"])
    fill, st = ("#fef3c7", "#d97706") if f["kind"] == "door" else ("#e0f2fe", "#0284c7")
    box(x, y, 250, 70, fill, st, [(f["id"].upper() + " " + f["name"], 14, 700, "#0f172a"), (pub, 11, 400, "#334155"), (sub, 11, 400, "#334155")])
    if f["outside"]:
        ox, oy = cx + 760 * math.cos(a), cy + 560 * math.sin(a)
        ox = x - 260
        out.insert(0, f'<line x1="{x}" y1="{y}" x2="{ox}" y2="{y}" stroke="#a8a29e" stroke-width="2" stroke-dasharray="5 4"/>')
        box(ox, y, 190, 50, "#f5f5f4", "#a8a29e", [(l, 11, 400, "#44403c") for l in f["outside"].split(": ")])
out.append(f'<circle cx="{cx}" cy="{cy}" r="85" fill="#1e293b"/>')
out.append(f'<text x="{cx}" y="{cy-6}" font-size="18" font-weight="700" fill="white" text-anchor="middle">H0 Hub</text>')
out.append(f'<text x="{cx}" y="{cy+16}" font-size="12" fill="#cbd5e1" text-anchor="middle">carries messages, logs them</text>')
# legend: message types
ly = 1330
out.append(f'<text x="40" y="{ly}" font-size="14" font-weight="700" fill="#0f172a">Message types on the hub ({len(d["messages"])})</text>')
for i, (k, v) in enumerate(d["messages"].items()):
    col, row = i % 3, i // 3
    out.append(f'<text x="{40 + col*590}" y="{ly + 24 + row*20}" font-size="12" fill="#334155"><tspan font-weight="700">{k}</tspan>: {html.escape(v[:78])}</text>')
s = d["side"][0]
box(1600, 90, 280, 50, "#f1f5f9", "#64748b", [(s[0].upper() + " " + s[1] + " (side tool)", 12, 700, "#0f172a"), ("standalone, not on the hub", 11, 400, "#334155")])
out.append('<text x="40" y="40" font-size="20" font-weight="700" fill="#0f172a">SE function structure: every function talks only to the hub</text>')
out.append('<text x="40" y="64" font-size="13" fill="#475569">Yellow: doors, the only functions that touch the outside (grey). Blue: core functions. Lines: one interface per function.</text>')
svg = f'<svg xmlns="http://www.w3.org/2000/svg" width="{W}" height="{Hh}" font-family="Segoe UI, Arial, sans-serif"><rect width="100%" height="100%" fill="white"/>' + "".join(out) + "</svg>"
open("functions-hub.svg", "w").write(svg)
