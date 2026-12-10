## book-v1 (the concept book as SE's documentation, first version)

The form runs; the text is weak. Direction: `ch8/docs-direction.md`. Build: `OBS=<obs clone> sh book/build.sh`.

### What is there
- `book/README.md`: what SE is, the Linux install line, update, and "Start here": the ten user stories, named by what a person wants to do, as wiki links to their headings in `book/ch2.md`. The list is generated.
- `book/manifest.md`: title SE, document type Concept book, `obsHtml` paged with cover and contents. The table of contents uses wiki links (with standard links obs built only the cover). `product.version` is `git describe --always` of HEAD, written by the generator.
- `book/ch1.md` to `book/ch8.md`: an H1, a placeholder introduction in a note callout, the marker `%% GENERATED ... %%`, then "What came out of this chapter".
  - ch1: value propositions (need, what SE does, measure), vision and scope cards, top risks. Parsed from `ch4/context-ch1-3.md`.
  - ch2: each story as a table (you do, SE does, the cases that run the row, matched to `se/tests/cases/S*.json`); the use cases.
  - ch3: F, IF, C and Q requirements; the RAID register.
  - ch4: criteria, function clusters, functions, own options. ch5: the winner, decision records, elements. ch6: contracts, element designs.
  - ch7: cases per file with status, and one table per case file. ch8: items, Go packages (files, test files, lines), progress notes.
  - Chapters 3 to 8 list their Markdown outputs, change requests and gate reviews.
- `book/gen.py`: throw-away generator; the next iteration ports it to `se`. Deterministic: two runs give the same files.
- `book/build.sh`: the generator, then obs to `book-out/se-book.html` (obs refuses a destination inside the vault).

### Limits and gaps
- Vault root: obs takes the manifest's folder as the vault, and links must stay inside it. So `book/` cannot link to or embed `ch4/` to `ch8/`, `changes/` or `gate-reviews/` as notes. Each source file is linked to its GitHub URL (branch concept-research); reference notes in `book/sources/` rendered as broken links and are gone. Markdown outputs are linked, never embedded. To embed them, the manifest must sit at the repository root, or obs needs a vault-root option. External links may raise obs's external-link lint.
- Install line: `git clone --branch release https://github.com/mb-89/SE.git ~/.se && ~/.se/RUNME setup install` (C21, Q4.vb). It does not run yet: there is no release this iteration, and RUNME is not at the repository root. Q4.vb reads the root `README.md`, so at release the root README must become `book/README.md`.
- The README says the person needs Claude Code or the Copilot CLI, signed in; SE registers the harness it finds and does not install one. To confirm.
- The change-request-to-chapter mapping is a hand table in `gen.py`.
- Missing: glossary, trace view, slideshows, the review tools (drift, links, terms before their glossary entry), the cold-read eval.
- Chapters 3 and 7 are long; card and requirement texts are shown in full.
- This worker could not run obs (the session's permission classifier refused the obs installer). The integrator rendered the book; the render, the warnings and the build time are the integrator's.
