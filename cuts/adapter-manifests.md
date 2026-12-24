# An adapter covers what it draws

- **What is different:** the two CUE manifests `adapters/html.cue` and `adapters/markdown.cue`, their schema `se/std/structure/adapter.cue` and the code that read them are gone. The map of the
  renderers of an adapter says what it covers. The levels `fallback` and `none` of a manifest are gone too: no adapter used them.
- **For whom:** a developer who writes an adapter: they add an entry to `sedoc.Adapters`, and nothing beside it. The page, the answer of `se doc render` and the lines on parts that are
  drawn as a table are the same.
- **The harm that it prevented:** a manifest that promises a renderer which is not there.
- **The one rule that does:** what an adapter covers is what it has a renderer for, so the two cannot differ.
- **What is lost:** the place where a module of a company could one day declare an adapter as data. No program reads one: a code part of a module is never loaded.
- **Tests:** `TestManifestChecked` and `TestNoneIsNotApplicable` had only the manifest as their matter and went. `TestExactBeatsPattern` is `TestTheNearestRendererDraws` now, with more cases.
- **How it comes back:** `LoadManifest` of the start, called by `Adapters`.
