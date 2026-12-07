#!/usr/bin/env python3
"""Write the 5.1 decision note (Obsidian Markdown with a pugh fence) from the marks and the engine."""
import json, sys, subprocess
sys.path.insert(0, '/home/user/SE/tools')
import pugh
C5 = '/home/user/SE/ch5/'; C4 = '/home/user/SE/ch4/'
cr = json.load(open(C4 + 'criteria.json'))
M = json.load(open(C5 + 'marks.json'))
G = json.load(open(C5 + 'marks-grafts.json')) if __import__('os').path.exists(C5 + 'marks-grafts.json') else None

TEXT = {
 'L0': dict(label='Old SE, local path (keep what we have)', short='Old SE',
   what='RUNME installs; a session hook bootstraps; a template command prints guidance; worker agents get tickets in worktrees; a hook gate and doors guard; the test door selects by impact; the integrator lands with a local verdict.',
   wins='Works today, for its author.', losses='Its default path breaks C7; 24 majors in 3 weeks; slow landings; Copilot never tried.',
   success='-'),
 'L1': dict(label='Harness-native', short='Native',
   what='One plugin package with two manifests registers SE in both harnesses. Guidance is Agent Skills plus path-scoped rules; tool hooks, Vale and a ratchet guard; language-native test selection; a local pre-push gate on the merged tree; harness subagents do the work.',
   wins='Uses what both harnesses now ship; guidance loads on demand and explains itself; every check runs locally.',
   losses='Two hook dialects; nested subagents need a depth setting in each harness; several young parts (contextgit, generated CLI).',
   success='A new project installs in one line on Windows and Ubuntu, both harnesses run every step, and the benchmark task runs faster than with old SE at equal quality.'),
 'L2': dict(label='SE as one tool', short='One tool',
   what='uv installs one SE program; it serves MCP tools to both harnesses; a process model names the next step; each step is a build target; checks run rules first and write SARIF.',
   wins='One program, one CLI, the most deterministic tools; harness-neutral through MCP.',
   losses='Most code to write; guidance inside tools is only an idea; MCP-only work cost 29,300 tokens a turn in quack v3; no tool hook stops the agent going around the tools.',
   success='Every step runs from the SE command line with and without an agent, and MCP calls cost fewer tokens than the shell for the same work.'),
 'L3': dict(label='Lean (reference only)', short='Lean',
   what='A plugin, a Copier template, checklists, linters and a pre-push hook; one agent, no learning loop.',
   wins='The least to build; the lower bound for the benchmark.', losses='Breaks C1 to C4, F10, F19, F23, F25 and F29 by design.',
   success='Used only as the benchmark lower bound.'),
 'L4': dict(label='Buy and integrate', short='Buy',
   what='APM installs; Spec Kit, OpenSpec and Superpowers carry the steps and state; MADR records decisions; SE is a method layer and a config.',
   wins='Least own code; outside communities maintain the parts.',
   losses='Three frameworks with their own step models and state stores; their steps are agent prompts, not tools; Claude-first parts.',
   success='SE ships no step logic of its own, and each SE chapter maps onto one outside command.'),
}

def fence(marks, cands):
    L = ['```pugh', 'context: SE, an engineering method and toolset that runs as an agent in Claude Code and Copilot',
         'concern: which architecture SE is built on', 'criteria:']
    for c in cr:
        L.append(f"  - {{key: {c['name'].lower().replace(' ', '-')}, label: {c['name']}, weight: {c['weight']}, better: higher, kind: judged}}")
    L += ['datum: {prefer: [L0]}', 'candidates:']
    for k in cands:
        t = TEXT[k]
        L += [f'  - key: {k}', f"    label: {t['label']}", f"    short: {t['short']}", f"    what: {t['what']}"]
        if k == 'L0':
            L.append('    marks: {' + ', '.join(f"{c['name'].lower().replace(' ', '-')}: 0" for c in cr) + '}')
        else:
            L.append('    marks:')
            for c in cr:
                m = marks[k][c['name']]
                L.append(f"      {c['name'].lower().replace(' ', '-')}: {{mark: {m['mark']}, because: \"{m['because'].replace(chr(34), chr(39))}\" ({m['basis']})}}")
        L += [f"    wins: {t['wins']}", f"    losses: {t['losses']}", f"    success: {t['success']}"]
    return L

def main():
    W, marks, vetoes = pugh.load(C4 + 'criteria.json', C5 + 'marks.json', 'L0')
    A = pugh.analyse(W, marks, vetoes)
    out = ['---', 'title: "5.1 Pugh matrix: SE architecture"', 'obs: {bless: pending}', '---', '',
           '# Which architecture SE is built on', '',
           '## Current situation', '',
           'Old SE runs as a Claude Code agent. A RUNME script installs it; a session hook starts it; worker agents get tickets in worktrees; a hook gate and an MCP door guard the work; a test door selects tests by impact; an integrator lands each change. It is used by its author on one project at a time.', '',
           '## The problem', '',
           'Its default path takes the landing verdict from hosted CI (breaks C7). It had 24 major versions in 3 weeks with no pin. Its full test battery took 91 minutes, and landings were slow (retro #2326). The Copilot path was never tried. Chapter 3 holds the requirements a new architecture must meet.', '',
           '## What others do', '',
           '- Spec Kit and OpenSpec: spec files and agent commands per step, state as Markdown in the repository.',
           '- Superpowers: a skill library for Claude Code with subagent-driven development.',
           '- GSD and AWS AI-DLC: phase commands with planning state in repository Markdown.',
           '- Both harnesses now read Agent Skills, AGENTS.md and plugin manifests (Agent Plugins 1.0 for Copilot), and both have tool hooks that can refuse a call.', '']
    out += fence(marks, ['L0', 'L1', 'L2', 'L3', 'L4'])
    out += ['checklist:'] + [f'  - {x}' for x in CHECK] + ['```', '', '## Engine', '', pugh.report(W, marks, A), '',
            f"Vetoes: {'; '.join(f'{k}: {v}' for k, v in vetoes.items())}", '']
    if G:
        Wg, mg, vg = pugh.load(C4 + 'criteria.json', C5 + 'marks-grafts.json', 'L0')
        mg['L1'] = marks['L1']
        Ag = pugh.analyse(Wg, {k: mg[k] for k in ['L0', 'L1'] + sorted(G['marks'])}, {})
        out += ['## Graft columns (5.3)', '', pugh.report(Wg, {k: mg[k] for k in ['L0', 'L1'] + sorted(G['marks'])}, Ag), '']
        for k in sorted(G['marks']):
            for c, m in G['marks'][k].items():
                if m['mark'] != marks['L1'][c]['mark']:
                    out.append(f"- {k} {c} {marks['L1'][c]['mark']:+d} → {m['mark']:+d}: {m['because']}")
        out.append('')
    open(C5 + '5.1-pugh.md', 'w').write('\n'.join(out))
    json.dump(A, open(C5 + 'pugh.out.json', 'w'), ensure_ascii=False, indent=1)
    print('written', len('\n'.join(out)))

CHECK = [
 '{item: Class or case, answer: "A class: the architecture SE is built on; each row of the box is decided once, in 5.4."}',
 '{item: Is the problem real, answer: "Yes: old SE breaks C7 on its default path, had 24 majors in 3 weeks, and a 91-minute battery. Outside: Spec Kit, OpenSpec, Superpowers, GSD."}',
 '{item: Keep what we have, answer: "L0, old SE on its local path, is the datum and an option."}',
 '{item: A named loser, answer: "L2 loses on Guidance, Guardrails, Removable rules and Modularity; L4 on Speed, Guidance, Lean output, Modularity and Without an agent; L3 is vetoed."}',
 '{item: Fair criteria, answer: "Weighted in 4.2 before the candidates; each names its benefit; Speed joined the R1 group so it counts once."}',
 '{item: Right before cheap, answer: "Effort to build is no criterion; L2 has the most code to write and that does not count against it."}',
 '{item: What if, answer: "L2 wins only if Tools, Harness portability or Without an agent weigh 7 or more. Tripwire: a harness drops hooks or plugins (DEP1); fallback: L2."}',
 '{item: Undo cost, answer: "One-way enough to need the person: the person blesses."}',
 '{item: Consistency, answer: "Replaces old SE as the architecture; contradicts no rule of chapters 1 to 4."}',
]

if __name__ == '__main__': main()
