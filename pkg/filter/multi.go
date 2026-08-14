package filter

import (
	"context"
	"reflect"
	"time"
)

type multiFilter[T any] struct {
	filters     []Filter[T]
	filterNames []string

	telFn TelemetryFunc
}

func NewMulti[T any](filters []Filter[T], telFn TelemetryFunc) *multiFilter[T] {
	names := make([]string, 0, len(filters))
	for _, f := range filters {
		t := reflect.TypeOf(f)
		names = append(names, t.Elem().Name())
	}
	return &multiFilter[T]{filters: filters, filterNames: names}
}

func (f *multiFilter[T]) Filter(ctx context.Context, elements []T) []T {
	for i, filter := range f.filters {
		now, before := time.Now(), len(elements)
		elements = filter.Filter(ctx, elements)
		if f.telFn != nil {
			f.telFn(f.filterNames[i], time.Since(now), before-len(elements))
		}
	}
	return elements
}
