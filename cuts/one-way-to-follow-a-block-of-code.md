# The check of issue references follows a block of code as every other reader does

- **What is different:** `issuerefs` had its own way to find the front matter and the blocks of code of a page. It asks `keep.Cut` and `keep.Fence` now. So a block of code
  that begins inside a list item, or ends only with a mark as long as its first one, is read as code.
- **For whom:** whoever writes a page with `#12` in such a block: the warning on it goes. Nobody gets a new warning for a block that was right before.
- **The harm that it prevents:** a warning on an example that no reader takes for a reference. **The one rule:** one way to say what is code. **What is lost:** nothing.
- **How it comes back:** the two loops in `units`, and the pattern `fence`.
