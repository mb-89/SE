import re
R='/tmp/claude-0/s/696064399085/scratchpad/rs-dev-hooks/trial/se/internal/'
def sub(f,a,b):
    s=open(R+f).read(); assert s.count(a)==1,(f,s.count(a)); open(R+f,'w').write(s.replace(a,b))
sub('land/send.go','	list, err := learn.PrivateList(x)\n','''	if again != "git push" { // a push by hand is judged by the hook
		if no := forged(x, remote, ref); no != nil {
			return no
		}
	}
	list, err := learn.PrivateList(x)
''')
s=open(R+'land/send.go').read()+'''
// forged refuses an agent's push of a yes of the person that no branch of the remote has and that the door of the person here did not write.
func forged(x sio.IO, remote, ref string) *cli.Answer {
	if c := x.Harness.Caller(x.Env); c.By == "person" && !c.Within {
		return nil
	}
	_, sent, err := x.VCS.Outgoing(remote, ref, 0, nil)
	if err != nil {
		return refused(err, "se push")
	}
	for _, c := range sent {
		for l := range strings.Lines(c.Message) {
			k, _, ok := strings.Cut(l, ":")
			if ok && strings.EqualFold(strings.TrimSpace(k), vc.TrailerBlessed) && !state.BlessedHere(x, c.ID) {
				a := cli.Refuse(errid.ProcessPersonOnly, fmt.Sprintf("commit %.7s has the yes of the person, and SE here did not write it", c.ID), "the person runs se push in a terminal of their own, when the yes is theirs")
				return &a
			}
		}
	}
	return nil
}
'''
s=s.replace('import (','import (\n\t"fmt"\n\t"strings"\n\t"se/internal/state"\n\t"se/internal/vc"',1)
open(R+'land/send.go','w').write(s)
sub('state/verdict.go','	return cli.Result(strings.Join(append([]string{fmt.Sprintf("committed %.6s: %s is','''	if err := keepBless(x, c); err != nil {
		return cli.Fail(errid.StateWrite, "cannot keep the bless ("+err.Error()+")", "the person pushes it")
	}
	return cli.Result(strings.Join(append([]string{fmt.Sprintf("committed %.6s: %s is''')
open(R+'state/verdict.go','a').write('''
const blessedPath = ".se/blessed.txt"

func keepBless(x sio.IO, id string) error {
	was, _ := x.Files.Read(blessedPath)
	return x.Files.Write(blessedPath, append(was, id+"\\n"...), "settings")
}

// BlessedHere says whether the door of the person on this machine wrote the commit id.
func BlessedHere(x sio.IO, id string) bool {
	b, _ := x.Files.Read(blessedPath)
	return strings.Contains(string(b), id+"\\n")
}
''')
m=open(R+'settings/module.yaml').read(); assert '\nowns:\n' in m
open(R+'settings/module.yaml','w').write(m.replace('\nowns:\n','\nowns:\n  - {path: ".se/blessed.txt", local: true}\n',1).replace('      - {pattern: .se/sessions/, cause','      - {pattern: .se/blessed.txt, cause: only the yes of the person writes it}\n      - {pattern: .se/sessions/, cause',1))
