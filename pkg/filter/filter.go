package filter

import "context"

type Filter[T any] interface {
	Filter(ctx context.Context, elements []T) []T
}
