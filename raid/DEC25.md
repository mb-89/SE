---
id: DEC25
template: se-std/item/raid
type: decision
probability: 2
impact: 3
state: open
from: 5.4 record 8f
tripwire: A test the ripple skipped fails later on the merged result
fallback: Affected packages (runner-up of 8f).
---

8.40 Go test cache (Checks).
Why: Changed by CR-18: two layers. Top: SE's impact layer in Checks, independent of the language. It follows a change to the message types it touches and to the tests that use them. It stops at a contract whose tests still pass. A test runs only on proof that one of its inputs changed. A non-I/O test's inputs are its module's code and the message types it uses. The reason is that only I/O modules touch the outside world. An I/O module's test inputs are its module's code and the version of the outside tool it drives. I/O tests do not run on every merge into main. Below: the language's own selector refines inside a module, through a port of Checks; Go's test cache is the first adapter. A language with no adapter runs all tests of each affected module.
Binds: SE's impact layer works for every language; each language adds a selector adapter below it. Code outside the I/O modules cannot touch the outside world (an import check).
Rejected: 8.41 Affected packages (scored 3 against 6 for the choice). Also rejected: 8.43 File deps per test (Guardrails -1: Files read by child processes are missed (row 8, safety study). So an affected test can be skipped and the push guard passes unproven work.). Also rejected: 8.42 Old test door (scored 0 against 6 for the choice).
Back-check: Go's cache reruns only tests whose inputs changed. It does not see files read at run time unless declared, the case old SE retested around. Only I/O modules read files now, so that case is confined to their tests.
