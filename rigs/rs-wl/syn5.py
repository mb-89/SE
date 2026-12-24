from syn import *
from base import B
# missed losses
show('a program of a part that stays, no test of its own',{**B,'src/save/print.go':'package save\n\n// Print sends the form to the printer.\nfunc Print() { sendToThePrinter(theForm) }\n'},[({'src/save/print.go':None},'Tidy')])
show('program of a folder that stays, no part',{**B,'src/print.go':'package src\n\n// serves: F1.b\nfunc Print() { sendToThePrinter(theForm) }\n'},[({'src/print.go':None},'Tidy')])
show('page/doc of a design',{**B,'design/D1.md':'---\nid: D1\nkind: design\ntitle: How it saves\nserves: [F1.a]\n---\n\nIt saves.\n'},[({'design/D1.md':None},'Tidy')])
show('shell script + css + html',{**B,'tool/run.sh':'#!/bin/sh\necho the release script of the project\n','web/page.html':'<html>'},[({'tool/run.sh':None,'web/page.html':None},'Tidy')])
show('program at the top folder',{**B,'main.py':'def main():\n    everythingThatThisDoes(now)\n'},[({'main.py':None},'Tidy')])
show('a part moved to backlog of plan: row removed with program',B,[({'plan/packages.yaml':'groups: {}\n','src/save/save.go':None,'src/save/s_test.go':None},'Tidy')])
show('statement of a facet gutted',B,[({'requirements/F1.md':B['requirements/F1.md'].replace('a colleague reads the work.','nothing.')},'x')])
