from syn import *
util='def total(prices):\n    return sum(price for price in prices)\n\ndef average(prices):\n    return total(prices) / len(prices)\n'
B={'shop/__init__.py':'','shop/money.py':util,'tests/test_money.py':'from shop.money import total\n\ndef test_total():\n    assert total([1])\n','README.md':'# Shop\n'}
show('py-package-renamed',B,[({'shop/__init__.py':None,'shop/money.py':None,'store/__init__.py':'','store/money.py':util,'tests/test_money.py':B['tests/test_money.py'].replace('shop','store')},'Rename the package')])
js="module.exports.total = function (prices) {\n  return prices.reduce((a, b) => a + b, 0)\n}\n"
show('js-to-mjs',{'lib/money.js':js},[({'lib/money.js':None,'lib/money.mjs':js.replace('module.exports.total =','export const total =')},'Use ES modules')])
show('py-moved-into-existing-dup',{'a/money.py':util,'b/money.py':util+'\n# the copy\n'},[({'a/money.py':None},'One copy is enough')])
show('dup-and-other-changed',{'a/money.py':util,'b/money.py':util+'\nLIMIT_OF_ALL = 3\n'},[({'a/money.py':None,'b/money.py':util+'\nLIMIT_OF_ALL = 4\n'},'One copy is enough')])
show('dist-built-js',{'dist/bundle.js':js,'src/money.js':js,'.gitignore':'x\n'},[({'dist/bundle.js':None,'.gitignore':'dist/\n'},'Do not commit what the build makes')])
show('testdata',{'pkg/testdata/broken/main.go':'package main\n\nfunc main() { thisDoesNotCompile( }\n','pkg/a.go':'package pkg\n\nfunc A() {}\n'},[({'pkg/testdata/broken/main.go':None},'The fixture is not read')])
show('testdata2',{'pkg/testdata/broken/main.go':'package main\n\nfunc main() { thisDoesNotCompile( }\n','pkg/a.go':'package pkg\n\nfunc A() {}\n','notes.md':'n'},[({'pkg/testdata/broken/main.go':None,'notes.md':None},'The fixture is not read')])
show('split-package',{'a/all.go':'package a\n\nfunc One() { firstThing(here) }\n\nfunc Two() { secondThing(here) }\n\nfunc Three() { thirdThing(here) }\n'},[({'a/all.go':None,'one/one.go':'package one\n\nfunc One() { firstThing(here) }\n','two/two.go':'package two\n\nfunc Two() { secondThing(here) }\n','three/t.go':'package three\n\nfunc Three() { thirdThing(here) }\n'},'Split')])
show('one-stub',{'a/doc.go':'package a\n'},[({'a/doc.go':None,'b/doc.go':'package b\n'},'Move')])
