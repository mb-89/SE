"""Shows that the reference passes every check of round 2, and that an empty program fails each."""
import os, sys, tempfile
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import checks, round2
ref = os.path.join(os.path.dirname(os.path.abspath(__file__)), "reference")
print("fails:", [c["id"] for c in checks.run(ref, 9) if not c["ok"]], "crashes:", round2.crashes(ref), "of", len(checks.run(ref, 9)))
d = tempfile.mkdtemp(); os.mkdir(d + "/src"); open(d + "/src/ledger.py", "w").write("int('x')\n")
print("an empty program passes:", [c["id"] for c in checks.run(d, 9) if c["ok"]], "and crashes on", len(round2.crashes(d)), "of", len(round2.BAD))
