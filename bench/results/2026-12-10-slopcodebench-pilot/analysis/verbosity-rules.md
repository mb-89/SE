# Verbosity by scb-check rule: SlopCodeBench pilot (10 Dec 2026)

Analysis of the existing pilot snapshots only: no new run, no model call. `scb-check` 0.1.3 (the version SlopCodeBench pins) was called through its Python API, as `scb-check check --report --include-all <snapshot>` does, on all 36 checkpoint snapshots. For every checkpoint the totals match SlopCodeBench's stored `verbosity`, `verbosity_flagged_sloc_lines` and `cloned_sloc_lines` exactly (`matches_stored` in the JSON lines). Script: `se/bench/scb/harness/verbosity_parts.py`.

Definitions. `verbosity` = `verbosity_flagged_sloc_lines` / `total_loc`. `total_loc` is scb-check's own count of source lines (SLOC) and is the denominator; SlopCodeBench's `sloc` (`scb_sloc`) is a different count and is not used. `verbosity_flagged_sloc_lines` is the union of the SLOC lines flagged by three sources: ast-grep rules, duplicated blocks (`cloned_sloc_lines`, rule `duplicate-structure`) and trivial wrappers. A line can be flagged by several rules, so per-rule line counts overlap; `only` counts the lines that no other rule flags. Per checkpoint values: [verbosity-parts.jsonl](verbosity-parts.jsonl).

## Totals over the 18 checkpoints

| Arm | total_loc | Flagged SLOC lines | From ast-grep rules | From clones | From trivial wrappers | Verbosity (sum flagged / sum total_loc) | Verbosity median |
|---|---|---|---|---|---|---|---|
| bare | 11559 | 4868 | 4653 | 366 | 128 | 0.421 | 0.293 |
| se | 11294 | 4160 | 3839 | 324 | 176 | 0.368 | 0.352 |

The se arm has fewer flagged lines in sum, but a higher median. Per problem:

| Task | Checkpoints where se > bare | bare flagged / total_loc (last checkpoint) | se flagged / total_loc (last checkpoint) |
|---|---|---|---|
| database_migration | 0 of 5 | 1054 / 1798 (0.586) | 576 / 1698 (0.339) |
| eve_route_planner | 3 of 3 | 272 / 1155 (0.235) | 351 / 847 (0.414) |
| execution_server | 6 of 6 | 239 / 670 (0.357) | 385 / 854 (0.451) |
| file_backup | 4 of 4 | 124 / 510 (0.243) | 169 / 548 (0.308) |

se is more verbose in 13 of 18 checkpoints: every checkpoint of execution_server, file_backup and eve_route_planner. In database_migration bare is far more verbose, mostly by `defensive-fstring-raise-heavy` (803 more lines flagged by that rule alone, over the 5 checkpoints); this makes the sums favour se.

## What makes the se arm's extra flagged lines

Over the 13 checkpoints where se is more verbose, se has 956 more flagged SLOC lines than bare. Per rule, se minus bare in those checkpoints (`lines` overlap between rules; `only` does not):

| Rule | Meaning | Findings, se − bare | SLOC lines, se − bare | Only-this-rule lines, se − bare |
|---|---|---|---|---|
| `defensive-try-soup-function` | Function body has 3+ `try/except` blocks | +11 | +507 | +199 |
| `defensive-fstring-raise-heavy` | Function body has 3+ `raise ...(f'...{var}...')` statements | +37 | +897 | +189 |
| `duplicate-structure` | duplicated syntax block | +51 | +195 | +58 |
| `repeated-if-continue` | Multiple `if: continue` guards | +0 | +69 | +55 |
| `verbose-list-append-loop` | Single-statement append loop | -6 | +33 | +29 |
| `defensive-validator-function` | Function body runs `if not isinstance(...): raise …` plus returns | +37 | +1104 | +28 |
| `manual-find-return-none` | `for x in it: if c: return r` | +6 | +18 | +21 |
| `trivial-wrapper[single-return-function]` | A function whose body is a single return: adds no behavior | +8 | +18 | +18 |
| `long-tuple-unpacking` | Unpacking 5+ values from a tuple | +9 | +18 | +16 |
| `conditional-same-target-append` | `if c: lst.append(a) else: lst.append(b)` | +4 | +12 | +12 |

Reading: the extra lines are defensive boilerplate in function-sized blocks: functions with three or more `try/except` blocks (`defensive-try-soup-function`), validators with many `raise ...(f'...')` (`defensive-fstring-raise-heavy`, `defensive-validator-function`), catch-all `except Exception` handlers (`defensive-except-exception-heavy`: +6 findings, 250 lines, all shared with other rules), plus duplicated blocks and `if ...: continue` ladders. Comments and docstrings are not the cause: scb-check 0.1.3 has no rule for comments that restate code or for docstrings, and its one comment rule, `section-banner-comment`, fired less in se (54) than in bare (108).

## Examples (se arm, last checkpoint of each problem)

### `defensive-try-soup-function`

Function body has 3+ `try/except` blocks — that is error-handling-as-control-flow. Rethink the contract or split the function.

`execution_server/checkpoint_6/snapshot/execution_server.py:467` (lines 467 to 514):

```python
def run_one(command, workdir, child_env, stdin, timeout):
    """Run one shell command; return (stdout, stderr, exit_code, duration, timed_out)."""
    start = time.monotonic()
    try:
        proc = subprocess.Popen(
            ["/bin/sh", "-c", command],
            cwd=workdir,
            env=child_env,
            stdin=subprocess.PIPE,
            stdout=subprocess.PIPE,
```

### `defensive-fstring-raise-heavy`

Function body has 3+ `raise ...(f'...{var}...')` statements; dense per-field validation belongs at the boundary, not in a helper.

`execution_server/checkpoint_6/snapshot/execution_server.py:248` (lines 248 to 254):

```python
def check_cmd(command, what):
    if not isinstance(command, str):
        raise bad(f"{what} must be a string", "INVALID_FIELD")
    if not command.strip():
        raise bad(f"{what} must be a non-empty string", "INVALID_FIELD")
    if "\x00" in command:
        raise bad(f"{what} must not contain NUL bytes", "INVALID_FIELD")
```

`file_backup/checkpoint_4/snapshot/backup_scheduler.py:82` (lines 82 to 99):

```python
def parse_hhmm(value, job_id: str) -> time:
    # Unquoted `03:30` is read by YAML 1.1 as a base-60 integer (210).
    if isinstance(value, bool):
        raise ScheduleError(f"job {job_id!r}: invalid 'at' time {value!r}")
    if isinstance(value, int):
        hours, minutes = divmod(value, 60)
    elif isinstance(value, time):
        return value.replace(second=0, microsecond=0, tzinfo=None)
    elif isinstance(value, str):
        m = re.fullmatch(r"\s*(\d{1,2}):(\d{2})(?::(\d{2}))?\s*", value)
```

`eve_route_planner/checkpoint_3/snapshot/hauling.py:904` (lines 904 to 962):

```python
def main(argv=None):
    argv = list(sys.argv[1:] if argv is None else argv)
    if argv and argv[0] == "contracts":
        return contracts_main(argv[1:])
    if argv and argv[0] == "plan":
        argv = argv[1:]
    p = argparse.ArgumentParser(prog="hauling.py plan",
                                description="Plan a hauling route in New Eden.")
    p.add_argument("start")
    p.add_argument("end")
```

### `defensive-except-exception-heavy`

Function body has 2+ `except Exception:` / bare `except:` clauses; catching-everything multiple times in one function is a paranoia smell.

`execution_server/checkpoint_6/snapshot/execution_server.py:913` (lines 913 to 958):

```python
def dispatch(self, method):
        path = self.path_only()
        routes = {"/v1/execute": "POST", "/v1/environment": "POST",
                  "/v1/stats/execution": "GET"}
        try:
            if path not in routes:
                # Drain any body so keep-alive stays consistent.
                if method == "POST":
                    try:
                        self.read_body()
```

### `duplicate-structure`

duplicated syntax block

`execution_server/checkpoint_6/snapshot/execution_server.py:189` (lines 189 to 191):

```python
    for k, v in files.items():
        check_path(k)
        encoded[k] = encode_file(k, v)
```

`file_backup/checkpoint_4/snapshot/backup_scheduler.py:73` (lines 73 to 76):

```python
    try:
        dt = datetime.fromisoformat(text)
    except ValueError as exc:
```

### `repeated-if-continue`

Multiple `if: continue` guards - combine with `or` or filter via comprehension

`eve_route_planner/checkpoint_3/snapshot/hauling.py:738` (lines 738 to 812):

```python
for c in order:
            if c["m3"] > cap + EPS:
                continue
            if self.max_value is not None and c["value"] > self.max_value + EPS:
                continue
            P, D = c["sloc"], c["eloc"]
            if self.leg(P, D) is None:
                continue
            n = len(ev)
            holds, values = [], []
```

## All rules that fired, arm bare (sum over 18 checkpoints, sorted by findings)

| Rule | Meaning | Findings | SLOC lines | Only-this-rule lines |
|---|---|---|---|---|
| `isinstance-guard-raise` | Inline `if not isinstance(x, T): raise …` guards police caller types in core logic | 124 | 257 | 8 |
| `section-banner-comment` | Decorative section banner comment | 108 | 0 | 0 |
| `raise-guard-ladder` | Back-to-back `if <cond>: raise ...` guard clauses that raise different error messages are … | 98 | 199 | 12 |
| `consecutive-if-same-variable` | Consecutive `if` on same variable | 91 | 575 | 74 |
| `duplicate-structure` | duplicated syntax block | 91 | 366 | 97 |
| `verbose-none-default` | `if x is None: x = default` | 73 | 192 | 36 |
| `isinstance-bool-exclusion` | `isinstance(x, bool)` | 66 | 66 | 4 |
| `trivial-wrapper[single-return-function]` | A function whose body is a single return: adds no behavior | 60 | 128 | 118 |
| `defensive-fstring-raise-heavy` | Function body has 3+ `raise ...(f'...{var}...')` statements | 52 | 2483 | 803 |
| `function-with-many-type-guards` | Function has 3+ `if not isinstance / if x is None: raise` guard clauses before doing work | 43 | 1862 | 223 |
| `verbose-list-append-loop` | Single-statement append loop | 37 | 177 | 80 |
| `bool-numeric-triple-guard` | isinstance bool guard combined with numeric isinstance | 36 | 28 | 0 |
| `if-none-raise` | `if x is None: raise` | 30 | 78 | 10 |
| `verbose-or-return` | `if x: return True` | 28 | 56 | 56 |
| `except-pass-silence` | except clause with bare pass silently swallows errors | 25 | 50 | 48 |
| `defensive-validator-function` | Function body runs `if not isinstance(...): raise …` plus returns | 24 | 1007 | 0 |
| `defensive-function-isinstance-heavy` | Function has 2+ `isinstance` checks in its body | 22 | 1529 | 179 |
| `dict-get-default-none` | `d.get(k, None)` | 22 | 22 | 0 |
| `verbose-dict-update` | Single-statement `d[k] = v` loop | 21 | 76 | 59 |
| `dict-get-empty-dict-default` | `d.get(k, {})` | 20 | 20 | 7 |
| `redundant-return-none` | `return None` at end of function | 17 | 17 | 17 |
| `defensive-isinstance-raise-heavy` | Function body runs 3+ `if not isinstance(...): raise` checks | 15 | 1211 | 0 |
| `empty-exception-subclass` | Empty Error/Exception/Warning subclass | 13 | 20 | 20 |
| `none-continue-in-loop` | `if x is None: continue` inside a loop is defensive null-skipping | 13 | 26 | 20 |
| `consecutive-append-calls` | Consecutive `.append()` calls | 12 | 12 | 12 |
| `nested-if-no-else` | Nested `if` is the only statement in outer `if` body and neither has `else` | 12 | 73 | 45 |
| `get-then-none-check` | `v = d.get(k)` | 11 | 22 | 2 |
| `pragma-no-cover-defensive` | pragma no cover suppresses coverage on dead branches | 11 | 11 | 10 |
| `redundant-continue` | `continue` at end of loop body | 10 | 65 | 65 |
| `type-probe-ladder` | Two `if isinstance(same_var, T): …` branches back-to-back are a type-probe ladder | 10 | 20 | 1 |
| `verbose-string-literal-plus-str` | `'...' + str(x)` | 10 | 5 | 0 |
| `isinstance-return-ladder` | `isinstance` ladder returning literals | 9 | 18 | 0 |
| `long-tuple-unpacking` | Unpacking 5+ values from a tuple | 9 | 9 | 8 |
| `chained-none-check` | `x is not None and y is not None` | 8 | 5 | 0 |
| `defensive-try-soup-function` | Function body has 3+ `try/except` blocks | 8 | 568 | 107 |
| `manual-find-return-none` | `for x in it: if c: return r` | 7 | 21 | 18 |
| `dict-get-zero-default` | `d.get(k, 0)` | 6 | 6 | 2 |
| `nested-guard-invert` | Nested `if` early-exit guard with sibling code in outer `if` body | 6 | 48 | 44 |
| `repeated-if-return-error` | Repeated `if: return error` checks | 6 | 18 | 15 |
| `ternary-none-comparison` | `v if x is None else o` | 6 | 6 | 6 |
| `fetchone-none-check` | `row = cursor.fetchone()` | 5 | 10 | 0 |
| `init-populate-iterate-list` | Create-append-iterate `unique_multi` | 5 | 10 | 0 |
| `repeated-if-continue` | Multiple `if: continue` guards | 5 | 72 | 63 |
| `conditional-same-target-append` | `if c: lst.append(a) else: lst.append(b)` | 4 | 24 | 24 |
| `frozenset-list-wrap` | `frozenset([...])` | 4 | 4 | 4 |
| `go-style-err-tuple-return` | `return None, error_msg` / `return None, None` Go-style dual-return open-codes an ad-hoc r… | 4 | 4 | 4 |
| `len-arity-raise` | `if len(args) != N: raise …` open-codes arity checks | 4 | 17 | 2 |
| `oswalk-relpath-sep-replace` | `os.walk` + `os.path.relpath` + `.replace(os.sep, '/')` | 4 | 24 | 24 |
| `manual-line-continuation-join` | `line += ' ' + part` in loop | 3 | 3 | 3 |
| `multi-none-or-chain` | `if a is None or b is None [or c is None]: return/raise/continue` is defensive multi-arg n… | 3 | 6 | 6 |
| `verbose-dict-elif-updates` | `d[k] = v` in each if/elif branch | 3 | 51 | 39 |
| `deep-dict-access` | 4+ levels of `d[a][b][c][d]` | 2 | 2 | 2 |
| `defensive-if-return-same` | `if x: return x` | 2 | 4 | 0 |
| `except-bare-reraise` | Catching an exception only to re-raise it adds noise | 2 | 4 | 0 |
| `manual-dict-counter-if-else` | Manual dict counter | 2 | 2 | 0 |
| `slice-assign-listcomp-self` | `lst[:] = [.. for .. in lst]` mutates a list while reading it | 2 | 2 | 2 |
| `dict-from-pairs-loop` | `for k, v in pairs: d[k] = v` | 1 | 3 | 0 |
| `dict-get-empty-list-default` | `d.get(k, [])` | 1 | 1 | 1 |
| `guard-return-none` | `if x is None: return None` followed by another `return` | 1 | 2 | 2 |
| `list-extend-from-loop` | `for x in it: lst.append(x)` | 1 | 2 | 0 |
| `return-none-guard-ladder` | Back-to-back `if …: return None` guard clauses treat Optional as a pervasive escape hatch | 1 | 2 | 2 |
| `unnecessary-list-call` | `for x in list(iterable)` | 1 | 3 | 0 |
| `wrap-raise-fstring` | `except X as e: raise MyError(f'…: {e}') from e` renames exceptions for cosmetics | 1 | 2 | 0 |

## All rules that fired, arm se (sum over 18 checkpoints, sorted by findings)

| Rule | Meaning | Findings | SLOC lines | Only-this-rule lines |
|---|---|---|---|---|
| `isinstance-guard-raise` | Inline `if not isinstance(x, T): raise …` guards police caller types in core logic | 173 | 364 | 8 |
| `raise-guard-ladder` | Back-to-back `if <cond>: raise ...` guard clauses that raise different error messages are … | 98 | 221 | 36 |
| `duplicate-structure` | duplicated syntax block | 89 | 324 | 150 |
| `trivial-wrapper[single-return-function]` | A function whose body is a single return: adds no behavior | 78 | 176 | 171 |
| `function-with-many-type-guards` | Function has 3+ `if not isinstance / if x is None: raise` guard clauses before doing work | 70 | 1811 | 227 |
| `section-banner-comment` | Decorative section banner comment | 54 | 0 | 0 |
| `verbose-none-default` | `if x is None: x = default` | 53 | 108 | 6 |
| `except-pass-silence` | except clause with bare pass silently swallows errors | 52 | 104 | 14 |
| `get-then-none-check` | `v = d.get(k)` | 52 | 106 | 12 |
| `consecutive-if-same-variable` | Consecutive `if` on same variable | 46 | 297 | 40 |
| `isinstance-bool-exclusion` | `isinstance(x, bool)` | 43 | 43 | 0 |
| `defensive-fstring-raise-heavy` | Function body has 3+ `raise ...(f'...{var}...')` statements | 37 | 897 | 189 |
| `defensive-validator-function` | Function body runs `if not isinstance(...): raise …` plus returns | 37 | 1104 | 28 |
| `defensive-function-isinstance-heavy` | Function has 2+ `isinstance` checks in its body | 27 | 1371 | 82 |
| `ternary-none-comparison` | `v if x is None else o` | 22 | 25 | 9 |
| `none-continue-in-loop` | `if x is None: continue` inside a loop is defensive null-skipping | 21 | 42 | 24 |
| `defensive-isinstance-raise-heavy` | Function body runs 3+ `if not isinstance(...): raise` checks | 20 | 1126 | 0 |
| `redundant-return-none` | `return None` at end of function | 19 | 19 | 19 |
| `long-tuple-unpacking` | Unpacking 5+ values from a tuple | 18 | 27 | 24 |
| `wrap-raise-fstring` | `except X as e: raise MyError(f'…: {e}') from e` renames exceptions for cosmetics | 18 | 40 | 0 |
| `type-probe-ladder` | Two `if isinstance(same_var, T): …` branches back-to-back are a type-probe ladder | 17 | 62 | 0 |
| `defensive-try-soup-function` | Function body has 3+ `try/except` blocks | 14 | 706 | 378 |
| `if-none-raise` | `if x is None: raise` | 14 | 28 | 8 |
| `consecutive-append-calls` | Consecutive `.append()` calls | 13 | 15 | 13 |
| `manual-find-return-none` | `for x in it: if c: return r` | 13 | 40 | 40 |
| `nested-if-no-else` | Nested `if` is the only statement in outer `if` body and neither has `else` | 12 | 96 | 48 |
| `verbose-list-append-loop` | Single-statement append loop | 12 | 97 | 66 |
| `double-guard-same-value` | `if not isinstance(x, T): raise` + `if not x: raise` | 11 | 22 | 0 |
| `empty-exception-subclass` | Empty Error/Exception/Warning subclass | 11 | 13 | 13 |
| `nested-guard-invert` | Nested `if` early-exit guard with sibling code in outer `if` body | 11 | 133 | 46 |
| `pragma-no-cover-defensive` | pragma no cover suppresses coverage on dead branches | 10 | 10 | 4 |
| `verbose-dict-update` | Single-statement `d[k] = v` loop | 10 | 57 | 50 |
| `conditional-same-target-append` | `if c: lst.append(a) else: lst.append(b)` | 8 | 36 | 36 |
| `len-arity-raise` | `if len(args) != N: raise …` open-codes arity checks | 7 | 20 | 2 |
| `bool-numeric-triple-guard` | isinstance bool guard combined with numeric isinstance | 6 | 6 | 0 |
| `defensive-except-exception-heavy` | Function body has 2+ `except Exception:` / bare `except:` clauses | 6 | 250 | 0 |
| `redundant-none-empty-check` | `x is not None and x != ''` | 6 | 5 | 5 |
| `oswalk-relpath-sep-replace` | `os.walk` + `os.path.relpath` + `.replace(os.sep, '/')` | 5 | 40 | 22 |
| `chained-none-check` | `x is not None and y is not None` | 4 | 2 | 2 |
| `dict-get-zero-default` | `d.get(k, 0)` | 4 | 4 | 0 |
| `isinstance-return-ladder` | `isinstance` ladder returning literals | 4 | 8 | 0 |
| `multi-none-or-chain` | `if a is None or b is None [or c is None]: return/raise/continue` is defensive multi-arg n… | 4 | 8 | 0 |
| `repeated-dict-key-assignment` | Repeated `d[k] = f(...)` lines | 4 | 4 | 0 |
| `dict-get-empty-list-default` | `d.get(k, [])` | 3 | 3 | 2 |
| `redundant-continue` | `continue` at end of loop body | 3 | 48 | 26 |
| `verbose-dict-elif-updates` | `d[k] = v` in each if/elif branch | 3 | 87 | 54 |
| `verbose-or-return` | `if x: return True` | 3 | 6 | 0 |
| `except-bare-reraise` | Catching an exception only to re-raise it adds noise | 2 | 4 | 4 |
| `fetchone-none-check` | `row = cursor.fetchone()` | 2 | 4 | 4 |
| `init-populate-iterate-list` | Create-append-iterate `unique_multi` | 2 | 4 | 4 |
| `manual-dict-setdefault` | `if k not in d: d[k] = v` | 2 | 4 | 4 |
| `verbose-string-literal-plus-str` | `'...' + str(x)` | 2 | 2 | 2 |
| `fixed-chunk-file-hash` | `while True: chunk = f.read(N)` | 1 | 5 | 5 |
| `repeated-if-continue` | Multiple `if: continue` guards | 1 | 75 | 61 |
| `slice-assign-listcomp-self` | `lst[:] = [.. for .. in lst]` mutates a list while reading it | 1 | 2 | 0 |
| `verbose-and-return` | `if not x: return False` | 1 | 2 | 2 |

