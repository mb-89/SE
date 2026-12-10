# Fills person_words (all words of the Oracle's answers, plus stub answers) and keeps the old count as
# person_turn_words. Usage: python3 personwords.py <ledger> <arm>=<append_id> ... (per arm, all tasks)
import json, sys
ledger = sys.argv[1]; ids = dict(a.split('=', 1) for a in sys.argv[2:])
L = [json.loads(l) for l in open(ledger)]
for e in L:
    key = e['arm'] + ('-1st' if 'pilot-1' in e.get('run', '') and e['arm'] == 'se' else '')
    aid = ids[key]
    n = 0
    try:
        for l in open(f"/home/user/bench/ICAE-EVAL/user_agent/logs/{e['task']}/{aid}.jsonl"):
            n += len((json.loads(l).get('answer') or '').split())
    except FileNotFoundError:
        pass
    if 'person_turn_words' not in e:
        e['person_turn_words'] = e.get('person_words', 0)
    stub = 0  # in these runs every person turn reached the Oracle (its words are in the log)
    e['person_words'] = n + stub
open(ledger, 'w').write(''.join(json.dumps(e, sort_keys=True) + '\n' for e in L))
for e in L: print(e['task'], e['arm'], e['questions'], e['person_words'], e['person_turn_words'])
