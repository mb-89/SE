package outputs

import (
	sio "se/internal/io"
)

// Blessed gives the trailers of the merge of a blessed step, as the flow tool writes them.
func Blessed(step string) sio.Trailers {
	return sio.Trailers{{Key: "SE-Issue", Value: "o/r#7"}, {Key: "SE-Blessed", Value: "kim 2026-12-22T21:08:00Z"}, {Key: "SE-Step", Value: step}}
}
