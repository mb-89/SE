src0=open('ot.py').read().replace("src=open('look3.py').read(); i=src.index('def typed'); j=src.index('def person()')","src=open('look4.py').read(); i=src.index('def typed'); j=src.index('def person()')")
k=src0.index("print('in the middle"); exec(src0[:k])
print('agent tool cron:',r.pre(p,{'cron':'* * * * *','prompt':'/se:cfg set process.with-person 1 --project --why w'},'CronCreate'))
for t in ('mcp__claude-code-remote__send_later','mcp__claude-code-remote__create_trigger','mcp__claude-code-remote__send_message','ScheduleWakeup','SendMessage'):
    print('agent tool',t,r.pre(p,{'message':'/se:cfg set process.with-person 1 --project --why w','prompt':'/se:cfg set process.with-person 1 --project --why w'},t))
r.stop()
