---
title: SP8 run log
---
# SP8 run log

All note texts are made up. Times are seconds between shell clock reads around the tool calls. Claude Code 2.1.346,
cloud container. Test artifact: `https://claude.ai/artifact/GthmUaWyWkYo2FfYxYUMKm` (private, kept, D8).

## Main session (permission mode auto)

| Step | Call | Result |
|---|---|---|
| 0 | `Artifact` publish `page.html`, capabilities `db` with rule `notes` read admin, write admin | Published, version 1, "readable by only you". No prompt. |
| 1 | `ArtifactData set notes/n-001` | "Database set committed", version 1. |
| 2 | `ArtifactData list notes`, sent in the same model step as step 1 | 1 document, n-001. Step 1 to step 2 together: 0.39 s. |
| 3 | `ArtifactData batch`, 5 `set` writes (n-002 to n-006) | "committed atomically — 5 writes". |
| 4 | `ArtifactData query notes` where `session eq s-other`, same step as 3 | 2 documents, n-004 and n-006. |
| 5 | `ArtifactData list notes` with `as_level interact` | "No documents matched": the rule hides the notes from a non-editor. |
| 6 | `ArtifactData batch`, 2 `delete` writes pinned `if_version 1` | "committed atomically — 2 writes". |
| 7 | `ArtifactData list notes` | 4 documents: n-001, n-002, n-003, n-005. |
| 8 | `ArtifactData set notes/n-001` without `if_version` | Refused: "version_mismatch: notes/n-001 already exists and this write carried no if_version — nothing was written". |
| 9 | `ArtifactData delete notes/n-004` pinned `if_version 1` (already deleted) | Refused: "version_mismatch: the document is no longer at version 1 … nothing was written". |

## Worker child session (permission mode default, set by the spike)

Session `session_01HPuFoFiJFQ7o1xgGNYxw82`, created with `create_session`, archived after the case.

| Step | Call | Result |
|---|---|---|
| W1 | `ToolSearch select:ArtifactData` | Loaded. Decision "accept", source config. |
| W2 | `ArtifactData list notes` | 4 documents, the same as main step 7. Decision "accept", no prompt. |
| W3 | `ArtifactData set notes/n-101` | No result. Session status "requires action": "Waiting on permission: ArtifactData", "Approve or deny ArtifactData". Not approved, not retried. |
| W4, W5 | `delete n-005`, `list` | Not run: the session was interrupted at W3 and archived. |

Main `list` after the interrupt: still n-001, n-002, n-003, n-005. Nothing from the worker was written.

Worker cost for the whole session: input 6, output 800, cache read 159,937, cache write 65,568 tokens. Almost
all of it is the session's start context. The model step after the W2 list result added 600 cache-write tokens
for a 4-note list.
