"""Wrong answers of a kept function: with OBS_PURE=check most are refused, without it all are given. <python with obs> stale.py <obs>/src"""
import sys, dataclasses, threading, enum, time
sys.path.insert(0, sys.argv[1])
from obs.pure import NotPure, pure, PROCESS
def show(label, f):
    try: print(f"{label:52}", f())
    except (NotPure, Exception) as e: print(f"{label:52} REFUSED {type(e).__name__}: {str(e)[:110]}")

@pure(keep=PROCESS)
def text(x): return repr(x)
show("(1,) then (1.0,) then (True,)", lambda: (text((1,)), text((1.0,)), text((True,))))
show("0.0 then -0.0", lambda: (text(0.0), text(-0.0)))
show("frozenset({1}) then frozenset({True})", lambda: (text(frozenset({1})), text(frozenset({True}))))

class Account:
    def __init__(self, n): self.n = n
    @pure(keep=PROCESS)
    def double(self): return self.n * 2
def method():
    a = Account(1); one = a.double(); a.n = 50; return one, a.double(), "want (2, 100)"
show("method of an object that changes", method)

@dataclasses.dataclass(frozen=True)
class Note:
    name: str
    tags: list = dataclasses.field(default_factory=list, compare=False)
@pure(keep=PROCESS)
def tags(note): return len(note.tags)
show("frozen dataclass, field with compare=False", lambda: (tags(Note("a", [1])), tags(Note("a", [1, 2])), "want (1, 2)"))

@pure(keep=PROCESS)
def twice(f): return f() * 2
box = [1]
def closure(): return box[0]
def func():
    one = twice(closure); box[0] = 5; return one, twice(closure), "want (2, 10)"
show("a function handed in", func)

@pure(keep=PROCESS, shared=True)
def parsed(x): return {"a": [x]}
def shared():
    parsed(1)["a"].append(2); return parsed(1), "want {'a': [1]}"
show("shared answer changed by a caller", shared)
class V:
    def __init__(self): self.d = {}; self.f = lambda: 1
@pure(keep=PROCESS, shared=True)
def validator(x): return V()
def sharedobj():
    validator(1).d["x"] = 1; return validator(1).d, "want {}"
show("shared object that has no pickle, changed", sharedobj)

def threads():
    runs = []
    @pure(keep=PROCESS)
    def slow(x): runs.append(x); time.sleep(.05); return x
    ts = [threading.Thread(target=slow, args=(1,)) for _ in range(8)]
    [t.start() for t in ts]; [t.join() for t in ts]
    return len(runs), "bodies run for 8 threads, one key"
show("threads", threads)
