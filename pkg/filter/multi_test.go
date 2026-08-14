package filter

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_multiFilter_Filter(t *testing.T) {
	type args[T any] struct {
		ctx      context.Context
		elements []T
	}
	type testCase[T any] struct {
		name string
		f    *multiFilter[T]
		args args[T]
		want []T
	}
	tests := []testCase[int]{
		{
			name: "empty",
			f:    NewMulti[int](nil, nil),
			args: args[int]{ctx: context.Background(), elements: []int{1, 2, 3}},
			want: []int{1, 2, 3},
		}, {
			name: "one",
			f:    NewMulti([]Filter[int]{NewRandom[int](1)}, nil),
			args: args[int]{ctx: context.Background(), elements: []int{1, 2, 3}},
			want: []int{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equalf(t, tt.want, tt.f.Filter(tt.args.ctx, tt.args.elements), "Filter(%v, %v)", tt.args.ctx, tt.args.elements)
		})
	}
}
