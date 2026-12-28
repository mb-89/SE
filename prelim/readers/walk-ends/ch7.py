import os,sys,subprocess
which,root=sys.argv[1:]; S='/tmp/claude-0/s/218243308574/scratchpad/'
def w(p,t):
    p=os.path.join(root,p); os.makedirs(os.path.dirname(p),exist_ok=True); open(p,'w').write(t.strip('\n')+'\n')
def git(*a): return subprocess.run(['git',*a],cwd=root,capture_output=True,text=True).stdout.strip()
def look(what,full=False):
    print('##',what)
    out=subprocess.run([S+'walkends',root,'7'],capture_output=True,text=True).stdout
    for l in out.split('\n'):
        if l.startswith(('7.0','prose')): on=False
        elif l[:1]=='7': on=True; print('  ',l)
        elif on and l.strip() and 'person:' not in l: print('  ',l[:330])
        if 'tests must pass:' in l and l.split('pass:')[1].strip():
            c=l.split('pass:')[1].strip(); r=subprocess.run(['sh','-c',c],cwd=root,capture_output=True,text=True); print('      ran:',r.returncode,(r.stdout+r.stderr).strip().split('\n')[-3:])
def design(i,change,tests,plan,handed='none'): w(f'ch7/design-input/{i}.md',f'## Change\n\n{change}\n\n## Tests\n\n{tests}\n\n## Plan\n\n{plan}\n\n## Open points\n\nnone\n\n## Handed on\n\n{handed}\n\n## Checks\n\nse check --all ran with exit code 0.')
def build(i,code,res,learn='none'): w(f'ch7/build/{i}.md',f'## Code\n\n{code}\n\n## Result\n\n{res}\n\n## Deviations\n\nnone\n\n## Checks handed on\n\nnone\n\n## Learnings\n\n{learn}')
cmd='\nTest command: python3 -m unittest discover -s src -p "*_test.py"\n'
def merge(i,on='none',to='none',gp='none'):
    git('add','-A'); git('commit','-qm',f'{i}'); h=git('rev-parse','--short','HEAD')
    w(f'ch7/output-and-merge/{i}.md',f'## Checks\n\nThe tests in src ran before the review.\n\n## Merge\n\n{h}, with the tests in src and tests on the merged result.\n\n## Handed forward\n\n{on}\n\n## Goes into\n\n{to}\n\n## Green points\n\n{gp}')
timer='import sys, time\n\ndef seconds(word):\n    try:\n        n = float(word)\n    except ValueError:\n        n = 0\n    if n <= 0:\n        sys.exit("the minutes must be a number above zero")\n    return n * 60\n\ndef main(word):\n    time.sleep(seconds(word))\n    print("\\a", end="")\n\nif __name__ == "__main__":\n    main(sys.argv[1])\n'
test='import unittest, timer\n\nclass T(unittest.TestCase):\n    def test_minutes(self):  # F1\n        self.assertEqual(timer.seconds("5"), 300)\n    def test_wrong_word(self):  # F3\n        self.assertRaises(SystemExit, timer.seconds, "soon")\n'
w('ch7/index.md','x') if False else None
if which=='a':
    design('W1','The program timer.py: it reads the word, waits and rings.','test_minutes shows that 5 is 300 seconds; test_wrong_word shows that a word is refused.','Write the tests, then the program.'); look('W1 designed')
    w('src/timer.py',timer); w('src/timer_test.py',test)
    build('W1','src/timer.py and src/timer_test.py; the tests are green.','F1, F2 and F3 are met; the tests show it.'); w('ch7/build/index.md',cmd); look('W1 built')
    merge('W1'); w('ch7/when-stuck/s.md','Skipped: When nothing is stuck. Here: the one package went through at once.'); look('W1 merged')
else:
    design('W1','It plays the bell sign in the terminal of the kitchen, and nothing of the product changes.','none','Print the sign once, and ask who heard it.'); look('W1, the spike, designed')
    build('W1','none','Held: the sign was heard from 3 meters away.','The terminal needs its sound on.'); look('W1 built, no command')
    w('ch7/build/index.md','Test command: none'); look('W1 built, the command says none')
    merge('W1','The terminal needs its sound on.','W4'); w('ch7/when-stuck/s.md','Skipped: When nothing is stuck. Here: the first package went through at once.'); look('W1 merged')
    w('ch7/build/index.md',cmd); design('W2','reader.py turns the word into seconds.','test_minutes shows that 5 is 300 seconds; test_wrong_word that a word is refused.','Write the tests, then the function.')
    w('src/reader.py',timer.split('def main')[0]); w('src/reader_test.py',test.replace('timer','reader')); build('W2','src/reader.py with its two tests, which are green.','F3 is met, the tests show it.'); look('W2 built')
    merge('W2'); look('W2 merged')
    design('W3','clock.py waits.','test_waits shows that it comes back after the seconds.','Write the test, then the function.')
    w('src/clock.py','import time\n\ndef wait(seconds):\n    time.sleep(seconds)\n'); w('src/clock_test.py','import time, unittest, clock\n\nclass T(unittest.TestCase):\n    def test_waits(self):  # F1\n        t = time.monotonic(); clock.wait(0.05)\n        self.assertGreaterEqual(time.monotonic() - t, 0.05)\n')
    build('W3','src/clock.py with its test, which is green.','F1 is met, the test shows it.'); merge('W3')
    design('W4','bell.py rings, and timer.py joins the three.','test_rings_once shows that one sign comes out.','Write the test, then the function.','The terminal needs its sound on, from W1.')
    w('src/bell.py','def ring():\n    print("\\a", end="")\n'); w('src/timer.py','import sys, bell, clock, reader\n\nif __name__ == "__main__":\n    clock.wait(reader.seconds(sys.argv[1]))\n    bell.ring()\n'); w('src/bell_test.py','import contextlib, io, unittest, bell\n\nclass T(unittest.TestCase):\n    def test_rings_once(self):  # F2\n        out = io.StringIO()\n        with contextlib.redirect_stdout(out):\n            bell.ring()\n        self.assertEqual(out.getvalue(), "\\a")\n')
    build('W4','src/bell.py and src/timer.py with a test, which is green.','F2 is met, the test shows it.'); merge('W4',gp='IT1'); look('all merged')
w('ch7/gate-prep/p.md','## Passes when\n\nEach item is answered by hand.\n\nThe chapter\'s outputs, cleaned: nothing had to go.\n\nTest command: none\n\nLeft out: none'); w('ch7/prose-review/p.md','## Bottom line\n\nThere is no break to repair.\n\n## Findings\n\nThere is none.'); look('7.5, the gate preparation')
r=subprocess.run(['python3','-m','unittest','discover','-s','tests','-p','test_*.py'],cwd=root,capture_output=True,text=True); print('acceptance tests of 6.8:',r.returncode,r.stderr.strip().split('\n')[-1])
