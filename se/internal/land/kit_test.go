package land

import (
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/state"
	"se/internal/testsel/part"
)

// The three ways in, with the tests that the program hands in.

func Push(x sio.IO, schema state.Schema, bump string) cli.Answer {
	return Land{part.Tests{}}.Push(x, schema, bump)
}

func PushWork(x sio.IO, schema state.Schema, bump string) cli.Answer {
	return Land{part.Tests{}}.PushWork(x, schema, bump)
}

func Release(x sio.IO, schema state.Schema, t cli.Term) cli.Answer {
	return Land{part.Tests{}}.Release(x, schema, t)
}
