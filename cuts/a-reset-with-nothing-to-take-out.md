# A reset of a key that the file does not hold touches no file

- **What is different:** `cfg reset` of a key that the settings file does not hold. SE cannot rewrite some files, such as one with an end of line that is neither that of Linux nor
  that of Windows. There the reset was refused with "nothing is written: change these lines by hand". Now it answers with the value in force, and the file stays as it is.
- **For whom:** a person with such a file. Where the key stands in it, the reset is refused as before, and so is each set.
- **The harm** that the refusal prevented: SE writes over a text that it cannot keep. With nothing to take out it writes nothing.
- **The one rule:** a file that holds none of the keys is given back as it is (`without` in `edit.go`).
- **What is lost:** nothing. The person does not hear of the odd end of line at that command, but at the first one that has to write.
- **How it comes back:** let `Unset` call `keep.YAML` also when it took nothing out.
