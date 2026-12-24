# `Log.AppendRaw` is gone

- **What is different:** the log had a second way in, for the bytes of a message. Only a test called it, and `unreached.yaml` listed it.
- **For whom:** nobody. Each line comes over the hub, which reads the bytes with the same strict function.
- **The harm it prevented:** a log line of a newer SE is written half. The hub refuses it before the log sees it.
- **The one rule that does:** `TestContractRefusesNewer` sends the same bytes through the hub now, and checks that nothing is written.
- **What is lost:** nothing.
- **How it comes back:** eight lines in `log/append.go`: `msg.DecodeInto`, then `Append`.
