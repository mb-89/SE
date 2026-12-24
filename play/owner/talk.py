"""The chat of two players: the owner and the agent. Each sees what they would see in a real session.

talk.py owner say "<words>"    the owner types; waits for the answer and shows it as the owner sees it
talk.py owner wait             goes on waiting
talk.py owner end              the owner closes the chat
talk.py agent start            a session begins; shows what the agent gets
talk.py agent listen           waits for the next words of the owner, and shows what the agent gets with them
talk.py agent note "<text>"    a line that the owner sees while the agent works
talk.py agent answer <file>    the last message of the turn, as Markdown: the owner sees it whole
RIG and PLAYER name the rig. Each text that the owner sees is kept in RIG/talk, for count.py.
"""
import json, os, subprocess, sys, time
P = os.environ['RIG']; T = P + '/talk'; os.makedirs(T, exist_ok=True)
LOG = T + '/log.jsonl'; HOLD = 100

def rows():
    return [json.loads(l) for l in open(LOG)] if os.path.exists(LOG) else []

def put(who, kind, text):
    with open(LOG, 'a') as f: f.write(json.dumps(dict(at=time.time(), who=who, kind=kind, text=text)) + '\n')

def session(*a, **k):
    out = subprocess.run(['python3', P + '/session.py', *a], capture_output=True, text=True, **k).stdout
    for l in out.splitlines():
        if l.startswith('PERSON SEES: '): put('agent', 'line', l[13:])
    return out

def waits(who, kinds, seen):
    """the rows of who after the first `seen` rows, once one of the kinds is there; None when nothing came in time"""
    end = time.time() + HOLD
    while time.time() < end:
        new = [r for r in rows()[seen:] if r['who'] == who]
        if any(r['kind'] in kinds for r in new): return new
        time.sleep(0.5)

role, act, *rest = sys.argv[1:]
mark = T + '/' + role + '.seen'
seen = int(open(mark).read()) if os.path.exists(mark) else 0
def took(): open(mark, 'w').write(str(len(rows())))

if role == 'owner':
    if act == 'end': put('owner', 'end', ''); sys.exit()
    if act == 'say': put('owner', 'words', rest[0])
    new = waits('agent', ('answer',), seen)
    if new is None: print('[the agent still works: owner wait]'); sys.exit()
    took()
    for r in new: print({'line': '(a line of SE) ', 'note': '(while it works) ', 'answer': '\n'}[r['kind']] + r['text'])
elif act == 'start': print(session('start')) # it marks nothing as read: the owner may type before it ends
elif act == 'listen':
    new = waits('owner', ('words', 'end'), seen)
    if new is None: print('[the owner reads: agent listen]'); sys.exit()
    took()
    for r in new: print('[THE OWNER CLOSED THE CHAT]' if r['kind'] == 'end' else 'THE OWNER TYPES: ' + r['text'] + '\n' + session('say', r['text']))
elif act == 'note': put('agent', 'note', rest[0])
elif act == 'answer':
    text = open(rest[0]).read().strip(); session('final', text); put('agent', 'answer', text); print('[the owner has it: agent listen]')
else: print(__doc__)
