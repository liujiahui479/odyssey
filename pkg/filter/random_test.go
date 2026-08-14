package filter

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_randomFilter_Filter(t *testing.T) {
	type fields struct {
		rate float64
	}
	type args struct {
		ctx      context.Context
		elements []int
	}
	tests := []struct {
		name   string
		fields fields
		args   args
		want   []int
	}{
		{
			name:   "100%",
			fields: fields{rate: 1},
			args:   args{elements: []int{1, 2, 3}},
			want:   []int{},
		}, {
			name:   "0%",
			fields: fields{rate: 0},
			args:   args{elements: []int{1, 2, 3}},
			want:   []int{1, 2, 3},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := NewRandom[int](tt.fields.rate)
			assert.Equalf(t, tt.want, f.Filter(tt.args.ctx, tt.args.elements), "Filter(%v, %v)", tt.args.ctx, tt.args.elements)
		})
	}
}
