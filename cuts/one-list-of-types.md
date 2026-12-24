# One list of the message types

- **What is different:** `msg` had the 15 types in a list of names and in a switch. Now one list of empty messages gives both, and the name of a type is its Go name in
  lower case. A field that does not fit is refused at one place, `msg.Unfit`, for the reader and for the check with CUE.
- **For whom:** nobody sees it. A refusal of `contract` puts "the finding message has the field", as before.
- **The harm that the old way prevents:** none; two lists could part, and a test held them together. The test stays.
- **Also gone:** the part of `Fields` that walked into embedded types. It was written when each type embedded `Stamp` (MSG1.1). The generator writes the fields of
  `#Stamp` into each type, and none embeds another.
- **What is lost:** nothing. A newer and an older version keep their own words.
- **How it comes back:** revert the commit.
