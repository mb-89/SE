# One refusal of another version

- **What is different:** the log and the notes had their own words for an ask of another version. They now give those of every message:
  "log v2 is newer than this se reads (v1)" and not "log v2 is not the version this se reads (v1)".
- **For whom:** who reads that refusal. The hub checks each message first, so only a caller inside SE that goes past the hub gets it.
- **The harm it prevented:** an element takes a message that it does not understand. It still refuses, with the same ID.
- **The one rule that does:** `msg.CheckVersion` decides for all.
- **What is lost:** nothing. For an older version the remedy now names the sender, as it does everywhere else.
- **How it comes back:** put the text back into `checkAsk` in `log/append.go`.
