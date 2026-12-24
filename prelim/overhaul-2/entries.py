#!/usr/bin/env python3
# traces: F22.g
"""One line for each command and each rule: joins what reach.go.txt counted with the manifests and with the places where somebody was seen
using it. It writes entries.yaml, from the ways in with the fewest signs of use to those with the most.

Usage: entries.py ways.yaml > entries.yaml     (the head of reach.go.txt says how to make ways.yaml)
uses: lines of program that it reaches, without the I/O modules. alone: lines that nothing else reaches, so what a cut brings.
manifest: its lines in module.yaml. here, other: calls in the logs of two sessions that build SE. named: texts for agents and people
that name it. issues: mentions in the comments of 97 issues. No number for uses and alone: one service answers several commands, or the
program stands beside SE.
"""
import glob, os, re, subprocess, sys, yaml

TOP = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
# two sessions of 23 December, both by people who build SE; the counts of the second one are only "some"
HERE = {'test': 66, 'findings': 8, 'check': 6, 'version': 5, 'trace': 2, 'change': 2, 'new': 2, 'status': 2, 'fits': 1, 'push': 1}
OTHER = 'test check trace findings help fits config status|cfg get|version|cfg set|retro|id|note|push|snapshot|raid'
OTHER = {w for part in OTHER.split('|') for w in ([part] if part.startswith('cfg') else part.split())}
ISSUES = {'push': 16, 'test': 14, 'form': 12, 'check': 9, 'retro': 8, 'release': 5, 'change': 4, 'tool call-listener start': 3, 'next': 2, 'doc get': 2, 'bench': 2,
          'snapshot': 2, 'status': 1, 'note': 1}
ASKS = {'next': 'next/get', 'help': 'help/ask', 'id': 'ids/take', 'services': 'hub/services', 'note': 'notes/add', 'note list': 'notes/list', 'form': 'pages/import',
        'new': 'project/new'}


def main(path):
    got = yaml.safe_load(open(path))
    ways = got['entries']
    out = {'commands': {}, 'rules of se check': {}, 'rules of the guard': {}}
    texts = subprocess.run(['git', '-C', TOP, 'grep', '-hoE', r'\bse [a-z-]+( [a-z-]+)?', '--', 'stories', 'use-cases', 'README.md', 'RULES.md', 'se/internal/agent/agents',
                            'se/internal/process/agents', 'se/internal/learn/agents', '.github'], capture_output=True, text=True).stdout.splitlines()
    for f in sorted(glob.glob(TOP + '/se/internal/*/module.yaml')):
        d, raw = yaml.safe_load(open(f)), open(f).read()
        size = lambda n: len((re.search(r'^  - (?:name|id): ' + re.escape(n) + r'\n(?:(?!^  - |^\S).*\n)*', raw, re.M) or [''])[0].splitlines())
        for c in d.get('commands') or []:
            n = c['name']
            w = [ways[k] for k in ('command ' + n, 'request ' + ASKS.get(n, '-'), 'request ' + str(c.get('request'))) if k in ways]
            e = {'does': c.get('purpose', ''), 'uses': max((x['uses'] for x in w), default=None), 'alone': sum(x['alone'] for x in w) if w else None, 'manifest': size(n)}
            e |= {'here': HERE.get(n, 0), 'other': n in OTHER, 'named': sum(t == 'se ' + n or t.startswith('se ' + n + ' ') for t in texts), 'issues': ISSUES.get(n, 0)}
            out['commands'][n] = e
        for r in d.get('sentinel') or []:
            out['rules of the guard'][r['name']] = {'manifest': size(r['name']), 'forms': len(r.get('match') or []), 'level': r.get('level', 'block')}
        for r in d.get('errors') or []:
            if 'rule ' + r['id'] in ways:
                out['rules of se check'][r['id']] = {'name': r['name'], 'level': r['level'], **ways['rule ' + r['id']], 'manifest': size(r['id'])}
    sign = lambda e: e['here'] + 5 * e['other'] + e['named'] + e['issues']
    out['commands'] = dict(sorted(out['commands'].items(), key=lambda x: (sign(x[1]), -(x[1]['alone'] or 0))))
    out['rules of se check'] = dict(sorted(out['rules of se check'].items(), key=lambda x: -x[1]['alone']))
    out['requests of the hub, also those behind a command'] = {k: v for k, v in sorted(ways.items(), key=lambda x: -x[1]['alone']) if k.startswith('request') and v['alone'] > 40}
    out['pure'] = got['pure']
    print('# Each command and rule of SE with its lines and its signs of use. entries.py writes it; its head says what each field means.')
    yaml.safe_dump(out, sys.stdout, sort_keys=False, allow_unicode=True, width=170, default_flow_style=None)


if __name__ == '__main__':
    main(sys.argv[1])
