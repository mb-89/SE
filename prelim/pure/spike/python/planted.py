"""Which impure functions does OBS_PURE=check of obs/pure.py refuse? OBS_PURE=check python planted.py <obs>/src"""
import sys, types
sys.path.insert(0, sys.argv[1])
from obs.pure import NotPure, pure, PROCESS
SOURCE = '''
import os, random, subprocess, sys, tempfile, time, datetime, pathlib
FILE = pathlib.Path(tempfile.mkstemp()[1]); PACKAGE = pathlib.Path(sys.modules["obs"].__file__)
LOG, MODE = [], ["a"]
def clean(x): return x + 1
def reads_a_package_file(x): return PACKAGE.read_text()
def reads_a_file(x): return FILE.read_text()
def asks_whether_a_file_exists(x): return FILE.exists()
def lists_a_folder(x): return os.listdir(FILE.parent)[:0]
def starts_a_process(x): return subprocess.run(["true"]).returncode
def gives_the_clock(x): return time.time_ns()
def gives_the_date_by_datetime(x): return str(datetime.date.today())
def gives_random(x): return random.random()
def reads_the_environment(x): return os.environ.get("HOME")
def prints(x): print(end="")
def counts_in_a_global(x): LOG.append(x)
def reads_a_global_that_changes(x): return MODE[0]
def gives_id(x): return id(object())
def gives_a_set_order(x): return list({"a", "b", "c", "d", "e"})
def changes_its_argument(x): x.append(1)
'''
planted = types.ModuleType("obs._planted"); planted.__package__ = "obs"; sys.modules["obs._planted"] = planted
exec(compile(SOURCE, "planted", "exec"), vars(planted))
for name, f in list(vars(planted).items()):
    if isinstance(f, types.FunctionType):
        try:
            pure(f)([] if name == "changes_its_argument" else 1); print(f"{name:32} passes")
        except NotPure as error:
            print(f"{name:32} REFUSED {str(error).split(' is marked pure and ')[1].split('. Expected')[0][:90]}")
@pure(keep=PROCESS, shared=True)
def shared(x): return {"a": [x]}
shared(1)["a"].append(2)
try: shared(1); print("a caller's change            passes")
except NotPure as error: print("a caller's change                REFUSED", str(error)[:70])
