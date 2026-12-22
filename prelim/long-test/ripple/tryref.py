"""Shows for each change what the untouched project and the reference solution pass: tryref.py SDIST FOLDER."""
import os, shutil, sys
from concurrent.futures import ThreadPoolExecutor

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
import build, key, reference

base = os.path.join(sys.argv[2], "base")
shutil.rmtree(sys.argv[2], ignore_errors=True)
build.build(sys.argv[1], base, "records")


def one(change):
    tool = os.path.join(sys.argv[2], change)
    shutil.copytree(base, tool)
    reference.apply(tool, change)
    return change, key.CHECKS[change](base), key.CHECKS[change](tool)


with ThreadPoolExecutor(4) as pool:
    for change, (r0, t0), (r1, t1) in pool.map(one, key.CHECKS):
        print(f"{change:10} ripples {len(r0)}: before {sum(r0.values())}, after {sum(r1.values())}; traps {len(t0)}: before {sum(t0.values())}, after {sum(t1.values())}",
              [k for k, v in r0.items() if v], [k for d in (r1, t1) for k, v in d.items() if not v], [k for k, v in t0.items() if not v])
