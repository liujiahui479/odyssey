package filter

import (
	"context"
	"math/rand"
)

type randomFilter[T any] struct {
	rate float64
}

func NewRandom[T any](rate float64) *randomFilter[T] {
	return &randomFilter[T]{rate: rate}
}

func (f *randomFilter[T]) Filter(ctx context.Context, elements []T) []T {
	result := make([]T, 0, len(elements))
	for _, element := range elements {
		if rand.Float64() > f.rate {
			result = append(result, element)
		}
	}

	return result
}
