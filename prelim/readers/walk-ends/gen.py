import os,sys
which,root=sys.argv[1:]
def w(p,t):
    p=os.path.join(root,p); os.makedirs(os.path.dirname(p),exist_ok=True); open(p,'w').write(t.strip('\n')+'\n')
def goals(n,t): w(f'ch{n}/kickoff/k.md',f'# Kickoff\n\n## Goals\n\n{t}\n')
A=which=='a'
# --- before chapter 4
w('se.yaml','project:\n  name: timer\n')
w('.gitignore','.se/\n__pycache__/\n')
w('ch1/value-propositions/v.md','- V1: The cook hears in time. Need: a cook must not burn the food.\n')
w('ch2/user-stories/story-1-set-and-hear.md','# Story 1: Set and hear\n\n**Want.** As a cook, I want to set minutes and hear a bell, so that nothing burns.\n\n| You do | The timer does |\n|---|---|\n| timer 5 | counts five minutes down |\n| wait | rings the bell |\n')
w('ch2/use-cases/u.md','- UC1: Set the timer and hear the bell. Main path: set, wait, ring. Failure: a wrong time is refused.\n')
rec=lambda i,t,k,ph,ver,why,fr,add:f'- {i}: {t}\n  Kind: {k}\n  Phase: {ph}\n  Verification: {ver}\n  Why: {why}\n  From: {fr}\n  Adds: {add}\n'
F=[('F1','The timer shall count the given minutes down to zero.','functional','5a','test','the cook knows when it is over; without it nobody hears a thing in time','UC1','it ends at zero'),
('F2','When it reaches zero, the timer shall ring the bell once.','functional','5a','test','the cook may look away; without it they have to watch','UC1','once'),
('F3','When the time is no number above zero, the timer shall refuse it.','functional','5b','test','a typing error must not end in silence','UC1','a number above zero')]
IF=('IF1','The timer shall take the minutes as one word of the command line, as defined in POSIX.','interface','5a','test','the cook types it; without it nothing starts','UC1','one word')
C=('C1','The timer shall run with Python 3.10 alone.','constraint','4','test','no install; else a cook gives up','UC1','version 3.10*')
Q=('Q1','While it counts, the timer shall ring at most 1 second* late.','time behaviour','5a','test','a late bell burns the food','UC1','1 second*')
if A:
    w('ch3/functional-requirements/f.md','\n'.join(rec(*r) for r in F+[IF,C]))
    w('ch3/quality-requirements/q.md',rec(*Q)+'\nIt serves V1, The cook hears in time.\n')
else: # as tables, which SE offers
    head='| ID | Statement | Kind | Phase | Verification | Why | From | Adds |\n|---|---|---|---|---|---|---|---|\n'
    row=lambda r:'| '+' | '.join(r)+' |\n'
    w('ch3/functional-requirements/f.md','# Functional\n\n'+head+''.join(row(r) for r in F)+'\n# Interfaces\n\n'+head+row(IF)+'\n# Constraints\n\n'+head+row(C))
    w('ch3/quality-requirements/q.md',head+row(Q)+'\nIt serves V1, The cook hears in time.\n')
w('ch3/assumptions-into-raid/a.md','- A1: the cook is near enough to hear it.\n')
reg=[('A1','The cook is near enough to hear the bell')]
goals(4,'Two real ways to build the timer, and one of them is to buy none and use the clock that is there. Each one is judged on whether the cook hears it in time.')
goals(5,'A choice that anyone can check against the clock of today, and one home for each requirement.')
goals(6,'The words that the cook types are written first, then the packages and one plan.')
goals(7,'Each package is built, tested and merged, in the order of the plan.')
# --- chapter 4
if A:
    w('ch4/function-structure/s.md','Skipped: Skip 4.1 when most functions only restate one requirement, every function has a requirement, flow closure finds no gap, and the system is likely one element. Then the box rows are the requirements. Here: the three functions would be F1, F2 and F3 in other words, and the program is one file.\n')
    cl={'F1':'F1','F2':'F2','F3':'F3'}
else:
    w('ch4/function-structure/s.md','''## Function structure

The timer turns typed minutes into one sound. The flow L1 "minutes" is a signal, a whole number, from the cook to FN1. L2 "seconds" goes from FN1 to FN2. L3 "end" goes from FN2 to FN3. L4 "sound" goes from FN3 to the cook. There is no store.

## Function DSM

- FN1: FN2
- FN2: FN3

## Clusters

- Reading: FN1
- Counting: FN2
- Ringing: FN3

No tie stays inside a group; the modularity is 0; two types cross: seconds and end.

## Gaps

none

## Renames count

2: FN1 and FN3 restate one requirement each.

## Functions

- FN1: read the minutes
  In: the typed word
  Out: seconds, a whole number
  Serves: F3, IF1, C1
- FN2: count the seconds down
  In: seconds, a whole number
  Out: end, a signal
  Serves: F1, Q1
- FN3: make the sound
  In: end, a signal
  Out: the sound
  Serves: F2
''')
    cl={'F1':'Counting','F2':'Ringing','F3':'Reading'}
w('ch4/decision-criteria/c.md','''## Order

1. Heard in time, for the need of the cook. 2. Simple to start, for a cook has wet hands.

## Left out

none

## Findings

none

### Heard in time

- Definition: a better candidate rings nearer to the end of the time.
- How judged: the marker measures the seconds between zero and the sound.
- Source: V1
- Requirement ids: F1, F2, Q1
- Ratings: none
- Weight: 3

### Simple to start

- Definition: a better candidate needs fewer steps before it counts.
- How judged: the marker counts the steps from the wish to the start.
- Source: F3, IF1
- Requirement ids: F3, IF1, C1
- Ratings: importance M, difficulty L, from A1
- Weight: 1
''')
opt=lambda i,n,c,src,a,b,e:f'- {i}: {n}\n  Cluster: {c}\n  Source: {src}\n  In: {a}\n  Out: {b}\n  Evidence: {e}\n'
os_=[opt('O1','a loop that sleeps until the end',cl['F1'],'the Python manual, https://docs.python.org, seen 2026-12-28','seconds','end','shipped'),
     opt('O2','the bell sign of the terminal',cl['F2'],'the manual of xterm, seen 2026-12-28','end','the sound','shipped'),
     opt('O3','a check of the typed word',cl['F3'],'the Python manual, seen 2026-12-28','the typed word','seconds','shipped')]
if not A: os_.append(opt('O4','a sound file that is played',cl['F2'],'the manual of aplay, seen 2026-12-28','end','the sound','described'))
heads='''## Pruned options

none

## Coverage

%s

## Miss check

A second searcher with a fresh context found the alarm of the phone; the first search had missed it, and it is the clock of today.

Fresh context: yes, the clusters, the criteria and the first list
'''
skipc='Skipped: Skip the search for a cluster with one obvious option that meets every requirement, when nobody proposes a second. It enters every candidate as a fixed block. Here: a loop, a bell sign and a check are what every such program has.\n\n' if A else ''
find='\n'.join(f'{f}: '+('one for each cluster' if f=='Prior art' else 'skipped for each cluster, as prior art gave enough') for f in ["Prior art","TRIZ","Analogy","Trimming","Heuristics","SCAMPER","Probe"])
w('ch4/option-search/o.md',skipc+heads%('Prior art found one or two for each cluster, trimming was tried and took nothing away, and the rest was skipped with its reason below.')+'\n## Options\n\n'+''.join(os_)+'\n## Finders\n\n'+find)
cd=lambda i,n,l,h,s,le,d:f'- {i}: {n}\n  Line: {l}\n  How it works: {h}\n  Seams: {s}\n  Leans on: {le}\n  Doubts: {d}\n'
cds=cd('CD1','the clock of today','the alarm of the phone','the cook unlocks the phone and sets an alarm by hand','none','the phone','none')
if A:
    cds+=cd('CD2','a small program','O3, O1, O2','it reads the word, sleeps, and then prints the bell sign','one file, no seam','Python','none')
    w('ch4/morphological-box/b.md','''## The box

Each requirement F1, F2 and F3 has one option, O1, O2 and O3, so each one is a fixed block and no row is left.

## Excluded pairs

none

## Unused options

none

## New RAID assumptions

none

## Candidates

'''+cds)
else:
    cds+=cd('CD2','a program with the bell sign','O3, O1, O2','it reads the word, sleeps, and then prints the bell sign','the end goes from the loop to the bell','Python','none')
    cds+=cd('CD3','a program that plays a file','O3, O1, O4','it reads the word, sleeps, and then starts a player','the end goes to another program','Python and a player','nobody knows whether each kitchen computer has a player')
    w('ch4/morphological-box/b.md','''Skipped: No box when only one row has more than one option: the options of that row are the candidates, each with the fixed blocks. Here: only the ringing has two, O2 and O4.

## New RAID assumptions

- A2: the computer in the kitchen has a speaker

## Candidates

'''+cds)
    reg.append(('A2','The computer in the kitchen has a speaker'))
def prep(n,t): w(f'ch{n}/gate-prep/p.md','## Passes when\n\n'+t)
# --- chapter 5
cand='CD1 and CD2' if A else 'CD1, CD2 and CD3'
w('ch5/pugh-matrix/m.md',f'''## Facet matrices

Against the phone, the program is better for "Heard in time" as the sound is louder, and the same for "Simple to start" with one step each.

## The optimal line

{'O3, O1 and O2, as there is no other option' if A else 'O3, O1 and O2: the bell sign needs no other program; O4 is close, as its sound may be louder'}.

## Decision note

{cand}: the phone is the situation today, and its cook forgets to set it. Others use a kitchen clock. CD2 has 3 points more than the phone and nobody vetoes it. No criterion is without a difference.

## Checklist answers

Class: a small tool. Real: yes, burnt food. Keep: the phone stays. Loser: CD1. Fair: two criteria. Right: it rings. What if: no speaker. Undo: delete one file. Consistent: yes.

## Losing options

The phone loses because its cook has to unlock it.{'' if A else ' CD3 loses because it needs a player.'}

## For the spikes

{'none' if A else 'Whether the bell sign can be heard on the computer in the kitchen.'}

## Marked by

A subagent for each facet.

Fresh context: yes, the box, the option descriptions and the criteria
''')
if A:
    w('ch5/spikes/s.md','Skipped: Skip when the choice holds and no candidate that can win is in doubt, or when the close call rests only on weights. Record why. Here: the program wins on each weight, and each of its three options is shipped.\n')
    w('ch5/decision-records/d.md','Skipped: When no row of the winner\'s line had more than one option. Here: each requirement had one option, so nothing was chosen.\n')
else:
    w('ch5/spikes/s.md','''## Matrix

none

## Assumptions

- A2: confirmed, the bell was heard

## Learned

The bell sign is silent when the terminal has its sound off, so the program prints a word too.

## Records

- SP1: the bell sign
  Claim: this can be built and can be heard in a kitchen
  Prediction: a person hears it from 3 meters away
  Refutation: nobody hears it from 3 meters away
  Budget: 5000 tokens and 10 minutes
  Result: survived
  Changed: none
''')
    w('ch5/decision-records/d.md','''- DEC1: ring with the bell sign of the terminal
  Rejected: O4, a sound file, as it needs a player on each computer
  Source: C1
  Evidence: the spike SP1 and the manual of xterm
  Consequences: the program must run in a terminal with its sound on
  Back-check: none
  Tripwire: none
''')
    reg.append(('DEC1','Ring with the bell sign of the terminal'))
w('ch5/synergies/y.md','''## The declared winner

O3, O1 and O2: check, loop, bell sign.

## Combinations found

There is none: each pair of options was looked at.

## Findings

none

## Marked by

A subagent found that no combination would change the line.

Fresh context: yes, the box, the options, the criteria and the combinations

Changed line: none
''')
el=lambda i,n,does,fl,only,br:f'- {i}: {n}\n  Does: {does}\n  Crossing flows: {fl}\n  Make: make\n  Drivers: tested alone, and small enough for one agent\n  Value: V1\n  Only it carries: {only}\n  Breaks: {br}\n'
if A:
    alloc='E1 carries F1, F2, F3, IF1, C1 and Q1. There is one element, so the DSM has one cell.'; inter='none'
    els=el('E1','the timer','it reads the minutes, waits, and rings','the typed word goes in, and the sound goes out','all of them','the cook hears nothing')
    nums='E1 has two types at its edge and about 30 lines, far below the budget of one agent.'
else:
    alloc='- E1: FN1\n- E2: FN2\n- E3: FN3'
    inter='- E1 to E2: seconds\n- E2 to E3: end'
    els=el('E1','the reader','it turns the typed word into seconds','the word in, seconds out','F3','a wrong time starts the clock')+el('E2','the clock','it waits until the seconds are over','seconds in, end out','F1','it rings at once')+el('E3','the bell','it makes the sound','end in, the sound out','F2','the cook hears nothing')
    nums='| Element | Types at its edge | Lines |\n|---|---|---|\n| E1 | 2 | 10 |\n| E2 | 2 | 10 |\n| E3 | 2 | 5 |\n'
w('ch5/element-structure/e.md',f'''## Allocation

{alloc}

## Interfaces

{inter}

## Candidate groupings

{'One grouping only: all in one file, as there is one element. No cycle, and nothing to compare.' if A else 'All in one, or one for each cluster: the second lets each part be tested alone. No cycle; the parts are even in size.'}

## Numbers

{nums}

## Checked by

A subagent checked the DSM against the flows.

Fresh context: yes, the decision DSM and the decision records

## Elements

{els}''')
tr={'F1':'FN2','F2':'FN3','F3':'FN1','IF1':'FN1','C1':'FN1','Q1':'FN2'}
trace='\n'.join(f'- {k}: '+('E1' if A else v) for k,v in tr.items())
w('ch5/allocation-and-fit/f.md',f'''## The trace

{trace}

## Budgets

Q1: the whole second* belongs to {'E1' if A else 'E2, as reading and ringing take no time that a cook feels'}.

## The walk

The bell is late: addressed, as the loop looks at the clock of the system. The word is wrong: addressed by the check. No loop and no untyped flow.

## Risks and issues

none

## Fitness tests

A test that measures how late the bell is.

## Walked by

A subagent walked both scenarios.

Fresh context: yes, the scenarios, the elements and the decision records

Failures: none
''')
# --- chapter 6
w('ch6/usage-in-the-stories/u.md','''## Usage

Story 1, Set and hear: the cook types `timer 5` and hears the bell after five minutes.

## Rows

- timer 5: the command `timer 5`; it says nothing and counts
- wait: no command; the bell rings once

## Where it runs

shell

## Places

The command timer has one place, the shell.

## Outside interfaces

The command `timer <minutes>`.

## Requirement changes

none

## Design changes

none
''')
w('ch6/consistency-check/c.md','''## Findings

One: the word "minutes" stands in each place now; it is fixed.

## Synergies and conflicts

none

## Tools

se check --all ends with exit code 0.

## Each tool

se check --trace: 0. se check --all: 0. There is no tool for the cases, the reuse and the plan.

## Reader

A subagent read all outputs and named one word.

Fresh context: yes, the repository
''')
ct=lambda i,n,m,o,fields,err,ex,sch:f'- {i}: {n}\n  Message: {m}\n  Owner: {o}\n  Version: 1\n  Fields: {fields}\n  Errors: {err}\n  Examples: {ex}\n  Schema: {sch}\n'
if A:
    w('ch6/contracts-between-elements/c.md','Skipped: When a change adds no crossing flow, no store and no message type. A change to a contract starts here. Here: there is one element, so nothing crosses between elements.\n')
else:
    w('ch6/contracts-between-elements/c.md','''## Ports

E1 gives the function read, E2 the function wait, and E3 the function ring; timer.py wires the three.

## Each port

- E1: sends seconds
- E2: reads seconds and sends end
- E3: reads end

There is no hub.

## Shared stores

none

## Contract tests

- CT1: read gives a whole number above zero, or an error
- CT2: ring is called once after wait

## Report

No tool looks at the contracts; the tests do.

## Checked

Both sides agree on seconds and on end, and only the terminal is outside.

## Contracts

'''+ct('CT1','the seconds','seconds','E1','one whole number above zero','a word that is no number is an error of read','300 for the word 5','src/reader.py')+ct('CT2','the end','end','E2','no field, it is a call','none can happen, as it has no field','ring is called with nothing','src/clock.py'))
def pack(i,does,out,el_,files,serves,con,tests,kind,triv='no'):
    w(f'ch6/work-packages/{i}.md',f'''## Does

{does}

## Output

{out}

## Element

{el_}

## Files

{files}

## Serves

{serves}

## Contracts

{con}

## Tests

{tests}

## Reviewer

another agent

## Waits for

{'none' if i=='W1' else 'W'+str(int(i[1])-1)}

## Kind

{kind}

## Trivial

{triv}

## Card

Its inputs: the requirements in chapter 3 and the element structure in chapter 5. Look there for what it serves. No open point.
''')
if A:
    pack('W1','It builds the timer from the word to the bell.','a program that rings','E1','src/timer.py, src/timer_test.py','F1, F2, F3, IF1, C1, Q1','none','test_minutes, test_wrong_word, test_rings_once','a package')
    ws=['W1']
    enab='none'
else:
    pack('W1','It finds out whether the bell sign can be heard in the terminal of the kitchen.','a yes or a no with the evidence','none, it is a spike','none','A2','none','none','a spike')
    pack('W2','It turns the typed word into seconds.','the function read','E1','src/reader.py, src/reader_test.py','F3, IF1, C1','offers CT1','test_minutes, test_wrong_word','a package')
    pack('W3','It waits until the seconds are over.','the function wait','E2','src/clock.py, src/clock_test.py','F1, Q1','uses CT1, offers CT2','test_waits','a package')
    pack('W4','It rings the bell, and joins the three parts.','the program that rings','E3','src/bell.py, src/timer.py, src/bell_test.py','F2','uses CT2','test_rings_once','a package')
    ws=['W1','W2','W3','W4']
    enab='- W1: the spike on the bell sign'
w('ch6/work-packages/index.md',f'''# The packages

## Enabler packages and spikes

{enab}

## Assumptions

{'none' if A else '- A2: the computer has a speaker; W1 looks at it'}

## Elements without a package

none

{'E1 is built by W1.' if A else 'E1 is built by W2, E2 by W3 and E3 by W4.'}
''')
per='- W1: F1, F2, F3, IF1, C1, Q1' if A else '- W1: none\n- W2: F3, IF1, C1, and CT1\n- W3: F1, Q1, and CT2\n- W4: F2'
w('ch6/package-verification/v.md',f'''## Per package

{per}

## Across packages

{'none' if A else 'F1 with F2: the bell rings when the time is over; W3 and W4.'}

## Fitness tests

The test of how late the bell is: {'W1' if A else 'W3'} runs it.

## In a story

Story 1 checks the whole way from the word to the bell.

Test command: python3 -m unittest discover -s tests -p "test_*.py"
''')
if A:
    w('ch6/integration-tests/i.md','Skipped: When every sentence sits with a package or a story acceptance test. Here: W1 has them all.\n')
else:
    w('ch6/integration-tests/i.md','''## Tests

- IT1: the bell rings once when the time is over; it serves F1 and F2, and needs W2, W3 and W4

## Judged

none

## Read

none

## Each change request

none

## Reader

Another agent read IT1 against F1 and F2.
''')
chain=' waits for nothing'
w('ch6/work-plan/p.md',f'''## Streams

{'One stream: W1' if A else 'One stream: W1, W2, W3, W4'}

## Each package

'''+('- W1: another agent reviews it; it waits for nothing' if A else '- W1: another agent reviews it; it waits for nothing\n- W2: another agent; it waits for W1\n- W3: another agent; it waits for W2\n- W4: another agent; it waits for W3')+f'''

## Order

{'There is one package.' if A else 'The spike comes first, for the choice of the bell rests on it; then the chain.'}

## Backlog

none

## Green points

{'none' if A else '- IT1: W4'}

## Each green point

{'none' if A else '- IT1: W4 is the last package that it needs'}

## Hand-offs

none

## Trivial packages

none

## Projection

No deadline and no measured time: it says only the order, and the longest chain has {'one package' if A else 'four packages'}.

Deadline: none given
''')
w('ch6/red-for-the-right-reason/r.md','''## Red

test_timer fails, as there is no program yet.

## Can fail

It starts the program, so it cannot pass before the build.

## Fixed

none
''')
w('tests/test_timer.py','''import os, subprocess, sys, unittest
PROGRAM = os.path.join(os.path.dirname(__file__), "..", "src", "timer.py")

class Story(unittest.TestCase):
    def test_rings_once(self):  # F1, F2, IF1
        r = subprocess.run([sys.executable, PROGRAM, "0.001"], capture_output=True, text=True)
        self.assertEqual(r.stdout.count("\\a"), 1)

    def test_refuses_a_wrong_word(self):  # F3
        r = subprocess.run([sys.executable, PROGRAM, "soon"], capture_output=True, text=True)
        self.assertIn("above zero", r.stderr)
''')
for n in (4,5,6): prep(n,'Each item is answered in the walk by hand.\n\nThe chapter\'s outputs, cleaned: nothing had to go.')
w('REGISTER','\n'.join('|'.join(r) for r in reg))
