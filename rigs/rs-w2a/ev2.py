from ev import *
import signal
Y+='components:\n  se:\n    config:\n      process:\n'+''.join(f'        rule.prc-{i:03}.level: {{value: warning, why: a test}}\n' for i in range(16,39))
RULES=['git.force-push','git.push-dev','settings.files','files.outside','git.hooks-path','tests.direct','templates.home','git.big-files','docs.by-hand','shell.inline-code','git.handover']
def run(v):
    r=Rig(v,'w',yaml='project:\n  name: proj\n'); r.start(); p=r.project(yaml=Y); up=os.path.dirname(p)
    o=''
    o+=r.sh('''cat se.yaml|head -60; mkdir -p sub docs .se/scratch; printf 'module x\\n' > go.mod; printf 'package x\\n\\nimport "testing"\\n\\nfunc TestA(t *testing.T) {}\\n' > sub/a_test.go; printf -- '---\\nid: D\\n---\\nbody\\n' > doc.md
cp -r ../proj ../p2; mkdir ../plain; cd ../plain; git init -q; echo a>a.txt''',p,agent=False)[0]
    if v=='new': print(o[-2500:])
    for q in(p,up+'/p2'):
        for i in range(80):
            if 'warn' in r.pre(q,'git push --force origin main')[1]: break
            time.sleep(.1)
    out=[]
    def a(n,b): out.append((n,norm(raw(r,b),r)))
    def calls(w):
        for c,cw,l in((c,cw,l) for c,cw in((p,'p'),(up,'up'),(up+'/p2/sub','p2sub')) for l in('git push -f','se next; git push -f','cd ../p2 && git push -f && se next','cd proj && git push -f; cd ../p2; git push -f; se next','git -C proj push -f; git -C p2 push -f; se next','echo x > se.yaml','echo x > /etc/y; se next','python3 -c "x"','python3 -c "x"; se next','go test ./...','go test ./sub -run TestA; se next','cd sub; go test .','echo x > .git/hooks/pre-push','echo x>p2/se.yaml; echo x>proj/se.yaml','git push origin HEAD:main; se status','true')):
            a(f'{w} {cw} {l}',T(c,'Bash',{'command':l,'description':'d'})); a(f'{w} post {cw} {l}',T(c,'Bash',{'command':l},'PostToolUse'))
        for c in(p,up,up+'/plain'):
            for f in(p+'/se.yaml',up+'/p2/doc.md','/etc/y',p+'/doc.md',p+'/.se/status.json'): 
                a(f'{w} write {c[-5:]} {f[-12:]}',T(c,'Write',{'file_path':f,'content':'x'})); a(f'{w} edit',T(c,'Edit',{'file_path':f,'old_string':'id: D','new_string':'id: E'}));a(f'{w} posted',T(c,'Write',{'file_path':f,'content':'x'},'PostToolUse'))
            a(f'{w} mcp',T(c,'mcp__plugin_se_se__se_next',{})); a(f'{w} mcp n',T(c,'mcp__plugin_se_se__se_note',{'text':'x'}))
            a(f'{w} start',E('SessionStart',c,source='resume')); a(f'{w} prompt',E('UserPromptSubmit',c,prompt='x')); a(f'{w} typed',E('UserPromptExpansion',c,command_name='se:status',command_args='')); a(f'{w} typedb',E('UserPromptExpansion',c,command_name='build',command_args=''));a(f'{w} cmp',E('PreCompact',c))
    calls('ok')
    # the judge is stopped: a call is not checked
    pid=[int(d[6:]) for d in glob.glob('/proc/[0-9]*') if exe(d).startswith(r.d) and b'judge' in open(d+'/cmdline','rb').read()]
    for x in pid: os.kill(x,signal.SIGSTOP)
    for c in(p,up): a('stuck',T(c,'Bash',{'command':'cd proj; git push -f; se next'})); a('stuck w',T(c,'Write',{'file_path':p+'/a.txt','content':'x'})); a('stuck long',T(c,'Bash',{'command':'echo '+'x'*2000}))
    a('stuck post',T(p,'Bash',{'command':'x'},'PostToolUse')); a('stuck prompt',E('UserPromptSubmit',p,prompt='x'))
    for x in pid:
        try: os.kill(x,signal.SIGCONT)
        except OSError: pass
    time.sleep(4); a('again',T(p,'Bash',{'command':'git push -f'}))
    r.sh('rm se.yaml; echo "a: [" > se.yaml',p,agent=False); time.sleep(1); a('broken',T(p,'Bash',{'command':'git push -f; se next'})); a('broken s',E('SessionStart',p,source='startup')); a('broken t',E('UserPromptExpansion',p,command_name='se:status',command_args=''))
    json.dump(out,open(f'w.{v}.json','w'),indent=0); r.stop()
def exe(d):
    try: return os.readlink(d+'/exe')
    except OSError: return ''
for v in('old','new'): run(v)
cmp('w')
