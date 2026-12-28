# Note, provisional: a check of borders for the project of a person

Bottom line: a module says in its `module.yaml` what it uses of other modules, and SE warns of each use that is not declared and of each declared one that nothing uses. For Go the reader exists. It must become one thing with #2601, or SE compares the same code with two lists.

An agent wrote this. Nothing is built, nothing is filed. Read in the code of `provisional/all` at `0dc1df30a`. The words on other languages are from memory; no tool was tried.

## How it would look

```yaml
# billing/module.yaml
code: [internal/billing/]
uses:
  - {module: customers, names: [Customer, Find]}
  - {module: clock}          # all that it offers
```

- "internal/billing/fee.go:41 uses customers.Delete, which billing does not declare; remedy: declare it under uses:, or use what customers offers."
- "billing declares customers.Find, and nothing uses it; remedy: take it out."
- Both are warnings. A project with no `uses:` gets none of them.
- SE can write the first list from the code, so nobody types it.

## What of SE's code can be taken

| Part | Use |
| --- | --- |
| `se/internal/testsel/uses.go` | reads with types which declaration uses which. It takes about 2 seconds for SE. It has all that is needed |
| the key `code:` in `module.yaml`, and `resolve/owns.go` | which file belongs to which module |
| `se/internal/checks/boundary` | not its reader: it reads text without types, its doors are fixed names of SE, and only tests of SE call it. Its list of outside things and its wording are a model |

No change of a compiler, no fork, no `-toolexec`.

## How it meets the two issues

- **#2601, the program stays as planned:** step 5.5 says which element may use which. SE compares at a push, by the direct imports. That is the same check on a coarser level, and an error there.
- **#2863, a change in one part stays there:** a list of the imports between SE's own modules that only gets shorter. That is the same data for one project.
- **One thing, provisional:** one reader (`uses.go`), one comparison, and one list of what is allowed. With a plan in step 5.5 the list comes from it, and `module.yaml` only names the single names. With no plan `module.yaml` is the list. #2863 uses the same comparison for its shrinking list. Other answer: three checks, each with its own list, which can say three things of one line of code.
- So #2601 should be built with `uses.go` and not with `go list`. That is the one change that must be decided before its build.

## Other languages

| Language | A tool that comes near | With types |
| --- | --- | --- |
| Python | Tach (declared and unused uses), import-linter | no, by imports |
| TypeScript | dependency-cruiser, `eslint-plugin-boundaries`; project references of the compiler | the first two by imports, the compiler with types |
| C# | NsDepCop, ArchUnitNET | yes |
| Rust | one crate for each module: Cargo refuses what is not declared; `cargo-udeps` finds the unused | yes |

SE would run the tool and give its finds in its own form, as it does with the tests. To be tried first: whether each names single names, or only modules.

## What stays invisible

Reflection and dynamic imports; a program that is started; a name put together at run time; a use through a file, a database or the network; code that was made and not read. SE says once, in the first report, that it cannot see these.

## The smallest trial

Three of SE's modules, `learn`, `checks` and `settings`, with their real uses. SE has about 95 uses from module to module by a rough count; #2863 counts 107 to 113 in another way.

1. Write their `uses:` from the code by the graph of `uses.go`.
2. Take five commits of the last week and compare: which new uses would it have named?
3. Report the finds, the false alarms by hand, and the time on top of the 2 seconds.

It is worth building when a commit gives less than one false alarm on average.
