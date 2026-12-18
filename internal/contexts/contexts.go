package contexts

import "context"

type retryable string

const retryableKey retryable = "retryable-key"

func Retryable(ctx context.Context) bool {
	v, ok := ctx.Value(retryableKey).(bool)
	return ok && v
}

func SetRetryable(ctx context.Context, value bool) context.Context {
	return context.WithValue(ctx, retryableKey, value)
}
