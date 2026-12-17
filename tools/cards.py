#!/usr/bin/env python3
"""The card writer (CS1): writes one GitHub issue per work package of the plan, in the shape the cockpit reads
(tools/cockpit/cockpit.html, CP1.md): front matter with estimate_min, the versions list, an Outcome sentence and
`## For the person`.

What it does, per package of ch6/i2/packages.yaml, in plan order:
- no issue yet: create it (closed and se:output-blessed when the package is done: its file has `## Design output`, DEC-U80);
- an open issue with no state label (a plan card no worker took): write its body again when the card changed or
  the body is not in shape; the versions list keeps its rows and gets one more;
- an open issue with a state label (a worker's body): never written; listed when its body has no estimate_min;
- a closed issue: never touched.
Then it links each open issue to its open dependencies with GitHub's "blocked by".

Dry run by default: it reads GitHub and prints what it would change. --go writes. The plan comes from the
integration branch (--ref), or from a file (--plan, --packages-dir).

Usage: python3 tools/cards.py [--go] [--show ID] [--ref REF | --plan FILE --packages-dir DIR] [--date YYYY-MM-DD]
Tests: python3 -m unittest discover -s tools -p 'test_*.py'"""
import argparse
import datetime
import json
import os
import re
import subprocess
import sys
import time

import yaml

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.dirname(HERE)
sys.path.insert(0, os.path.join(ROOT, 'ch6', 'i2'))
import verify65  # noqa: E402  (one reader of the plan, with its refusals)

SE, SB = 'mb-89/SE', 'mb-89/se-sandbox'
REF = 'origin/claude/happy-tesla-va0d5i-night'
# se:accepted is the old name of se:output-blessed on older issues: the same state, for good (CP1.7, DEC-U88).
STATES = ('se:design', 'se:wait-input', 'se:input-blessed', 'se:build', 'se:wait-output', 'se:sent-back',
          'se:output-blessed', 'se:accepted')
VERSIONS_HEAD = ['## Versions', '', '| Version | Date | Event | What changed |', '|---|---|---|---|']


# ---------- the plan ----------
def load_plan(text):
    """The packages of the plan as (pk, order). Refuses a plan that verify65 refuses (no estimate, a duplicate id)."""
    y, P, errors = verify65.load_plan(text)
    if errors:
        sys.exit('the plan is refused:\n' + '\n'.join(errors))
    titles = {gid: g.get('title') for gid, g in y['groups'].items()}
    pk = {pid: dict(p, gtitle=titles.get(p['group'])) for pid, p in P.items()}
    return pk, list(P)


def deps(pk, pid):
    """The packages pid waits on; a group id in `in` stands for all its packages."""
    out = []
    for d in pk[pid].get('in') or []:
        out += [d] if d in pk else [x for x in pk if pk[x]['group'] == d]
    return [d for d in dict.fromkeys(out) if d != pid]


# ---------- the body ----------
def _flow(v):
    """One YAML value on one line, quoted only where YAML needs it."""
    t = yaml.safe_dump(v, default_flow_style=True, allow_unicode=True, width=10 ** 6).strip()
    return t[:-3].strip() if t.endswith('\n...') else t


def _sentence(t):
    t = ' '.join(str(t or '').split())
    t = t[:1].upper() + t[1:]
    return t if t.endswith(('.', '!', '?')) else t + '.'


def card_body(pid, p, done, date, rows=None):
    """The issue body of a plan card. rows: the version rows to keep (a rewrite); the new row comes after them."""
    fm = {'id': pid, 'title': p['title'], 'group': p['group'], 'kind': p.get('kind'), 'serves': p.get('serves') or [],
          'in': p.get('in') or [], 'where': p.get('where') or [], 'estimate_min': p['estimate_min']}
    rows = list(rows or [])
    event, what = ('Plan card', 'Written from the plan.') if not rows else ('Plan card again', 'Written again from the plan.')
    rows.append(f'| v{len(rows) + 1} | {date} | {event} | {what} |')
    status = ('Done: built and merged in the night branch.' if done else
              'Not designed yet. This is the plan card; a worker writes the design input when the package is ready.')
    L = ['---'] + [f'{k}: {_flow(v)}' for k, v in fm.items() if v is not None] + ['---']
    L += VERSIONS_HEAD + rows + ['', f'# {pid} {p["title"]}', '', f'**Outcome:** {_sentence(p.get("do"))}', '',
                                 '## For the person', '', f'- {status}', f'- Delivers: {_sentence(p.get("out"))}']
    if p.get('serves'):
        L.append(f'- Serves: {", ".join(map(str, p["serves"]))}.')
    L += ['', '## Plan card', '']
    for k in ('test', 'names', 'refs', 'open', 'trivial'):
        if p.get(k) is not None:
            L.append(f'- **{k}:** {_flow(p[k]) if isinstance(p[k], (list, dict)) else p[k]}')
    L += ['', 'Source: `ch6/i2/packages.yaml` on the integration branch.', '']
    return '\n'.join(L)


def shape_problems(body):
    """What the cockpit cannot read in a body: the same checks the cockpit makes, in the same order."""
    out = []
    body = (body or '').replace('\r\n', '\n')
    fm = re.match(r'^---\s*\n([\s\S]*?)\n---', body)
    if not fm or not re.search(r'^estimate_min:\s*(\d+(?:\.\d+)?)\s*$', fm.group(1), re.M):
        out.append('no estimate_min')
    rest = body[fm.end():].lstrip('\n') if fm else body
    if not rest.startswith('## Versions\n'):
        out.append('versions not first')
    rows = [ln for ln in rest.split('\n# ')[0].splitlines() if re.match(r'^\| v\d+ \|', ln)]
    if not rows or any(len(r.strip('|').split('|')) != 4 for r in rows):
        out.append('versions rows not four columns')
    if not re.search(r'^\*\*Outcome:\*\* \S.*[.!?]$', body, re.M):
        out.append('no Outcome sentence')
    heads = re.findall(r'^(#{1,6}) (.+)$', body, re.M)
    if ('##', 'For the person') not in heads:
        out.append('no ## For the person')
    if re.search(r'^For the person:', body, re.M):
        out.append('old For the person line')
    if ('##', 'Design output') in heads:
        out.append('a plan card has no design output')
    return out


def _version_rows(body):
    m = re.search(r'^## Versions\n([\s\S]*?)(?=^#{1,2} )', body or '', re.M)
    return [ln for ln in (m.group(1) if m else '').splitlines() if re.match(r'^\| v\d+ \|', ln) and ln.count('|') == 5]


def _without_versions(body):
    return re.sub(r'^## Versions\n[\s\S]*?(?=^#{1,2} )', '', (body or '').replace('\r\n', '\n'), flags=re.M).strip()


# ---------- what to change ----------
def labels_of(issue):
    return [lb if isinstance(lb, str) else lb['name'] for lb in issue.get('labels') or []]


def changes(pk, order, done, have, date):
    """The changes, in plan order. have: package id -> (repo, issue as GitHub lists it)."""
    acts = []
    for pid in order:
        p, d = pk[pid], pid in done
        if pid not in have:
            labels = ['se:package', 'se:iter-2'] + (['se:output-blessed'] if d else [])
            acts.append({'act': 'create', 'id': pid, 'repo': SE, 'title': f'{pid} {p["title"]}', 'labels': labels,
                         'close': d, 'body': card_body(pid, p, d, date)})
            continue
        repo, i = have[pid]
        if i['state'] != 'open':
            continue
        if any(lb in STATES for lb in labels_of(i)):
            if 'no estimate_min' in shape_problems(i.get('body')):
                acts.append({'act': 'note', 'id': pid, 'repo': repo, 'number': i['number'],
                             'why': "the worker's body has no estimate_min; the worker adds it, the writer does not"})
            continue
        new = card_body(pid, p, d, date)
        if _without_versions(new) == _without_versions(i.get('body')):
            continue
        rows = _version_rows(i.get('body'))
        acts.append({'act': 'update', 'id': pid, 'repo': repo, 'number': i['number'],
                     'why': ', '.join(shape_problems(i.get('body'))) or 'the card changed',
                     'body': card_body(pid, p, d, date, rows)})
    return acts


# ---------- GitHub ----------
def gh_cli(args, data=None):
    r = subprocess.run(['gh', 'api'] + args + (['--input', '-'] if data is not None else []),
                       input=json.dumps(data) if data is not None else None, capture_output=True, text=True)
    if r.returncode:
        raise RuntimeError(r.stderr.strip()[:300])
    return json.loads(r.stdout) if r.stdout.strip() else None


def read_issues(gh):
    """The se:package issues of both repositories, by package id (the first word of the title)."""
    have = {}
    for repo in (SB, SE):
        page = 1
        while True:
            items = gh([f'repos/{repo}/issues?labels=se:package&state=all&per_page=100&page={page}']) or []
            for i in items:
                if 'pull_request' not in i:
                    have[i['title'].split()[0]] = (repo, i)
            if len(items) < 100:
                break
            page += 1
    return have


def git_show(ref, path):
    return subprocess.run(['git', '-C', ROOT, 'show', f'{ref}:{path}'], capture_output=True, text=True, check=True).stdout


def is_done(text):
    """A package is done when its file on the integration branch has its design output (DEC-U80): only a blessed
    output merges. The old heading `## Output` is not read (DEC-U66)."""
    return re.search(r'^## Design output\s*$', text or '', re.M) is not None


def git_done(ref):
    out = subprocess.run(['git', '-C', ROOT, 'ls-tree', '--name-only', ref, 'ch7/i2/packages/'],
                         capture_output=True, text=True, check=True).stdout
    return {f.split('/')[-1][:-3] for f in out.split() if f.endswith('.md') and is_done(git_show(ref, f))}


# ---------- main ----------
def main(argv=None, gh=gh_cli, pause=time.sleep):
    a = argparse.ArgumentParser(description='Write the plan cards as GitHub issues (dry run unless --go).')
    a.add_argument('--go', action='store_true', help='write; without it, only print what would change')
    a.add_argument('--ref', default=REF, help='the integration branch the plan is read from')
    a.add_argument('--plan', help='read the plan from this file instead of --ref')
    a.add_argument('--packages-dir', help='the package files (one with a design output is done), with --plan')
    a.add_argument('--date', default=datetime.date.today().isoformat(), help='the date of a new version row')
    a.add_argument('--show', action='append', default=[], help='print the new body of this package id')
    a.add_argument('--log', default=os.path.join(HERE, 'made.json'), help='issues made so far (a run that stopped goes on)')
    o = a.parse_args(argv)
    if o.plan:
        text = open(o.plan).read()
        files = os.listdir(o.packages_dir) if o.packages_dir else []
        done = {f[:-3] for f in files if f.endswith('.md') and is_done(open(os.path.join(o.packages_dir, f)).read())}
    else:
        text, done = git_show(o.ref, 'ch6/i2/packages.yaml'), git_done(o.ref)
    pk, order = load_plan(text)
    done &= set(pk)
    have = read_issues(gh)
    made = json.load(open(o.log)) if os.path.exists(o.log) else {}
    for pid, (repo, number, iid) in made.items():
        have.setdefault(pid, (repo, {'number': number, 'id': iid, 'state': 'open', 'labels': [], 'body': None}))
    acts = changes(pk, order, done, have, o.date)
    count = lambda k: sum(x['act'] == k for x in acts)
    print(f'packages {len(pk)}, done {len(done)}, issues {len(have)}: create {count("create")}, '
          f'update {count("update")}, notes {count("note")}' + ('' if o.go else ' (dry run: nothing written)'))
    for x in acts:
        where = f' {x["repo"]}#{x["number"]}' if 'number' in x else (' closed' if x.get('close') else '')
        print(f'{x["act"]} {x["id"]}{where}' + (f': {x["why"]}' if x.get('why') else ''))
        if x['id'] in o.show and x.get('body'):
            print(x['body'])
    if o.go:
        for x in acts:
            if x['act'] == 'create':
                i = gh([f'repos/{x["repo"]}/issues'], {'title': x['title'], 'body': x['body'], 'labels': x['labels']})
                made[x['id']] = [x['repo'], i['number'], i['id']]
                json.dump(made, open(o.log, 'w'))
                if x['close']:
                    gh(['-X', 'PATCH', f'repos/{x["repo"]}/issues/{i["number"]}'], {'state': 'closed', 'state_reason': 'completed'})
                have[x['id']] = (x['repo'], {'number': i['number'], 'id': i['id'], 'state': 'closed' if x['close'] else 'open'})
            elif x['act'] == 'update':
                gh(['-X', 'PATCH', f'repos/{x["repo"]}/issues/{x["number"]}'], {'body': x['body']})
            else:
                continue
            pause(1.5)
    links(pk, order, done, have, gh, o.go, pause)


def links(pk, order, done, have, gh, go, pause):
    """Blocked-by links from each open issue to the open issues of the packages it waits on."""
    want = 0
    for pid in order:
        if pid in done or pid not in have or have[pid][1]['state'] != 'open':
            continue
        repo, i = have[pid]
        blockers = [d for d in deps(pk, pid) if d not in done and d in have and have[d][0] == repo]
        if not blockers:
            continue
        got = {b['id'] for b in (gh([f'repos/{repo}/issues/{i["number"]}/dependencies/blocked_by']) or [])}
        for d in blockers:
            if have[d][1]['id'] in got:
                continue
            want += 1
            if not go:
                print(f'link {pid} blocked by {d}')
                continue
            try:
                gh(['-X', 'POST', f'repos/{repo}/issues/{i["number"]}/dependencies/blocked_by'], {'issue_id': have[d][1]['id']})
            except RuntimeError as e:
                print('link failed', pid, '<-', d, e, flush=True)
            pause(1.2)
    print(f'links {"made" if go else "to make"}: {want}' + ('' if go else ' (issues created by --go get theirs then)'))


if __name__ == '__main__':
    main()
