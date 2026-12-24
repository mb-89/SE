import sys
p=sys.argv[1]; t=open(p).read()
def f(a,b):
    global t
    assert t.count(a)==1,(t.count(a),a); t=t.replace(a,b)
f("""   - \\`design\\`: write the Design chapter. Do not argue choices the Overview made. Write no code.
""","""   - \\`design\\`: write the Design chapter. Do not argue choices the Overview made. Write no code.
     Leave the builder nothing to make up. Read your Design once as the one who builds it. Look for each number, limit, unit and
     error case that they would have to choose, and for each promise that the named functions cannot keep. Set each one, or ask it
     as an open point that needs \\`decision\\`, with your Proposal.
""")
i=t.index("then build: tests first and red, then the\n"); j=t.index("then the tests green.",i)+len("then the tests green.")
t=t[:j]+"""
     A blessed Design can still have a gap. Is it small and easy to turn round, such as a limit or a unit? Choose, and write it as the
     first row of \\`### Choices\\`, which begins with \\`Chosen by me:\\` and says what else it could be. Is it a contradiction, or a choice
     that somebody would notice? Then do not settle it alone: build what stands without it, and ask it as the first open point, with
     your Proposal.
    """+t[j:]
open(p,'w').write(t)
