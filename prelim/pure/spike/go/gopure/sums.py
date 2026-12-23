import json,sys,collections
r=json.load(open(sys.argv[1]))
N=len(r);L=sum(x["Lines"] for x in r);I=sum(x["Instrs"] for x in r)
def sh(f,k):
    s=[x for x in r if f(x)]
    print("%-58s n %5d %5.1f%%  lines %5.1f%%  instr %5.1f%%"%(k,len(s),100*len(s)/N,100*sum(x["Lines"] for x in s)/L,100*sum(x["Instrs"] for x in s)/I))
for c in ["pure","own","calls","undecided"]: sh(lambda x:x["Class"]==c,c)
eff=lambda x:set((x["Own"]+"+"+x["Calls"]).split("+"))-{""}
hard={"io","time","random"}
sh(lambda x:x["Class"] in("own","calls") and not(eff(x)&hard) and not (eff(x)&{"concurrency","package-variable"}),"impure only by writes to an argument")
sh(lambda x:x["Class"] in("own","calls") and not(eff(x)&hard) and (eff(x)&{"concurrency"}),"impure only by lock/goroutine (+arg)")
sh(lambda x:eff(x)&hard,"reaches io/time/random")
sh(lambda x:set(x["Own"].split("+"))&hard,"io/time/random by itself")
p=[x for x in r if x["Class"]=="pure"]
print("pure",len(p),"<=3 lines",sum(x["Lines"]<=3 for x in p),"<=5",sum(x["Lines"]<=5 for x in p),">=20",sum(x["Lines"]>=20 for x in p))
print("pure keyByValue",sum(x["KeyByValue"] for x in p),"and result",sum(x["KeyByValue"] and x["ResultByValue"] for x in p),"and >=10 lines",sum(x["KeyByValue"] and x["ResultByValue"] and x["Lines"]>=10 for x in p), "key and >=10 lines",sum(x["KeyByValue"] and x["Lines"]>=10 for x in p))
print("in door packages (se/internal/io...):")
r0=r
r=[x for x in r0 if not (x["Package"].startswith("se/internal/io") or x["Package"].startswith("se/internal/testkit"))]
N=len(r);L=sum(x["Lines"] for x in r);I=sum(x["Instrs"] for x in r)
print("without se/internal/io and testkit:",N)
for c in ["pure","own","calls","undecided"]: sh(lambda x:x["Class"]==c,c)
sh(lambda x:eff(x)&hard,"reaches io/time/random")
sh(lambda x:set(x["Own"].split("+"))&hard,"io/time/random by itself")
# packages, lines
g=collections.defaultdict(list)
for x in r0: g[x["Package"]].append(x)
rows=[]
for k,v in g.items():
    l=sum(x["Lines"] for x in v)
    f=lambda c:100*sum(x["Lines"] for x in v if x["Class"]==c)/l
    rows.append((l,k,len(v),100*sum(x["Class"]=="pure" for x in v)/len(v),f("pure"),f("own"),f("calls"),f("undecided")))
for x in sorted(rows,reverse=True)[:32]: print("%6d lines %-40s n %4d pure %3.0f%% | lines pure %3.0f own %3.0f calls %3.0f undecided %3.0f"%x)
