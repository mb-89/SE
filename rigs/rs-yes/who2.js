const fs=require('fs'); const src=fs.readFileSync('/home/user/SE/.flow/flow.html','utf8').split('\n').slice(5291,5304).join('\n');
const roleOf=new Function('def',src+'\nreturn roleOf')({roles:{agent:1,person:1}});
const C={'editor terminal of the owner (CLAUDECODE=1)':{CLAUDECODE:'1'},'agent shell, CLAUDECODE taken away':{CLAUDE_CODE_SESSION_ID:'s',CLAUDE_CODE_CHILD_SESSION:'1'}};
for (const [n,e] of Object.entries(C)) { let r; try { r=roleOf({as:'person'},e) } catch(x) { r='REFUSED: '+x.message } console.log('flow.html,',n,'as person ->',r) }
