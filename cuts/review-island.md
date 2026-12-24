# The comments of a saved copy are found by one expression

- **Different:** one regular expression finds the script elements of a returned page. Before, a loop looked for each start and end by hand.
- **The harm it prevents:** the words of the island inside another script are taken for the comments.
- **The one rule:** a script element reaches from its tag to the next `</script`, and only its tag says what it is.
- **What is lost:** 0.2 seconds for a copy of 3.4 MB, once, when it comes back. 3,000 made pages gave the same answer.
- **Repaired on the way:** a copy with a sign such as the Turkish dotted capital İ before its comments comes back now. Its small form has another length, so the loop cut at a wrong place, and the comments were lost.
- **For whom:** nobody notices it: obs builds the page of today in the same step, which takes longer.
- **Back:** revert the commit "Pages: names, tags and scripts by one expression each".
