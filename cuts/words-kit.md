# Two texts of the test kit

- **What is different:** `kit.Sends` reads its message in one way for a message and for bytes. A message that `msg.Encode` refuses is one "that its
  readers refuse". `kit.Refused` names the first empty part of a refusal, and not all of them.
- **For whom:** who reads a red test. Each fault still turns the test red.
- **The harm it prevented:** none.
- **The one rule that does:** one text for each kind of fault.
- **What is lost:** a refusal with two empty parts shows them one after the other.
- **How it comes back:** revert `Sends` and `Refused` in `kit.go`.
