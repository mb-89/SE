# `Log.AppendRaw` is gone

- **What is different:** the log had a second way in, for the bytes of a message. Only a test called it, and `unreached.yaml` listed it.
- **For whom:** nobody. Each line comes over the hub, which reads the bytes with the same strict function.
- **The harm it prevented:** a log line of a newer SE is written half. The hub refuses it before the log sees it.
- **The one rule that does:** `TestContractRefusesNewer` sends the same bytes through the hub now, and checks that nothing is written.
- **What is lost:** nothing.
- **The open issue #2807 (RD1.8) does not need it:** it keeps the interfaces `log/append`, `log/read` and `notes/local`, and never names `AppendRaw`.
  The list of unreached parts had put the function under that issue, because the issue rewrites the log.
- **How it comes back:** eight lines in `log/append.go`: `msg.DecodeInto`, then `Append`.
