"""20 more hidden inputs and 2 functions that are right, against the check. OBS_PURE=check <python with obs> planted2.py <obs>/src"""
import sys, types, os, tempfile, pathlib
sys.path.insert(0, sys.argv[1])
from obs.pure import NotPure, pure, PROCESS
os.environ["REVIEW_X"] = "one"
SOURCE = '''
import os, time, functools, dataclasses, threading, pathlib, tempfile, sys, sqlite3, locale, platform, concurrent.futures as cf, queue
from os import environ as ENV
from time import monotonic
CONF = None
COUNT = 0
FILE = pathlib.Path(tempfile.mkstemp()[1]); FILE.write_text("a")
class Holder: value = 1
H = Holder()
@functools.cache
def _config(): return os.environ.get("REVIEW_X"), FILE.read_text()
def reads_env_and_file_through_a_cached_helper(x): return _config()
def reads_env_and_file_once_into_a_global(x):
    global CONF
    if CONF is None: CONF = os.environ["REVIEW_X"] + FILE.read_text()
    return CONF
def reads_environ_bound_at_import(x): return ENV.get("REVIEW_X")
def mutable_default_that_grows(x, seen=[]):
    if x not in seen: seen.append(x)
    return tuple(seen)
def counts_in_an_int_global(x):
    global COUNT; COUNT += 1; return x
def writes_an_object_global(x): H.value += 1; return x
def reads_an_object_global(x): return H.value > 0
def writes_a_function_attribute(x): writes_a_function_attribute.n = x; return x
def stat_of_a_file(x): return FILE.stat().st_size
def chmods_a_file(x): FILE.chmod(0o600); return x
def symlinks(x):
    p = str(FILE) + "l"
    if os.path.islink(p): return x
    os.symlink(FILE, p); return x
def monotonic_minutes(x): return int(monotonic() // 60)
def perf_counter_in_the_answer_rounded(x): return time.perf_counter() > 0
def swallows_the_time_zone(x): return time.mktime((2026, 1, 1, 0, 0, 0, 0, 0, 0))
def reads_sys_argv(x): return sys.argv[0]
POOL = cf.ThreadPoolExecutor(1); POOL.submit(int).result()
def reads_a_file_in_a_warm_thread(x): return POOL.submit(FILE.read_text).result()
def random_seeded_from_instance(x):
    import random; return random.Random().random() > 2
def impure_only_for_one_argument(x): return x if x != 99 else FILE.read_text()
def raises_with_the_clock_hidden(x): raise ValueError("no")
def locale_name(x): return locale.getlocale()
def hash_of_text(x): return hash("obs")
def recursion(x): return 1 if x <= 0 else recursion(x - 1) + 1
'''
m = types.ModuleType("obs._planted2"); m.__package__ = "obs"; sys.modules["obs._planted2"] = m
exec(compile(SOURCE, "planted2", "exec"), vars(m))
for name, f in list(vars(m).items()):
    if isinstance(f, types.FunctionType) and f.__module__ in ("obs._planted2",) and not name.startswith("_"):
        try:
            g = pure(f)
            try:
                g(1)
            except ValueError: print(f"{name:46} raises its own error (right)"); continue
            print(f"{name:46} passes")
        except NotPure as e:
            print(f"{name:46} REFUSED {str(e).split(' is marked pure and ')[1].split('. Expected')[0][:80]}")
