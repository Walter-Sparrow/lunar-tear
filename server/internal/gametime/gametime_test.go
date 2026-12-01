package gametime

import (
	"testing"
	"time"
)

func ms(year int, month time.Month, day, hour, minute, sec, milli int) int64 {
	return time.Date(year, month, day, hour, minute, sec, milli*int(time.Millisecond), time.UTC).UnixMilli()
}

func TestStartOfDayMillisAt(t *testing.T) {
	tests := []struct {
		name string
		in   int64
		want int64
	}{
		{"exactly 08:00", ms(2026, 5, 20, 8, 0, 0, 0), ms(2026, 5, 20, 8, 0, 0, 0)},
		{"1ms before 08:00", ms(2026, 5, 20, 7, 59, 59, 999), ms(2026, 5, 19, 8, 0, 0, 0)},
		{"1ms after 08:00", ms(2026, 5, 20, 8, 0, 0, 1), ms(2026, 5, 20, 8, 0, 0, 0)},
		{"00:00 UTC", ms(2026, 5, 20, 0, 0, 0, 0), ms(2026, 5, 19, 8, 0, 0, 0)},
		{"23:59:59.999 UTC", ms(2026, 5, 20, 23, 59, 59, 999), ms(2026, 5, 20, 8, 0, 0, 0)},
		{"across month and year", ms(2027, 1, 1, 3, 0, 0, 0), ms(2026, 12, 31, 8, 0, 0, 0)},
		{"before epoch", ms(1969, 12, 31, 7, 59, 59, 999), ms(1969, 12, 30, 8, 0, 0, 0)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := StartOfDayMillisAt(tt.in); got != tt.want {
				t.Errorf("StartOfDayMillisAt(%d) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}

func TestWeeklyVersion(t *testing.T) {
	tests := []struct {
		name string
		in   int64
		want int64
	}{
		{"Monday 08:00", ms(2026, 5, 18, 8, 0, 0, 0), ms(2026, 5, 18, 8, 0, 0, 0)},
		{"1ms before Monday 08:00", ms(2026, 5, 18, 7, 59, 59, 999), ms(2026, 5, 11, 8, 0, 0, 0)},
		{"1ms after Monday 08:00", ms(2026, 5, 18, 8, 0, 0, 1), ms(2026, 5, 18, 8, 0, 0, 0)},
		{"Sunday", ms(2026, 5, 24, 12, 0, 0, 0), ms(2026, 5, 18, 8, 0, 0, 0)},
		{"Monday 03:00", ms(2026, 5, 18, 3, 0, 0, 0), ms(2026, 5, 11, 8, 0, 0, 0)},
		{"across year end", ms(2027, 1, 1, 12, 0, 0, 0), ms(2026, 12, 28, 8, 0, 0, 0)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := WeeklyVersion(tt.in); got != tt.want {
				t.Errorf("WeeklyVersion(%d) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}

func TestWeeklyVersionRealSaveValues(t *testing.T) {
	const week = 7 * 24 * 3600 * 1000
	for _, v := range []int64{1630310400000, 1704700800000, 1645430400000} {
		if got := WeeklyVersion(v); got != v {
			t.Errorf("WeeklyVersion(%d) = %d, want %d", v, got, v)
		}
		if got := WeeklyVersion(v + 1); got != v {
			t.Errorf("WeeklyVersion(%d+1) = %d, want %d", v, got, v)
		}
		if got := WeeklyVersion(v - 1); got != v-week {
			t.Errorf("WeeklyVersion(%d-1) = %d, want %d", v, got, v-week)
		}
	}
}
