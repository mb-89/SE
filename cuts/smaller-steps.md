# Smaller steps with the same result

Nobody notices any of these. Each was compared with the start over changed examples of every template (see the last commit).

- `gate.go`: the document without its wrong fields is carried on from round to round, and no longer built three times. The error of an unknown field is written in one place, the order of names too.
- `inside.go`: the walk of a list is part of the walk. The gate and the walk ask for the entry of a list with the same function (`entryAt`).
- `html.go`: the style tokens are read as values, not tried as three types one after the other.
- `part/part.go`: the list of changed files is read through JSON, whether it came over the hub or from the same process. The files door comes from `module/world`, as in the other parts.
- **The harm / the one rule / what is lost:** nothing was prevented by the longer form, and nothing is lost.
