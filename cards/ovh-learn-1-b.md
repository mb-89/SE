# For the owner: what the contest on learn found and left in

**Bottom line.** Two parts wait for issues that may not need them any more. Nothing here is removed.

## The collector of the notes

`se/internal/learn/notes/collect.go` and most of `report.go` answer the request `notes/collect`: draft a report on the open notes, check it, file it, close the notes.
No program starts it. The end of a gate preparation does the same in `se/internal/app/gateprep.go`, with its own file and its own questions, and the retro
closes its notes by itself. The design of #2517 still names the collector. **Proposal:** when #2517 is judged, say that the preparation needs no collector.
Then about 300 lines of code go, 200 lines of tests, the request `notes/collect` with its three ports, and the second way to keep notes in `add.go`. Who uses it today: nobody.

## The step with the most time

`MostTime` in `se/internal/learn/retro/measure.go` waits for #2905. The newest design of #2905 builds in the flow tool and says that SE's retro does not change.
**Proposal:** take the function and its test out once that design is blessed. About 20 lines. Who uses it today: nobody.

## Words of the report that begin small

The chapter "Rules" begins "rules refused 3 calls.", and three classes of findings begin with "rules". It looks like a change of names that went over the texts.
**Proposal:** a capital letter. Not done here, for a cut changes no text.
