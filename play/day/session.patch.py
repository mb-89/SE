import sys
src,dst,P=sys.argv[1:4]
t=open(src).read()
def f(a,b):
    global t
    assert t.count(a)==1,(t.count(a),a); t=t.replace(a,b)
f("ST = os.path.join(H, '.session.json')","ST = os.path.join(H, '.session-' + os.environ.get('SESSION', 'chat') + '.json')")
f("def mcp(calls):\n    m = json.load(open(os.path.join(PL, '.claude-plugin/plugin.json')))['mcpServers']['se']\n",
"""def servers():
    d = {'se': json.load(open(os.path.join(PL, '.claude-plugin/plugin.json')))['mcpServers']['se'], 'cloud': {'command': 'node', 'args': ['%s/flow/sessions.js']}}
    f = os.path.join(root(), '.mcp.json')
    if os.path.exists(f):
        for n, m in json.load(open(f))['mcpServers'].items(): d[n] = {'command': m['command'], 'args': [a.replace('${CLAUDE_PROJECT_DIR:-.}', root()) for a in m.get('args', [])]}
    return d
def mcp(calls, server='se'):
    m = servers()[server]
""" % P)
f("elif c == 'tools':\n    for t in mcp([('tools/list', {})])[0]['result']['tools']: print('-', t['name'],",
"elif c == 'tools':\n    for t in mcp([('tools/list', {})], a[1] if len(a) > 1 else 'se')[0]['result']['tools']: print('-', t['name'],")
f("elif c == 'tool':\n    i = json.loads(a[2]) if len(a) > 2 else {}; n = a[1]; u = used('mcp__plugin_se_se__' + n, i)\n",
"""elif c == 'tool':
    i = json.loads(a[2]) if len(a) > 2 else {}; srv, _, n = a[1].rpartition('/'); srv = srv or 'se'; pre = {'se': 'mcp__plugin_se_se__', 'cloud': 'mcp__claude-code-remote__'}.get(srv, 'mcp__' + srv + '__'); u = used(pre + n, i)
""")
f("tool_name='mcp__plugin_se_se__' + n","tool_name=pre + n")
f("mcp([('tools/call', {'name': n, 'arguments': i})])[0]","mcp([('tools/call', {'name': n, 'arguments': i})], srv)[0]")
f("elif c == 'bash':\n","""elif c == 'bash':
    if re.search(r'flow\\.html (bless|send-back|park|urgent)\\b', a[1]): print('[denied by the settings of the project: this act is the person\\'s]'); used('Bash', {'command': 'DENIED ' + a[1]}); sys.exit()
""")
f("session.py tools            the tools of SE, with their descriptions\nsession.py tool <name> '<json>'","session.py tools [flow|cloud]   the tools of SE, of the flow, or for other sessions, with their descriptions\nsession.py tool <name> '<json>'   a tool of SE; flow/<name> is one of the flow, cloud/<name> one for sessions\nSESSION=<name> before it is another session beside the chat, such as an integrator or a worker")
open(dst,'w').write(t)
t=open(dst).read()
f("if i == 0: p.stdin.write(json.dumps({'jsonrpc': '2.0', 'method': 'notifications/initialized'}) + '\\n')","if i == 0: p.stdin.write(json.dumps({'jsonrpc': '2.0', 'method': 'notifications/initialized'}) + '\\n')")
f("    p.stdin.close(); p.wait(10); return out[1:]","    p.stdin.close(); p.wait(10); SAID[server] = (out[0].get('result') or {}).get('instructions', ''); return out[1:]")
f("def mcp(calls, server='se'):\n","""SAID = {}
def mcp(calls, server='se'):
    role = state().get('role') if server == 'flow' else None
    if role and calls[0][0] != 'initialize': return mcp1([('tools/call', {'name': 'how', 'arguments': {'role': role}})] + calls, server)[1:]
    return mcp1(calls, server)
def mcp1(calls, server):
""")
f("save({'id': str(uuid.uuid4())}); fire('SessionStart', source='startup')","""save({'id': str(uuid.uuid4())}); fire('SessionStart', source='startup')
    for s in servers():
        if s != 'cloud': mcp([('tools/list', {})], s); print('AGENT GETS (from the MCP server %s):' % s, SAID.get(s) or 'nothing')""")
f("i = json.loads(a[2]) if len(a) > 2 else {}; srv,","i = json.loads(a[2]) if len(a) > 2 else {}\n    srv,")
f("; u = used(pre + n, i)\n","\n    if srv == 'flow' and n == 'how' and i.get('role'): save(dict(state(), role=i['role']))\n    u = used(pre + n, i)\n")
open(dst,'w').write(t)
t=open(dst).read()
f("save({'id': str(uuid.uuid4())});","n = os.environ.get('SESSION', ''); save({'id': n if n.startswith('session_') else str(uuid.uuid4())});")
f("a = sys.argv[1:] or ['help']; c = a[0]\n","""def sync(): # what git pushed stands at GitHub, and a branch that GitHub made stands in git
    g, hf = os.path.join(H, 'rig.git'), os.environ.get('FLOW_GITHUB', '')
    if not os.path.exists(g) or not os.path.exists(hf): return
    git = lambda *x: subprocess.run(['git', '--git-dir', g, *x], capture_output=True, text=True).stdout
    hub = json.load(open(hf)); repo = hub['repos']['mb-89/rig']; here = git('for-each-ref', '--format=%(refname:short)', 'refs/heads').split()
    for b in repo.get('heads', {}):
        if b not in here: git('update-ref', 'refs/heads/' + b, 'refs/heads/main')
    repo['pushed'] = {b: git('diff', '--name-only', 'main...' + b).split() for b in here if b != 'main'}
    json.dump(hub, open(hf, 'w'))
import atexit; atexit.register(sync)
a = sys.argv[1:] or ['help']; c = a[0]
""")
open(dst,'w').write(t)
t=open(dst).read()
f("elif c == 'stop': fire(","""elif c == 'ask': log('assistant', [{'type': 'text', 'text': 'ASK ' + a[1]}]); print('[the person is away and gives no answer now]')
elif c == 'final': log('assistant', [{'type': 'text', 'text': 'FINAL ' + a[1]}]); print('[the person reads it later]'); fire('Stop', stop_hook_active=False)
elif c == 'stop': fire(""")
f("session.py stop             the agent ends its turn;","session.py ask \"<question>\"   the agent asks the person something\nsession.py final \"<text>\"     the agent's last message to the person, and the end of its turn\nsession.py stop             the agent ends its turn with no message;")
open(dst,'w').write(t)
