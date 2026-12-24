# The refusal of a components list names all its faults

**A person sees it**, in one rare case: the list `components:` of `se.yaml` has two faults of different kinds, such as an entry that is no map and
`optional: maybe`. SE named the first kind, and the second one after the repair. Now it names both at once.

- **The harm it prevents:** a list that SE cannot read must not count as an empty one.
- **The one rule:** read the list once, and refuse with what does not fit.
- **What is lost:** nothing; each text of before stands in the new one. 30,000 made lists were read by the old and the new code to see that.
- **Back:** the second `yaml.Unmarshal` in `ReadList`.
