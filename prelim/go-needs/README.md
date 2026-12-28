# Trial: hooks into the build of Go (PROVISIONAL, 28 December 2026)

Question: can SE put its checks into the Go compiler? Yes, without a change to the compiler. Nothing here is part of SE yet.

A package says what it needs of the outside world: `//se:needs files,net` above its package clause. No such line: no check. An
empty one: it needs nothing.

| Part | What it does | How to run it |
| --- | --- | --- |
| `cmd/needsvet` | Follows each direct call through all packages, the libraries too, and names the way there. | `go vet -vettool=<path> ./...` |
| `cmd/needsbuild` | Stands before the compiler: a package that imports more than it declares does not build. Imports alone, no calls. | `go build -toolexec=<path> ./...`, or `GOFLAGS=-toolexec=<path>` for tests too |

## Seen

- Planted code: a call over two packages down to `os.ReadFile` is found. A call of a pure function of the same package is free. A
  file door that the caller hands in is free. With the hook `go build` and `go test` refuse an undeclared `os/exec`, and take a declared one.
- A copy of SE (11a666ec3), 68 packages outside the doors marked as needing nothing, 4 processors: 10.8 s the first time, 0.4 s
  again, 1.4 s after an edit in `internal/state`. Go keeps the results per package.
- 126 findings (`findings.txt` holds 126 lines). 103 lead through CUE, mostly its debug settings; 9 through `go/parser.ParseFile`, which reads
  no file when it gets the text; 2 are `http.Header.Get`, a mistake of the table of roots. The other 12 are worth a look: five
  of them use a real door directly (`learn/part.go:91`, `module/caught.go:33`, `module/real.go:22`, `work/queue.go:56` and `:63`).

## Not seen by it

Calls through an interface or a function value (wanted for a door that is handed in, a gap elsewhere), reflection, linkname, assembler, and
what a started program does. Google's Capslock does the same kind of search with a full call graph: compare before building more.

## Next, if it goes on

1. A list of libraries that a person trusts, each with its reason: CUE and `go/parser` alone take away 112 of the 126.
2. The same for the interfaces between modules: a manifest names what it uses of others.
3. A warning in `se check`; the hook in the build at most for a release.
