"""E8 design evidence: the landing procedure (K7.4 not rocket science, run locally; C7, F15, F16, F26; land 5 min).
Cheap medium: a Python state walk with fake E6 (checks) and E7 (tests). Not the product.
Iteration 1: check the work branch, then merge. Iteration 2: merge first, check the merged tree (marked v2)."""
def land(s, v=2):
    log = []
    if s['foreign']: return 'refused: foreign project', log
    if v == 2:
        if s['conflict']: return 'refused: merge conflict with main; resolve on the work branch', log
        log.append('merge main into a temporary tree')                       # v2: the tree that will land
    found = s['refuse_findings'] + (s['findings_from_merge'] if v == 2 else 0)
    log.append(f'E6 check --changed vs main: {found} refuse')
    if found: return f'refused: {found} refuse findings', log
    failed = s['failing_tests'] + (s['tests_broken_by_merge'] if v == 2 else 0)
    log.append(f'E7 tests_for(changed): {failed} failed')
    if failed: return f'refused: {failed} failing tests', log
    if s['open_findings'] > s['baseline']: return 'refused: findings above the baseline', log
    if v == 1 and s['conflict']: return 'refused late: conflict found after the checks ran', log
    log.append('fast-forward main to the checked tree; push; landing record with trailers')
    landed_broken = v == 1 and (s['findings_from_merge'] or s['tests_broken_by_merge'])
    return ('landed, but main is broken' if landed_broken else 'landed'), log

base = dict(foreign=False, conflict=False, refuse_findings=0, findings_from_merge=0, failing_tests=0,
            tests_broken_by_merge=0, open_findings=2, baseline=3)
SCEN = {'clean': {}, 'own refuse finding': {'refuse_findings': 1}, 'merge breaks a test': {'tests_broken_by_merge': 1},
        'merge adds a finding': {'findings_from_merge': 1}, 'conflict': {'conflict': True},
        'findings grew': {'open_findings': 4}, 'foreign project': {'foreign': True}}
for v in (1, 2):
    print(f'iteration {v}')
    for name, d in SCEN.items():
        r, _ = land({**base, **d}, v); print(f'  {name:22} -> {r}')
print('budget: E6 1 min + E7 2 min + merge/gate/push 1 min = 4 min of the 5 min land budget (Q2)')
