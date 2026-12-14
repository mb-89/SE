# Marked values: config and persistent

Parked idea (DEC-U74). Not planned. It needs a detailed look before it becomes a function.

## The idea

- A hub value lives only while the hub runs. When the hub stops, every value is back at its default (DEC-U41,
  amended). That is the normal behaviour.
- A value that must outlive the hub is **marked** by whoever defines it. Two marks:
  - **Config value:** SE projects it into the config files with its current value. A person can read and edit it
    there.
  - **Persistent value:** for example a counter. SE keeps a copy on disk, maybe also in the cloud. The copy is
    written on each change, or every few minutes.
- No other value is stored. A value with no mark is never written to disk.

## Open points

- How a definition marks a value, and where the mark lives (the contract, the manifest).
- Which config file a config value goes to, and how an edit in the file reaches the hub.
- When a persistent value is written: on each change, or batched every 2 to 3 minutes. What a crash may lose.
- Where the cloud copy lives, and who may read it.
- Which values need a mark at all. Candidates: counters such as the undo use count (DEC-U58).

## Source

The person, in chat: "If we ever want something like persistent values, like values that live through different
sessions, they go into the config... Maybe we need to mark values. Somebody defines a value and marks it as a config
value, and then it automatically is projected into the config files with its value. And the same we could do for
persistent values... We need to look into this in detail. Park this."
