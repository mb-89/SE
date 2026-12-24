# A contract says only what is special

- **What is different:** two shapes in `contracts.cue` have a name. A `#Question` is a request that an answer answers, and a `#Set` is a value of
  many records with a key. 22 requests and 11 values say that name in place of two or three lines. The two lists at the end copy the words of a
  contract in fewer lines. An example and an error case share one shape, `#Case`.
- **For whom:** who writes a contract. One that says each word itself, as before, is right too, and so is that of a module from outside.
- **The harm it prevented:** none. The lines said the same thing 40 times.
- **The one rule that does:** what most contracts say has a name, and a contract says which name it takes.
- **What is lost:** nothing. No word has a default that it did not have before. `TestAContractThatLacksAWordIsRefused` holds that a request without
  `asks`, `answers` or `does` is refused, a value without `type` or `holds`, and a set without a `key`. It passes at the start commit too.
- **The proof:** the JSON of all contracts, with and without examples, is the same before and after, and so are the evaluated `assume`, `guarantee`,
  `act`, `invariant`, `examples`, `errors` and all types.
- **How it comes back:** revert `contracts.cue` and `examples.cue`; nothing else hangs on it.
