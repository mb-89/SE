p='/tmp/claude-0/s/696064399085/scratchpad/rs-cn1/new/se/cmd/cmpc/main.go'
s=open(p).read()
s=s.replace('''	var doc struct {''','''	os.WriteFile(os.Args[3]+".old.json", oj, 0o644)
	os.WriteFile(os.Args[3]+".new.json", nj, 0o644)
	if len(os.Args) > 4 {
		return
	}
	var doc struct {''',1)
open(p,'w').write(s)
