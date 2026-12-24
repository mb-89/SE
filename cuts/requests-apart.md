# The requests on documents are a package of their own

- **What is different:** `doc/create`, `doc/patch`, `doc/get`, `doc/render` and `doc/trust` are answered in `se/internal/sedoc/part`. Before, they stood in `se/internal/sedoc`, beside
  the templates and the gate. Items, help, the editor and the checks use only the templates and the gate, so a change of a request reached them for nothing.
- **For whom:** a developer. `sedoc.Service` finds templates and checks. `part.Documents` has it inside, with the clock, the question to Git and the question to the sentinel.
  `Owner`, `Owners`, `HistoryPath` and `Snapshot` moved with it. A user and an agent notice nothing: names, texts and files are the same.
- **The harm that the old way prevented:** none; the two parts grew in one folder.
- **The one rule that does:** what answers on the hub stands in `part`, as in process, sentinel, agent and testsel.
- **What is lost:** nothing. The tests of the requests moved with them.
- **Where the case of a test is:** each keeps its name. What asks for a document stands in `part/`, in a file of the same name as before: the 8 tests on frozen versions, 9 of `service_test.go`,
  `TestRequestsOnTheHub`, `TestPullPushOnlyRefused`, `TestCardThroughTheGate`, `TestCheckWithoutWriting`, `TestCompanyNewTemplate`, `TestTrustAnswersTheHash` and
  `TestAnEditableFolderHasTheTemplates`. Five names are gone, and `adapter-manifests.md` and `unreached-functions.md` say why.
- **How it comes back:** move the files of `part` up again.
