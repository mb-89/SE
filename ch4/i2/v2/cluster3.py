# 4.1 clustering study, part 2: how far can the scores go, and what does it cost?
# Sweep: move one message type at a time onto the bus (the one that raises Q most), and record the cost of the bus.
import json, itertools
exec(open("cluster2.py").read().split("CASES = [")[0])
ALL = sorted({t for f in F for t in f["pub"] + f["sub"] if t not in ("*",)})
def run(dt):
    ids, S, rd = build(dt); g = best(ids, S); q, ins = score(ids, S, g)
    cross = crossing(g, dt)
    # cost of the bus: every function that reads a bus type depends on it; a change to a bus type reaches them all
    bus_deps = sum(1 for f in F for t in f["sub"] if t in dt and t != "log")
    return q, ins, g, cross, bus_deps
dt = {"log"}; rows = []
q, ins, g, cross, bd = run(dt); rows.append(("(start)", q, ins, len([x for x in g if len(x) > 1]), len(cross), len(dt) - 1, bd))
while True:
    left = [t for t in ALL if t not in dt]
    if not left: break
    cand = max(left, key=lambda t: run(dt | {t})[0])
    dt = dt | {cand}
    q, ins, g, cross, bd = run(dt)
    rows.append((cand, q, ins, len([x for x in g if len(x) > 1]), len(cross), len(dt) - 1, bd))
    if len(dt) > 13: break
print("| Type moved to the bus | Q | ties inside | modules (>1 fn) | narrow types crossing | bus types | functions' reads of bus types |")
for r in rows: print("| " + " | ".join(str(x) for x in r) + " |")
# hubs inside clusters: pairwise ties inside each module now, against one spoke per function with a local hub
DT = {"log", "request", "answer", "item", "settings", "finding"}
ids, S, rd = build(DT); g = best(ids, S)
print()
for gg in g:
    if len(gg) < 2: continue
    pairs = sum(1 for a, b in itertools.combinations(gg, 2) if (min(a, b), max(a, b)) in S or (a, b) in S or (b, a) in S)
    print([name[x] for x in gg], "pairs tied inside:", pairs, "of", len(gg) * (len(gg) - 1) // 2, "| with a local hub:", len(gg))
# whole system: point-to-point pairs tied vs one spoke per function (the hub as built)
ids0, S0, _ = build({"log"})
print("whole system: function pairs tied", len(S0), "of", len(ids0) * (len(ids0) - 1) // 2, "| hub spokes:", len(ids0))
