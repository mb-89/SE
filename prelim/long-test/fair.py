"""The fair view: fair.py ROOT. It counts each fact once per chain, and takes the turns out in which the owner only said again
what was said before (the simulated owner could not explain what was still wrong)."""
import glob, json, os, re, sys

for f in sorted(glob.glob(sys.argv[1] + "/*/log.jsonl")):
    told, loop, cost, read, wrote = set(), 0, 0.0, 0, 0
    for l in open(f):
        r = json.loads(l)
        ids = r["corrected"][:]
        for m in r["messages"]:
            bullets = re.findall(r"^- (.*)$", m["owner"], re.M) if m["owner"].startswith("I tried it") else []
            new = [b for b in bullets if b not in told]
            told |= set(bullets)
            if bullets and not new:
                loop += 1
                continue
            cost += m["dollars"]
            read += len(m["agent"].split())
            wrote += len(m["owner"].split())
    print(os.path.basename(os.path.dirname(f)), "| facts sent back", len(told), "| repeated turns", loop, f"| ${cost:.2f}",
          f"| read {read} written {wrote} | person {read / 200 + wrote / 30:.0f} min")
