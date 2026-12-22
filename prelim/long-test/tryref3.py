"""The reference passes every check of round 3, part B."""
import os, sys
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import round3
ref = os.path.join(os.path.dirname(os.path.abspath(__file__)), "reference")
got = round3.run_checks(ref, 9)
print(len(got), "checks, fails:", [c["id"] for c in got if not c["ok"]])
print(got[0]["shown"][:400])
