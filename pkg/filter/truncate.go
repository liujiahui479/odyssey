package filter

import (
	"context"
	"errors"
	"math/rand"
)

type truncate[T any] struct {
	truncateFunc TruncateFunc
}

func NewTruncate[T any](truncateFunc TruncateFunc) *truncate[T] {
	return &truncate[T]{truncateFunc: truncateFunc}
}

func (t *truncate[T]) Filter(_ context.Context, elements []T) []T {
	if t.truncateFunc == nil {
		return elements
	}
	total := len(elements)
	size := t.truncateFunc(total)
	if size <= 0 {
		return nil
	}
	if total < size {
		return elements
	}
	return elements[:size]
}

type TruncateFunc func(total int) (size int)

func Fixed(size int) TruncateFunc {
	return func(int) int { return size }
}

func Rand() TruncateFunc {
	return func(total int) int {
		if total == 0 {
			return 0
		}
		return rand.Intn(total)
	}
}

func RandSize(size int) TruncateFunc {
	return func(int) int {
		return rand.Intn(size)
	}
}

func RangeSize(min, max int) (TruncateFunc, error) {
	if min >= max {
		return nil, errors.New("min must be less than max")
	}
	return func(int) int {
		return rand.Intn(max-min) + min
	}, nil
}

func Percent(percentage float64) TruncateFunc {
	return func(total int) int {
		return int(float64(total) * percentage)
	}
}

func Multi(truncators ...TruncateFunc) TruncateFunc {
	return func(total int) int {
		for _, truncator := range truncators {
			total = truncator(total)
		}
		return total
	}
}
