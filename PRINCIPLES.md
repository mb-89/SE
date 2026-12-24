# The person's standing design principles

Every design and every build of SE keeps these principles. Where one does not hold, the design says why, in one
sentence; "simpler for now" is no reason. RULES.md holds the standing rules of the process, which the retro checks.
These principles are about what we build, and the overhaul checks them (F22.g, LN2.10): each names what the overhaul
measures.

- **Many by default.** Where something can be one or many (workers, integrators, processes, files, copies, hosts,
  sessions), build for many and configure one. Exactly one is a decision with its reason written down. Changing one
  into many later means changing everything built on the one.
  The overhaul reports each place with a fixed count of one and no written reason.
- **Batch by default.** Before doing something item by item, ask: can it be batched? Is there a batch mechanism
  (a batch API, one request for many items, one write for many changes)? If yes, use it. If no, decide whether to
  build one. Waiting up to one minute to collect a batch is always acceptable: an outbox for writes, an inbox for
  reads.
  The overhaul reports each loop that calls an outside service once per item, and each batch mechanism on offer
  that is not used.
- **Read once, share the answer.** A result is cached, and every caller in the same window gets the same answer
  instead of asking again. A repeated read of an outside service is conditional (an ETag, or a time of change): an
  unchanged answer then costs nothing.
  The overhaul reports each repeated read that is not conditional, and each result two callers fetch apart.
- **Pure functions.** Logic is a pure function of its inputs; only doors (the I/O modules) meet the outside world.
  A pure function is tested in memory and can be cached and batched.
  The overhaul reports each function outside a door that both computes and does I/O, with its share of the code.
- **Locality.** What changes together lives together. A change to one module touches one folder; nothing is shared
  that only one module uses, and nothing is copied that two modules need.
  The overhaul reports the files with high reach and churn, and the copies (LN2.8).
- **One fact, one home.** A fact stands in the one place where it fits best: where its readers act on it, or where it changes first.
  Every other place refers to it. A text says nothing of what it does not own, and nothing that its reader sees anyway, such as how many
  rows a table has. In code, one list, one number and one rule has one place.
- **A check that knows its fix applies it.** Some checks can name the one command or edit that repairs what
  they found. Such a check does the repair and says what it changed. It refuses only where the repair needs a judgment.
  The overhaul asks of each remedy text whether the check could apply it itself.
