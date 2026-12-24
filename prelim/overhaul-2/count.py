#!/usr/bin/env python3
# traces: F22.g
"""Counts the lines of SE and of se-flow by module and kind, always in the same way: the baseline of the overhaul.

Usage: count.py [--flow <checkout of se-flow>] [--at <commit>] > lines.yaml
What is counted: each file that Git holds at the commit (HEAD when none is given), but pictures and other binary files.
lines: every line. code: for programs and tests, the lines that are not empty and no comment. Each file has one kind, the first
that fits:
  generated  a program writes it (the list below, a golden file, or its head says "Code generated")
  tests      a test, its data, and the kits that only tests use
  process    what SE's process, templates and module manifests say as data: se/process, se/std, module.yaml, CUE
  program    Go, JavaScript, CSS, HTML, Python and shell
  texts      Markdown
  settings   all the rest
"""
import collections, os, re, subprocess, sys, yaml

HERE = os.path.dirname(os.path.abspath(__file__))
MADE = re.compile(r'^se/tests/contracts/cases\.yaml$|msg/contract/(examples/)?testdata/replies\.json$|settings/testdata/same-values\.json$|fixtures/settings/all-defaults-from-manifests\.yaml$|\.golden(\.json|\.yaml)?$|(ids|entries)_gen\.go$|process/pins\.cue$|^board-export/|^\.flow/flow\.html$|^ch\d/.*\.json$|go\.sum$|uv\.lock$|package-lock\.json$|\.svg$')
TESTS = re.compile(r'_test\.go$|/testdata/|/testkit/|^se/tests/|^test/|(^|/)test_\w+\.py$|/examples/')
PROCESS = re.compile(r'^se/process/|^se/std/|/module\.yaml$|\.cue$|^flow\.json$|^\.flow/')
PROGRAM = re.compile(r'\.(go|c?js|mjs|css|html|py|sh|ps1|cmd|conf)$')
BINARY = re.compile(r'\.(png|jpe?g|gif|ico|woff2?|ttf|zip|exe|wasm|pdf)$')


def git(d, *a):
    return subprocess.run(['git', '-C', d, *a], capture_output=True, check=True).stdout


def kind(p, text):
    if MADE.search(p) or re.search(r'^(//|#|<!--).{0,40}Code generated .*DO NOT EDIT', text[:600], re.M):
        return 'generated'
    for k, r in (('tests', TESTS), ('process', PROCESS), ('program', PROGRAM)):
        if r.search(p):
            return k
    return 'texts' if p.endswith('.md') else 'settings'


def code(p, text):
    """The lines that are not empty and no comment."""
    if re.search(r'\.(go|c?js|mjs|css|cue)$', p):
        text = re.sub(r'^\s*/\*.*?\*/[ \t]*$', '', text, flags=re.S | re.M)
        return sum(1 for l in text.splitlines() if l.strip() and not l.lstrip().startswith('//'))
    if re.search(r'\.(py|sh|ps1|yaml|yml)$', p):
        return sum(1 for l in text.splitlines() if l.strip() and not l.lstrip().startswith('#'))
    return sum(1 for l in text.splitlines() if l.strip())


def module(p):
    """The folder that the file counts for: a package folder of SE with its parent, a folder of src or test in se-flow, else the first."""
    q = p.split('/')
    if q[:2] == ['se', 'internal']:
        return '/'.join(q[:4]) if len(q) > 4 and q[3] != 'testdata' else '/'.join(q[:3])
    if q[0] in ('se', 'src', 'test') and len(q) > 2:
        return '/'.join(q[:2])
    return q[0] if len(q) > 1 else '(top)'


def count(d, at):
    rows, files = collections.defaultdict(lambda: collections.defaultdict(lambda: [0, 0, 0])), []
    for l in git(d, 'ls-tree', '-r', at).decode().splitlines():
        (_mode, what, blob), p = l.split('\t')[0].split(), l.split('\t')[1]
        if what == 'blob' and not BINARY.search(p):
            files.append((blob, p))
    out = subprocess.run(['git', '-C', d, 'cat-file', '--batch'], input='\n'.join(b for b, _ in files).encode() + b'\n', capture_output=True, check=True).stdout
    pos, each = 0, {}
    for blob, p in files:
        end = out.index(b'\n', pos)
        size = int(out[pos:end].split()[2])
        raw, pos = out[end + 1:end + 1 + size], end + 2 + size
        if b'\0' in raw[:8000]:
            continue
        text = raw.decode('utf-8', 'replace')
        k, n = kind(p, text), len(text.splitlines())
        c = code(p, text)
        for i, v in enumerate((1, n, c)):
            rows[module(p)][k][i] += v
        each[p] = (k, n, c)
    return rows, each


def main(a):
    at = a[a.index('--at') + 1] if '--at' in a else 'HEAD'
    top = os.path.dirname(os.path.dirname(HERE))
    repos = {'se': (top, at)}
    if '--flow' in a:
        repos['se-flow'] = (a[a.index('--flow') + 1], 'HEAD')
    out = {}
    for name, (d, ref) in repos.items():
        rows, _ = count(d, ref)
        total = collections.defaultdict(lambda: [0, 0, 0])
        for m in rows.values():
            for k, v in m.items():
                for i in range(3):
                    total[k][i] += v[i]
        say = lambda v: dict(zip(('files', 'lines', 'code'), v))
        out[name] = {'commit': git(d, 'rev-parse', '--short=9', ref).decode().strip(),
                     'all': say([sum(v[i] for v in total.values()) for i in range(3)]),
                     'by_kind': {k: say(v) for k, v in sorted(total.items(), key=lambda x: -x[1][1])},
                     'by_module': {m: {k: say(v) for k, v in sorted(ks.items())} for m, ks in sorted(rows.items(), key=lambda x: -sum(v[1] for v in x[1].values()))}}
    print('# The lines of SE and se-flow at the start of the overhaul. count.py writes this file; its head says how it counts.')
    yaml.safe_dump(out, sys.stdout, sort_keys=False, width=140, default_flow_style=None)


if __name__ == '__main__':
    main(sys.argv[1:])
