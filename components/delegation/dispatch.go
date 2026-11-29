package delegation

import "context"

// Fire fires the scheduled task once through its API trigger's fire URL with token, the text its
// session starts with; the service's answer.
type Fire func(ctx context.Context, trigger, token, text string) (*Obj, error)
