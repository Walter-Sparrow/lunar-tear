package gameutil

import "math"

func MulInt32(a, b int32) (int32, bool) {
	product := int64(a) * int64(b)
	if product > math.MaxInt32 || product < math.MinInt32 {
		return 0, false
	}

	return int32(product), true
}
