# The answer of items/ids is made in one place

- **What is different:** the answer was built key by key from four functions, each with its own lock, and read back into the type
  `items.IDs`. Now `Index.IDs` fills that type. The count of a prefix is counted at the ask, and is kept no more. The first start and the
  next starts read the files by one function (`fill`), and set the base by one (`rebase`).
  The names of the fields as constants (`items.FieldKnown` and five more) are gone: the type names them, and nobody outside read them.
- **For whom:** a program that reads the raw answer. `kinds`, `used` and `count` are left out when they are empty: the contract
  has them as optional. The only readers in SE read the type, and an empty list there is the same.
- **The harm that it prevents:** a new ID must not be one that somebody uses.
- **The one rule:** an ID is used when a file has it now or had it since the start.
- **What is lost:** nothing. A count costs one walk over the used IDs, and only the giver of new IDs asks for it.
- **Back:** the commit alone.
