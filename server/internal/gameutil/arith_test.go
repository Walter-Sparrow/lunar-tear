package gameutil

import (
	"math"
	"testing"
)

func TestMulInt32(t *testing.T) {
	tests := []struct {
		a, b int32
		want int32
		ok   bool
	}{
		{300, 10, 3000, true},
		{math.MaxInt32, 1, math.MaxInt32, true},
		{math.MaxInt32, 2, 0, false},
		{math.MinInt32, 1, math.MinInt32, true},
		{math.MinInt32, -1, 0, false},
	}
	for _, tt := range tests {
		got, ok := MulInt32(tt.a, tt.b)
		if got != tt.want || ok != tt.ok {
			t.Errorf("MulInt32(%d, %d) = (%d, %v), want (%d, %v)", tt.a, tt.b, got, ok, tt.want, tt.ok)
		}
	}
}
