#!/usr/bin/env python3
"""Puts the new texts of 24 December on their issues, which already wait for the person.

python3 -I file.py            says what it would do, and writes nothing
python3 -I file.py --write    writes, one issue after the other, and reads each one back

It leaves an issue alone when its text on GitHub is not the one that the new text was made from (was.json), when its state
changed, or when somebody but the tool wrote on it since the day began. It keeps each old text in before/.
"""
import hashlib, json, os, re, subprocess, sys

HERE = os.path.dirname(os.path.abspath(__file__))
REPO = 'mb-89/SE'
ORDER = [2515, 2816, 2516, 2517, 2518, 2519, 2712, 2985, 2626, 2627, 2628, 2559, 2560, 2572, 2564]
# The integrator's word for each open point: the issue that takes it, or the person.
DISPOSITIONS = {2516: {'OP1': '#2985', 'OP2': '#2517', 'OP3': '#3035', 'OP4': '#2985'}, 2517: {'OP1': '#2662'}, 2628: {'OP1': '#2627'},
                2712: {'OP1': 'person'}, 2627: {'OP1': 'person'}, 2564: {'OP2': 'person'}}


def gh(method, path, body=None):
    cmd = ['gh', 'api', '-X', method, f'repos/{REPO}/{path}']
    if body is not None:
        cmd += ['--input', '-']
    r = subprocess.run(cmd, input=json.dumps(body) if body is not None else None, capture_output=True, text=True)
    if r.returncode:
        raise SystemExit(f'{method} {path}: {r.stderr.strip() or r.stdout.strip()}')
    return json.loads(r.stdout) if r.stdout.strip() else None


def norm(text):
    return (text or '').replace('\r\n', '\n').strip() + '\n'


def sha(text):
    return hashlib.sha256(norm(text).encode()).hexdigest()


def disposed(n, text):
    for op, to in DISPOSITIONS.get(n, {}).items():
        text, k = re.subn(rf'(?m)^(\| {op} \|.*\|) \|$', lambda m: f'{m.group(1)} {to} |', text)
        if k != 1:
            raise SystemExit(f'#{n}: {op} was found {k} times with an empty disposition; expected once')
    return text


def main():
    write = '--write' in sys.argv
    was = json.load(open(os.path.join(HERE, 'was.json')))
    os.makedirs(os.path.join(HERE, 'before'), exist_ok=True)
    left = []
    for n in ORDER:
        issue = gh('GET', f'issues/{n}')
        labels = [x['name'] for x in issue['labels']]
        new = disposed(n, norm(open(os.path.join(HERE, f'{n}.new.md')).read()))
        have = [d['number'] for d in gh('GET', f'issues/{n}/dependencies/blocked_by?per_page=100')]
        front = re.search(r'(?m)^blocked_by: \[(.*)\]$', new)
        want = [int(x) for x in re.findall(r'"#(\d+)"', front.group(1))] if front else []
        add, extra = [x for x in want if x not in have], [x for x in have if x not in want]
        if sha(issue['body']) == sha(new):
            why = 'has the new text already'
        elif issue['state'] != 'open' or 'se:wait-input' not in labels:
            why = f'LEFT ALONE: it is {issue["state"]} with {labels}'
        elif sha(issue['body']) != was[str(n)]:
            why = 'LEFT ALONE: its text changed on GitHub since the draft'
        else:
            why = ''
        print(f'#{n}: {why or "new text"}; links to add {add}, on GitHub and not in the text {extra}')
        if why.startswith('LEFT'):
            left.append(n)
            continue
        if not write:
            continue
        if not why:
            with open(os.path.join(HERE, 'before', f'{n}.json'), 'w') as f:
                json.dump({'body': issue['body'], 'labels': labels, 'blocked_by': have}, f, indent=1)
            gh('PATCH', f'issues/{n}', {'body': new})
            if sha(gh('GET', f'issues/{n}')['body']) != sha(new):
                raise SystemExit(f'#{n}: the text on GitHub is not the one that was sent')
        for x in add:
            gh('POST', f'issues/{n}/dependencies/blocked_by', {'issue_id': gh('GET', f'issues/{x}')['id']})
    print('left alone:', left or 'none')


main()
