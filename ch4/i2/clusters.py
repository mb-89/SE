# Proposed clusters (the rows of 4.4), by judgment over the derived function DSM. Prints the cluster DSM.
import json
d = json.load(open('functions.json')); o = json.load(open('step41.out.json'))
K = {
 "K1 Install and life cycle": ["f01","f02","f03","f05","f47"],
 "K2 Session binding": ["f04","f48","f25"],
 "K3 Project state": ["f08","f09","f10","f11"],
 "K4 Step resolution": ["f06","f07","f12","f13"],
 "K5 Settings and explain": ["f14","f15","f16"],
 "K6 Item model": ["f17","f18","f41","f42"],
 "K7 Checks and guards": ["f19","f20","f21","f24"],
 "K8 Trace and tests": ["f22","f23","f26","f27"],
 "K9 Inner loop": ["f33","f34","f37"],
 "K10 Flow": ["f35","f36"],
 "K11 Release": ["f38"],
 "K12 Learning": ["f28","f29","f30","f31","f32"],
 "K13 Exchange with colleagues": ["f39","f40"],
 "K14 Gates": ["f45","f46"],
 "K15 Call listener": ["f43","f44"],
}
fns = {f["id"]: f for f in d["functions"]}
assert sorted(sum(K.values(), [])) == sorted(fns), set(fns) - set(sum(K.values(), []))
of = {f: k for k, v in K.items() for f in v}
names = list(K)
via = {}
for a in fns.values():
    for b in fns.values():
        if of[a["id"]] == of[b["id"]]: continue
        for fl in set(a["out"]) & set(b["in"]):
            if fl in ("repo", "installation"): continue
            via.setdefault((of[a["id"]], of[b["id"]]), set()).add(fl)
short = [n.split()[0] for n in names]
print("| from \\ to | " + " | ".join(short) + " |"); print("|---" * (len(short) + 1) + "|")
for a in names:
    print(f"| {a.split()[0]} | " + " | ".join(str(len(via.get((a, b), ()))) if (a, b) in via else "" for b in names) + " |")
print()
for (a, b), fl in sorted(via.items()): print(a.split()[0], "->", b.split()[0], ", ".join(sorted(fl)))
