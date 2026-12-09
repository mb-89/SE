package guidance

import (
	"errors"

	"se/internal/cli"
	sio "se/internal/io"
)

// ledgerPath is the load ledger (C41, ledger/1): the guidance loaded in this session, with why and source.
const ledgerPath = ".se/load-ledger"

// Explain is `se explain` (C27): the guidance loaded for this step, from the load ledger. With no ledger, explain
// works from the next step on (C27 error 1). Reading the ledger is not built yet.
func Explain(x sio.IO) cli.Answer {
	_, err := x.Files.Read(ledgerPath)
	switch {
	case errors.Is(err, sio.ErrNotFound):
		return cli.Refuse("no load ledger for this session", "explain works from the next step on; run se explain again then")
	case err != nil:
		return cli.Fail("cannot read "+ledgerPath+" ("+err.Error()+")", "check the file and run se explain again")
	}
	return cli.Stub()
}
