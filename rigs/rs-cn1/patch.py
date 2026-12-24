import re
p='/tmp/claude-0/s/696064399085/scratchpad/rs-cn1/new/se/cmd/cmpc/main.go'
s=open(p).read()
i=s.index('	res := []struct{'); 
s=s[:i]+'''	full := func(cat string, ex map[string]string, f, src string) string {
		m := map[string]string{}
		for k, v := range ex {
			m[k] = v
		}
		m[f] = src
		return join(cat, m)
	}
	_ = small
	for f, src := range ne {
		if f == "internal/msg/examples.cue" {
			continue
		}
		for _, r := range []struct{ name, re, to string }{{"call name", `calls:(\\s*)\\[\\{name:\\s*"[^"]+"`, `calls: [{name: "zoo/x"`}, {"before name", `before:(\\s*)\\[\\{name:\\s*"[^"]+"`, `before: [{name: "zoo/x"`},
			{"given name", `given:(\\s*)"([a-z/]+)":`, `given: "zoo/x":`}, {"writes name", `writes:(\\s*)"([a-z/*]+)":`, `writes: "zoo/x":`}, {"when name", `when:(\\s*)\\[\\{name:\\s*"[^"]+"`, `when: [{name: "zoo/x"`},
			{"call other name", `calls:(\\s*)\\[\\{name:\\s*"[^"]+"`, `calls: [{name: "cfg/get"`}, {"before other", `before:(\\s*)\\[\\{name:\\s*"[^"]+"`, `before: [{name: "cfg/get"`}} {
			re := regexp.MustCompile(r.re)
			for i, loc := range re.FindAllStringSubmatchIndex(src, 6) {
				m := src[:loc[0]] + string(re.ExpandString(nil, r.to, src, loc)) + src[loc[1]:]
				try(fmt.Sprint(f, " ", r.name, " ", i), full(oc, oe, f, m), full(nc, ne, f, m))
			}
		}
	}
}
'''
s=s.replace('	n, acc, diff := 0, 0, 0','	if len(os.Args) > 3 { doc.Requests, doc.Values = nil, nil }\n	n, acc, diff := 0, 0, 0')
open(p,'w').write(s)
