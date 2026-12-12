#!/usr/bin/env python3
"""Write the iteration 2 5.1 decision note (Obsidian Markdown with an obs pugh fence) from marks.json and the engine.

Usage (from the repository root): python3 ch5/i2/note51.py
Inputs: ch5/i2/criteria.json, ch5/i2/scoring/marks.json (the fresh scorer's), ch5/i2/checklist.json (optional).
"""
import json, os, sys
ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
sys.path.insert(0, os.path.join(ROOT, 'tools'))
import pugh
D = os.path.join(ROOT, 'ch5', 'i2')
CR = json.load(open(os.path.join(D, 'criteria.json')))
SC = json.load(open(os.path.join(D, 'scoring', 'marks-lines.json')))
CL = json.load(open(os.path.join(D, 'checklist.json'))) if os.path.exists(os.path.join(D, 'checklist.json')) else []

TEXT = {
 'A': dict(label='Old SE on the hub (keep what we have)', short='Baseline',
   what="Old SE's parts as shipped, each talking to the hub: a local review server, the harness plugin, shell hook scripts, checkpoint trailers, tag-based guidance, a terminal command for reserved acts, the integrator's verdict, the rewind benchmark. Where old SE had no part, the nearest own prior art stands in.",
   wins='Most parts exist and were used; nothing new to learn.',
   losses='Shell hooks per operating system; answers come back by pasting a file; colleagues need the server; the benchmark shows it costs more than a plain agent for the same result.',
   success='-'),
 'B': dict(label='Files first', short='Files first',
   what='Everything a person or colleague touches is a file: one self-contained page per item with a feedback server it names, a warm index with state derived on read, nested steps with typed parameters, scoped YAML settings, a typed command caught before the model for reserved acts, a tracked pre-push hook, serial landing on the merged result, branch claims, notes as local files with a scrub the person reads.',
   wins='Works off the hub and by hand; every piece of state is a file anyone can read; reserved acts never pass through the model.',
   losses='A hand push with --no-verify passes the hook, so passed commits carry a mark checked afterwards; branch claims need a shared remote.',
   success='A colleague takes a package by hand, with only the repository and a browser, and the work lands without the hub running on their machine.'),
 'C': dict(label='Hub-centred, live', short='Live hub',
   what="The hub holds the live picture: state published on change, settings in the hub's key-value store as a projection of the files, claims in the hub, a merge train with the person as the drum, a watcher daemon, a language server, telemetry, hub notes with a digest at each checkpoint.",
   wins='Every program sees the same live state at once; nothing polls; notes survive a crash through the digest.',
   losses='A taker off the hub still needs a branch claim; the hub must run while anyone works; the merge train is unproven.',
   success='Two sessions and the cockpit see a change of state within a second, and a killed session loses no more than its last checkpoint.'),
 'D': dict(label='SE drives the agent', short='SE drives',
   what="SE starts and drives the harness through its agent protocol or SDK, limits it to SE's tools, keeps a shadow repository for undo, shows pages inside the harness, and takes the harness's own permission prompt as the person's yes.",
   wins='The agent can do nothing SE does not offer; every step is undoable.',
   losses='The agent protocol is a preview and differs per harness; Claude Code speaks it only through a third-party adapter.',
   success="SE runs a whole chapter in both harnesses with the agent limited to SE's tools, and every step can be undone."),
 'E': dict(label='Borrowed tools', short='Borrowed',
   what='Outside tools wherever one exists: CUE for process data, Doorstop for requirements, beads for work items, an event log in Git refs, an operation log for undo, git-cliff, the Harbor benchmark, ccusage, gitleaks, a generator for the harness files.',
   wins='Least code of our own; each part is maintained and tested by others.',
   losses='Many outside formats; several tools need Python or Node; the one-language rule is bent; a hand push with --no-verify passes the hook, so passed commits carry a mark checked afterwards.',
   success='Every outside tool installs from RUNME on Windows and Ubuntu, and an update of any one of them breaks no project.'),
  'O': dict(label='Best of every facet', short='Best per facet',
   what="The best option of each facet: SE starts and drives the harness over its agent protocol; a thin hub client for hooks, an MCP gateway and a model API proxy; process data and templates in CUE, resolved and pinned per step use, guidance tagged on steps; reserved acts on an SE page; state published on change; a watcher daemon with its own language server; a trace derived from what exists; the Go test cache with a contract layer; a merge train paced by the person; the handover in the checkpoint commit; notes on the hub.",
   wins='Best or equal on 10 of 11 criteria; its parts reinforce each other: the proxy feeds the log with token counts, the watcher drives both checks and state, the agent protocol routes the harness asks to the page.',
   losses='Leans on the agent protocol (a preview; Claude Code only through a third-party adapter), CUE, jj and a daemon; the most outside versions to move.',
   success='SE runs a whole chapter in Claude Code through the agent protocol with every reserved act on its page, and the benchmark shows lower cost than old SE at equal quality.'),
  'W': dict(label='The decided line', short='Decided line',
   what="The line the person decided facet by facet in the walk (decisions.md): SE drives every agent it starts over ACP, observes through that stream, keeps its MCP tools beside the native ones with a block list on the doors; a generated plugin; CUE schemas with Markdown items; pinned resolution per use; settings as Markdown items; reserved acts on a self-contained page with a served fallback; a warm in-memory index; GitHub issues for plan, progress and package work; a deterministic dispatcher; a merge train paced by the person; notes as tagged lines in the stream.",
   wins='The best option or a combination of options in every facet, with ten combinations found in the walk.',
   losses='Needs Git and GitHub and works only online; leans on the agent protocol (Claude through an adapter) and CUE.',
   success='A chapter of a real project runs end to end through issues and the cockpit, with SE driving the workers, at lower cost than old SE on the benchmark.'),
}

def esc(s):
    return json.dumps(s, ensure_ascii=False)

def main():
    keys = [c['name'] for c in CR]
    SR = json.load(open(os.path.join(D, 'synergy-review.json')))
    SC['W'] = {c: dict(v, basis=v.get('basis', 'guessed')) for c, v in SR['W'].items()}
    SIM = json.load(open(os.path.join(D, 'scoring', 'marks-simplicity-cells.json')))
    for _k in 'BCDEOW': SC[_k]['simplicity'] = {'mark': SIM[_k]['mark'], 'because': SIM[_k]['because'], 'basis': 'sourced'}
    marks = {k: SC[k] for k in 'BCDEOW'}
    vetoes = {v['line']: f"{v['requirement']}: {v['because']}" for v in SC.get('vetoes', [])}
    crit_path = os.path.join(D, '.criteria-engine.json')
    marks_path = os.path.join(D, '.marks-engine.json')
    json.dump(CR, open(crit_path, 'w'))
    json.dump({'marks': marks, 'vetoes': vetoes}, open(marks_path, 'w'))
    W, M, V = pugh.load(crit_path, marks_path, 'A')
    res = pugh.analyse(W, M, V)
    os.remove(crit_path); os.remove(marks_path)
    out = []
    out.append('```pugh')
    out.append('title: Which architecture SE is built on')
    out.append('chosen: W')
    out.append('context: SE, an engineering method and toolset that runs beside an agent in Claude Code (Copilot later), with one hub per machine that every part talks through')
    out.append('concern: which architecture SE iteration 2 is built on')
    out.append('criteria:')
    for c in CR:
        out.append(f"  - {{key: {c['name']}, label: {esc(c['label'])}, weight: {c['weight']}, better: higher, kind: judged}}")
    out.append('datum: {prefer: [A]}')
    out.append('candidates:')
    for k in 'ABCDEOW':
        t = TEXT[k]
        out.append(f'  - key: {k}')
        for f in ('label', 'short', 'what'):
            out.append(f'    {f}: {esc(t[f])}')
        out.append('    marks:')
        for c in keys:
            if k == 'A':
                out.append(f'      {c}: 0')
            else:
                m = marks[k][c]
                out.append(f"      {c}: {{mark: {m['mark']}, because: {esc(m['because'] + ' (' + m.get('basis', 'guessed') + ')')}}}")
        for f in ('wins', 'losses', 'success'):
            out.append(f'    {f}: {esc(t[f])}')
    if vetoes:
        out.append('vetoes:')
        for k, why in vetoes.items():
            out.append(f'  - {{candidate: {k}, why: {esc(why)}}}')
    if CL:
        out.append('checklist:')
        for item in CL:
            out.append('  - ' + json.dumps(item, ensure_ascii=False))
        out.append('checklistWeight: 3')
    out.append('```')
    json.dump(res, open(os.path.join(D, 'pugh.out.json'), 'w'), indent=1, default=str)
    print('\n'.join(out))

if __name__ == '__main__':
    main()
