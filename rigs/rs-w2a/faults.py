F=[('A','agent/bridgehead/bridgehead.go','cmp.Or(a.Input, b.Input), a.Block || b.Block','cmp.Or(a.Input, b.Input), a.Block'),
('B','agent/bridgehead/route.go','ev.Chat == "" || a.Block || a.Refuse ||','ev.Chat == "" || a.Block ||'),
('C','agent/bridgehead/bridgehead.go','r.ID == errid.HubUnanswered && !starting(err) && len','r.ID == errid.HubUnanswered && len'),
('D','agent/bridgehead/bridgehead.go','a = with(a, sio.Answer{Notice: line, Context: line})','a = with(a, sio.Answer{Notice: line})'),
('E','mcp/rpc.go','if len(line) > lines.Max {','if len(line) > 2*lines.Max {'),
('F','mcp/server.go','slices.Concat(lines, warnings, out, refusals)','slices.Concat(lines, out, refusals)'),
('H','mcp/follow/follow.go','range hello[1:]','range hello[:0]'),
('I','agent/part/worked.go','	w.tops = w.tops[max(0, len(w.tops)-workedMost):]\n',''),
('L','sentinel/part/sentinel.go','return broken(breaks(x, p, text, rules), p)','return nil'),
('M','sentinel/part/sentinel.go','return cause, remedy\n			}\n		}','return "", ""\n			}\n		}'),
('N','sentinel/part/sentinel.go','		return byHand(x, s.Match)','		return ""'),
('O','../cmd/se/modules.go','sentinelpart.New(edits.NewIn, takes.LineTakes, ','sentinelpart.New(edits.NewIn, func(sio.IO, []string, []string, line.Reading, string) []line.Entry { return nil }, '),
('P','agent/typed/typed.go','append(out, refusals...)','out'),
('Q','agent/doors/mark.go','a.Words = page && old != "" && ','a.Words = page && '),
('R','agent/guidance.go','if g != nil {','if g != nil && kind == "prompt" {'),
('S','agent/statusbar/statusbar.go','ok && n >= 0 && n == math','ok && n == math'),
('T','agent/part/door.go','if text := d.(Desk).Late(chat, agent, every); text != "" {','if text := d.(Desk).Late(chat, "", every); text != "" {'),
('U','io/harness/harness.go','newest(r.chat(chat)); err == nil {','newest(r.chat(chat)); err == nil && false {')]
for k,f,a,b in F:
    p='mine/se/internal/'+f; s=open(p).read(); n=s.count(a)
    if n!=1: print(k,'count',n); continue
    s=s.replace(a,b)
    if k=='O': s=s.replace('	"se/internal/module/host"\n','	"se/internal/module/host"\n	"se/internal/sentinel/line"\n',1).replace('	"se/internal/checks/takes"\n','')
    open(p,'w').write(s)
