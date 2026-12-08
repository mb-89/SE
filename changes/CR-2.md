**CR-2: the cap on parallel workers is a setting; CR-1 open points for chapters 2 to 4** (8 Dec 2026)

State: kept, not fed forward yet. Enters at chapter 2 (finding 17), the C3 part at chapter 3.

## The idea
The person's words (8 Dec, during the chapter 7 method talk): "right now, we want to limit that because the system doesn't work well. That doesn't mean that forever that limit is not going to change. So I guess C3 really means ... there is a cap on the number of parallel workers to keep the work understandable for whoever manages it, for the user. And I guess that's a configurable value ... the default ... would be 1 ... a project can increase it ... if we gain confidence that we can do more, we will increase it."

Draft for C3 (to check at entry): "SE shall run at most as many workers at a time as a setting allows, so that the person can follow the work. The default is 1." Why: the person must be able to follow the work. Source A4 stays; the setting comes from story 3.1.

## Also in this change request (open points of the CR-1 delta review)
| # | Point | Chapter |
|---|---|---|
| 4 | Who may change what (values, tools, "every guardrail"; the agent's changes; locked settings; merge of list values) | 3 |
| 5 | Session scope (end, resume, compaction, workers, cloud restart, foreign project, clean-up); F11 expiry test | 2, 3 |
| 12 | f27 flows: confirm, session start and end; f22 to f24 read `config` | 4 |
| 16 | Requirement form: the definition inside F11, "at once", F36 repeats F11 | 3 |
| 17 | Stories 3.1 and 3.2: process words, UC11 dropped or deferred idea, Assumes lines, RAID entries | 2 |

## Suspects
Not run yet (`ch6/evidence/e2_suspects.py`). First guess for C3: C4, E5 Delegation, C20, E2 (the setting), the chapter 7 wave plan.

## Decision for the person
When to feed it forward: before chapter 7, or after it. With the default at 1, chapter 7 and 8 work the same either way.
