#!/usr/bin/env python3
"""A stand-in for a Claude Code session: it fires the hooks that the installed SE declares and calls its tools, with no model.
session.py start            a new session in this folder
session.py say "<words>"    what the person types (also /se:next and the like)
session.py bash "<line>"    the agent runs a shell command
session.py write <path>     the agent writes a file, its text from standard input
session.py tools            the tools of SE, with their descriptions
session.py tool <name> '<json>'
session.py stop             the agent ends its turn;  session.py end   the session ends"""
import json, os, re, subprocess, sys, urllib.request, uuid
from datetime import datetime, timezone
H = os.environ['HOME']; ST = os.path.join(H, '.session.json'); PL = os.path.join(H, '.claude/skills/se')
cwd = os.getcwd()
def state(): return json.load(open(ST)) if os.path.exists(ST) else {}
def save(s): json.dump(s, open(ST, 'w'))
def logfile(): # where Claude Code keeps the log of a session
    return os.path.join(H, '.claude/projects', re.sub(r'[^A-Za-z0-9]', '-', root()), state().get('id', 'x') + '.jsonl')
def log(kind, content, **more):
    f = logfile(); os.makedirs(os.path.dirname(f), exist_ok=True)
    e = dict(type=kind, uuid=str(uuid.uuid4()), sessionId=state().get('id', 'x'), cwd=cwd, version='2.1.0', isMeta=False, timestamp=datetime.now(timezone.utc).isoformat().replace('+00:00', 'Z'), message={'role': kind, 'content': content}, **more)
    open(f, 'a').write(json.dumps(e) + '\n')
def used(name, i): n = 'toolu_' + uuid.uuid4().hex[:20]; log('assistant', [{'type': 'tool_use', 'id': n, 'name': name, 'input': i}]); return n
def gave(n, text, bad=False): log('user', [{'type': 'tool_result', 'tool_use_id': n, 'content': text, 'is_error': bad}])
def root():
    r = subprocess.run(['git', 'rev-parse', '--show-toplevel'], capture_output=True, text=True); return r.stdout.strip() or cwd
WHY = ['']
def fire(event, **f):
    s = state(); hooks = json.load(open(os.path.join(PL, 'hooks/hooks.json')))['hooks']
    body = dict(session_id=s.get('id', 'x'), transcript_path=logfile(), cwd=cwd, permission_mode='default', hook_event_name=event, **f)
    outs = []
    for g in hooks.get(event, []):
        if g.get('matcher') and f.get('tool_name') and not re.fullmatch(g['matcher'], f['tool_name']): continue
        for h in g['hooks']:
            if h['type'] == 'http':
                hd = {k: '' if v.startswith('$') else v for k, v in h.get('headers', {}).items()}; hd['Content-Type'] = 'application/json'
                try: t = urllib.request.urlopen(urllib.request.Request(h['url'], json.dumps(body).encode(), hd), timeout=h.get('timeout', 10)).read().decode()
                except Exception as e: t = ''; print(f'[the hook {event} gave no answer: {e}]')
            else:
                cmd = h['command'].replace('${CLAUDE_PLUGIN_ROOT}', PL); env = dict(os.environ, CLAUDE_PLUGIN_ROOT=PL, CLAUDE_PROJECT_DIR=root(), CLAUDE_CODE_SESSION_ID=s.get('id', 'x'))
                r = subprocess.run([cmd] + h['args'] if 'args' in h else cmd, shell='args' not in h, input=json.dumps(body), capture_output=True, text=True, env=env, timeout=120)
                t = r.stdout
                if r.returncode: print(f'[hook {event} exit {r.returncode}] {r.stderr.strip()}')
            if t.strip():
                try: outs.append(json.loads(t))
                except ValueError: outs.append({'text': t})
    deny = False
    for o in outs:
        if o.get('systemMessage'): print('PERSON SEES:', o['systemMessage'])
        x = o.get('hookSpecificOutput', {})
        for k, n in (('additionalContext', 'AGENT GETS:'), ('permissionDecisionReason', 'REFUSED OR ASKED:')):
            if x.get(k): print(n, x[k])
            if x.get(k) and k == 'permissionDecisionReason': WHY[0] = x[k]
        if o.get('reason'): print('AGENT GETS:', o['reason'])
        if o.get('text'): print(o['text'])
        if x.get('permissionDecision') in ('deny',) or o.get('decision') == 'block': deny = True
        if x.get('updatedInput'): f['tool_input'] = x['updatedInput']
    return deny, f.get('tool_input')
def mcp(calls):
    m = json.load(open(os.path.join(PL, '.claude-plugin/plugin.json')))['mcpServers']['se']
    env = dict(os.environ, CLAUDE_CODE_SESSION_ID=state().get('id', 'x'), CLAUDE_PROJECT_DIR=root())
    p = subprocess.Popen([m['command']] + m['args'], stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True, env=env)
    out = []
    for i, (meth, par) in enumerate([('initialize', {'protocolVersion': '2025-06-18', 'capabilities': {}, 'clientInfo': {'name': 'claude-code', 'version': '2.1.0'}})] + calls):
        p.stdin.write(json.dumps({'jsonrpc': '2.0', 'id': i, 'method': meth, 'params': par}) + '\n')
        if i == 0: p.stdin.write(json.dumps({'jsonrpc': '2.0', 'method': 'notifications/initialized'}) + '\n')
        p.stdin.flush()
        while True:
            l = p.stdout.readline()
            if not l: print('[the MCP server ended]', p.stderr.read()); sys.exit(1)
            r = json.loads(l)
            if r.get('id') == i: out.append(r); break
    p.stdin.close(); p.wait(10); return out[1:]
a = sys.argv[1:] or ['help']; c = a[0]
if c == 'start':
    save({'id': str(uuid.uuid4())}); fire('SessionStart', source='startup')
elif c == 'say':
    w = a[1]
    if w.startswith('/'):
        n, _, r = w[1:].partition(' '); deny, _ = fire('UserPromptExpansion', prompt=w, command_name=n, command_args=r)
        if deny: sys.exit()
        md = os.path.join(PL, 'commands', n.split(':')[-1] + '.md'); sk = os.path.join(PL, 'skills', n.split(':')[-1], 'SKILL.md')
        for p in (md, sk):
            if os.path.exists(p): print('AGENT GETS THE COMMAND TEXT:\n' + open(p).read().replace('$ARGUMENTS', r)); break
        else: print(f'[no command {w.split()[0]}]')
    log('user', w); fire('UserPromptSubmit', prompt=w)
elif c == 'bash':
    n = used('Bash', {'command': a[1]})
    deny, i = fire('PreToolUse', tool_name='Bash', tool_input={'command': a[1]}, tool_use_id=uuid.uuid4().hex)
    if deny: gave(n, 'PreToolUse:Bash hook error: ' + WHY[0], True)
    else:
        r = subprocess.run(['bash', '-c', i['command']], capture_output=True, text=True, env=dict(os.environ, CLAUDECODE='1', CLAUDE_CODE_SESSION_ID=state().get('id', 'x')), stdin=subprocess.DEVNULL, timeout=300)
        print(r.stdout + r.stderr + f'[exit {r.returncode}]'); gave(n, (r.stdout + r.stderr)[-4000:], r.returncode != 0)
        fire('PostToolUse', tool_name='Bash', tool_input=i, tool_response={'stdout': r.stdout, 'stderr': r.stderr}, tool_use_id='x')
elif c == 'write':
    t = sys.stdin.read(); p = os.path.join(cwd, a[1]); i = {'file_path': p, 'content': t}; n = used('Write', i)
    deny, i = fire('PreToolUse', tool_name='Write', tool_input=i, tool_use_id=uuid.uuid4().hex)
    if not deny:
        os.makedirs(os.path.dirname(p), exist_ok=True); open(p, 'w').write(t); print('[written]'); gave(n, 'written')
        fire('PostToolUse', tool_name='Write', tool_input=i, tool_response={'filePath': p}, tool_use_id='x')
elif c == 'tools':
    for t in mcp([('tools/list', {})])[0]['result']['tools']: print('-', t['name'], ':', t['description'], json.dumps(t['inputSchema'].get('properties', {})))
elif c == 'tool':
    i = json.loads(a[2]) if len(a) > 2 else {}; n = a[1]; u = used('mcp__plugin_se_se__' + n, i)
    deny, i = fire('PreToolUse', tool_name='mcp__plugin_se_se__' + n, tool_input=i, tool_use_id=uuid.uuid4().hex)
    if not deny:
        r = mcp([('tools/call', {'name': n, 'arguments': i})])[0]; r = r.get('result', r); gave(u, json.dumps(r)[:4000], bool(r.get('isError')))
        print('\n'.join(x.get('text', '') for x in r['content']) if 'content' in r else json.dumps(r)); print('[error]' if r.get('isError') else '')
elif c == 'stop': fire('Stop', stop_hook_active=False)
elif c == 'end': fire('SessionEnd', reason='other')
else: print(__doc__)
