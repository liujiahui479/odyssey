package filter

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_truncate_Filter(t *testing.T) {
	type args[T any] struct {
		ctx      context.Context
		elements []T
	}
	type testCase[T any] struct {
		name   string
		filter *truncate[T]
		args   args[T]
		want   []T
	}
	tests := []testCase[int]{
		{
			name:   "nil truncate function",
			filter: NewTruncate[int](nil),
			args:   args[int]{nil, []int{1, 2, 3}},
			want:   []int{1, 2, 3},
		}, {
			name:   "truncate by fixed size",
			filter: NewTruncate[int](Fixed(2)),
			args:   args[int]{nil, []int{1, 2, 3}},
			want:   []int{1, 2},
		}, {
			name:   "not truncate by fixed size",
			filter: NewTruncate[int](Fixed(3)),
			args:   args[int]{nil, []int{1, 2, 3}},
			want:   []int{1, 2, 3},
		}, {
			name: "truncate by max range size",
			filter: func() *truncate[int] {
				truncFunc, err := RangeSize(2, 3)
				assert.NoErrorf(t, err, "RangeSize(2, 2)")
				return NewTruncate[int](truncFunc)
			}(),
			args: args[int]{nil, []int{1, 2, 3}},
			want: []int{1, 2},
		}, {
			name: "truncate by min range size",
			filter: func() *truncate[int] {
				truncFunc, err := RangeSize(1, 2)
				assert.NoErrorf(t, err, "RangeSize(1, 2)")
				return NewTruncate[int](truncFunc)
			}(),
			args: args[int]{nil, []int{1, 2, 3}},
			want: []int{1},
		}, {
			name:   "truncate by percentage",
			filter: NewTruncate[int](Percent(0.5)),
			args:   args[int]{nil, []int{1, 2, 3}},
			want:   []int{1},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equalf(t, tt.want, tt.filter.Filter(tt.args.ctx, tt.args.elements), "Filter(%v, %v)", tt.args.ctx, tt.args.elements)
		})
	}
}
