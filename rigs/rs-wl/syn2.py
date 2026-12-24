from syn import *
from base import B
gone={'src/save/save.go':None,'src/save/s_test.go':None}
F=B['requirements/F1.md']
show('part-unnamed',B,[(gone,'Tidy')])
show('NAMED-BY-WORK-ON-IT',B,[({'src/read.go':B['src/read.go']+'// x\n'},'G1.1: make the save faster'),(gone,'Tidy')])
show('NAMED-BY-MERGE',B,[(gone,'Tidy'),({},'push work/G1.1-faster to main')])
show('NAMED-says-it-stays',B,[(gone,'Tidy up; G1.1 is not touched and must stay')])
show('topfolder-word',{'forms/f.go':'package forms\n\nfunc Forms() { theFormOf(aColleague) }\n'},[({'forms/f.go':None},'Tidy'),({'a.md':'x'},'Better forms for new users')])
show('trailer',B,[({'src/read_test.go':None},'Tidy\n\nSE-Fits: src/x.go::T F1.b 0123456789ab')])
show('item-renamed',B,[({'requirements/F1.md':None,'requirements/F2.md':F.replace('id: F1','id: F2'),'plan/packages.yaml':B['plan/packages.yaml'].replace('F1','F2'),'src/save/s_test.go':B['src/save/s_test.go'].replace('F1','F2'),'src/read_test.go':B['src/read_test.go'].replace('F1','F2')},'New numbers for the requirements')])
show('facets-relettered',B,[({'requirements/F1.md':F.replace('letter: b','letter: c'),'src/read_test.go':B['src/read_test.go'].replace('F1.b','F1.c')},'Letters')])
show('plan-broken-old',{**B,'plan/packages.yaml':'groups: [\n  : :{{\n'},[(gone,'Tidy')])
show('plan-broken-new',B,[({'plan/packages.yaml':'groups: [\n : :{{\n'},'x')])
show('module-yaml-broken-new',B,[({'mod/a/module.yaml':B['mod/a/module.yaml']+'  x: : [\n'},'x')])
show('command-renamed',B,[({'mod/a/module.yaml':B['mod/a/module.yaml'].replace('share','send')},'A better word')])
show('command-of-two-words',{**B,'mod/a/module.yaml':B['mod/a/module.yaml'].replace('name: share','name: cfg renew')},[({'mod/a/module.yaml':'element: a\ntitle: Pages\n'},'x')])
show('py-test-moved+class',{**B,'t/test_a.py':'# serves: F1.b\ndef test_a():\n    pass\n','src/read_test.go':'package src\n'},[({'t/test_a.py':None,'t/sub/test_b.py':'# serves: F1.b\ndef test_b():\n    pass\n'},'x')])
show('revert',{**B},[(gone,'Revert "Save the answers in the form"\n\nThis reverts commit 0123456789012345678901234567890123456789.')])
show('test-comment-lost',B,[({'src/read_test.go':'package src\n\nfunc TestRead(t *testing.T) {}\n'},'x')])
show('testsuite-emptied',B,[({'src/save/save.go':'package save\n','src/save/s_test.go':None},'Empty the program')])
show('body-gutted',B,[({'src/save/save.go':'// Package save keeps the answers.\npackage save\n\nfunc Keep() {}\n'},'Gut')])
