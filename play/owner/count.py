"""python3 -I count.py <rig>: what the owner read in a chat, from its log, and how long each call of SE held the agent.

A foreign term is a word of the agent that the owner did not use before and that is no plain word: an ID, a file, a command, a setting, or one of JARGON.
"""
import datetime, glob, json, re, sys
JARGON = '''branch commit merge main tag remote push pull diff repository repo workflow integrator worker dispatcher hub daemon card hand-in checkpoint trace suite exit
stderr hook token sentinel guard warning severity rule scope schema config yaml json regex function int uint8 bool duty baseline rebase parameter refactor cockpit chapter gate
band kickoff worktree API MCP CLI PR CI'''.split()
WORD = re.compile(r"[A-Za-z0-9_#][\w./:#*-]*[\w*]|\w")

def plain(t): return re.sub(r'https?://\S+', 'LINK', re.sub(r'[`*|>]', ' ', t))
def words(t): return WORD.findall(plain(t))
def strange(w):
    return bool(re.fullmatch(r'[a-z]+-\d{3}|[A-Z]{1,5}-?\d+[a-z.]*\d*|#?\d*', w) and not re.fullmatch(r'#?\d+', w) or re.search(r'\w[/_]\w|\w\.(go|md|yaml|json|cue)\b|\w\.\w+\.\w', w) or
                re.fullmatch(r'[a-z]+(-[a-z]+)+\.[a-z.-]+|[a-z]+\.[a-z][a-z.-]+', w) or w.rstrip('s') in JARGON or w.lower().rstrip('s') in [j.lower() for j in JARGON])

P = '/tmp/se-day-' + sys.argv[1]
log = [json.loads(l) for l in open(P + '/talk/log.jsonl')]
own, total, asks, terms, asked = set(), 0, 0, {}, None
print('| # | kind | words | questions | new foreign terms | after |\n|---|---|---|---|---|---|')
n = 0
for r in log:
    if r['who'] == 'owner':
        own |= {w.lower() for w in words(r['text'])}; asked = r['at']; continue
    n += 1; ws = words(r['text']); q = len(re.findall(r'\?(?=\s|$)', plain(r['text']))); total += len(ws); asks += q
    new = [w for w in dict.fromkeys(ws) if strange(w) and w.lower() not in own and w not in terms]
    for w in new: terms[w] = n
    print(f"| {n} | {r['kind']} | {len(ws)} | {q} | {', '.join(new[:9])}{' and %d more' % (len(new) - 9) if len(new) > 9 else ''} | {r['at'] - asked:.0f} s |" if asked else f"| {n} | {r['kind']} | {len(ws)} | {q} | {', '.join(new[:9])} | |")
turns = sum(r['kind'] == 'words' for r in log); answers = [r for r in log if r['kind'] == 'answer']
print(f"\nowner: {turns} messages, {sum(len(words(r['text'])) for r in log if r['who'] == 'owner')} words. agent: {n} messages ({len(answers)} answers), {total} words, {asks} questions, {len(terms)} foreign terms")
slow = []
for f in glob.glob(P + '/chat/.claude/projects/*/*.jsonl'):
    u = {}
    for l in open(f):
        e = json.loads(l); c = e['message']['content']; at = datetime.datetime.fromisoformat(e['timestamp'].replace('Z', '+00:00')).timestamp()
        for b in c if isinstance(c, list) else []:
            if b['type'] == 'tool_use': u[b['id']] = (at, b['name'] + ' ' + json.dumps(b['input'])[:110])
            elif b['type'] == 'tool_result' and b['tool_use_id'] in u: a, what = u[b['tool_use_id']]; slow.append((at - a, what))
print('calls:', len(slow), '; over 5 s:', sum(s > 5 for s, _ in slow))
for s, what in sorted(slow, reverse=True)[:6]: print(f'  {s:.1f} s  {what}')
