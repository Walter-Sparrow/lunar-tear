package store

import "testing"

func TestGauge(t *testing.T) {
	const recoverySecond int64 = 180
	const maxMillis int32 = 100000

	tests := []struct {
		name       string
		value      int32
		updatedAt  int64
		now        int64
		wantValue  int32
		wantUpdate int64
	}{
		{"recovers over time", 10000, 1000, 1000 + 180*5000, 15000, 1000 + 180*5000},
		{"caps at max", 90000, 0, 180 * 100000, maxMillis, 180 * 100000},
		{"at max is untouched", maxMillis, 5, 1_000_000_000, maxMillis, 5},
		{"above max is untouched", 150000, 5, 1_000_000_000, 150000, 5},
		{"no time elapsed", 10000, 1000, 1000, 10000, 1000},
		{"clock going backwards", 10000, 1000, 500, 10000, 1000},
		{"never written is full", 0, 0, 1_700_000_000_000, maxMillis, 1_700_000_000_000},
	}
	for _, tc := range tests {
		t.Run("settle "+tc.name, func(t *testing.T) {
			value, updatedAt := tc.value, tc.updatedAt
			settleGauge(&value, &updatedAt, maxMillis, recoverySecond, tc.now)
			if value != tc.wantValue || updatedAt != tc.wantUpdate {
				t.Fatalf("got value=%d updatedAt=%d, want value=%d updatedAt=%d", value, updatedAt, tc.wantValue, tc.wantUpdate)
			}
		})
	}

	t.Run("consume settles first then subtracts", func(t *testing.T) {
		value, updatedAt := int32(10000), int64(0)
		consumeGauge(&value, &updatedAt, 5, maxMillis, recoverySecond, 180*5000)
		if value != 10000 || updatedAt != 180*5000 {
			t.Fatalf("got value=%d updatedAt=%d, want value=10000 updatedAt=%d", value, updatedAt, 180*5000)
		}
	})

	t.Run("consume floors at zero", func(t *testing.T) {
		value, updatedAt := int32(3000), int64(100)
		consumeGauge(&value, &updatedAt, 10, maxMillis, recoverySecond, 100)
		if value != 0 || updatedAt != 100 {
			t.Fatalf("got value=%d updatedAt=%d, want value=0 updatedAt=100", value, updatedAt)
		}
	})

	t.Run("recover may exceed max", func(t *testing.T) {
		value, updatedAt := int32(95000), int64(100)
		recoverGauge(&value, &updatedAt, 50000, maxMillis, recoverySecond, 100)
		if value != 145000 || updatedAt != 100 {
			t.Fatalf("got value=%d updatedAt=%d, want value=145000 updatedAt=100", value, updatedAt)
		}
	})

	t.Run("recover settles first", func(t *testing.T) {
		value, updatedAt := int32(10000), int64(0)
		recoverGauge(&value, &updatedAt, 1000, maxMillis, recoverySecond, 180*5000)
		if value != 16000 || updatedAt != 180*5000 {
			t.Fatalf("got value=%d updatedAt=%d, want value=16000 updatedAt=%d", value, updatedAt, 180*5000)
		}
	})
}
