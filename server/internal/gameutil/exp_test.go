package gameutil

import "testing"

func TestUnitsUntilExp(t *testing.T) {
	tests := []struct {
		name                         string
		missing, unit, count, wanted int32
	}{
		{"nothing missing", 0, 100, 5, 0},
		{"exact fit", 300, 100, 5, 3},
		{"the last unit overshoots", 250, 100, 5, 3},
		{"fewer units than needed", 1000, 100, 4, 4},
		{"doubled unit exp halves the count", 400, 200, 5, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := UnitsUntilExp(tt.missing, tt.unit, tt.count); got != tt.wanted {
				t.Errorf("UnitsUntilExp(%d, %d, %d) = %d, want %d", tt.missing, tt.unit, tt.count, got, tt.wanted)
			}
		})
	}
}

func TestApplyExpWithMaxLevel(t *testing.T) {
	thresholds := []int32{0, 0, 100, 300, 600}

	tests := []struct {
		name               string
		exp, maxLevel      int32
		wantLevel, wantExp int32
	}{
		{"below the cap", 150, 3, 2, 150},
		{"overshoot inside the max level", 450, 3, 3, 300},
		{"above the next level", 700, 3, 3, 300},
		{"no per-instance cap", 450, 0, 3, 450},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			level, exp := ApplyExpWithMaxLevel(tt.exp, thresholds, tt.maxLevel)
			if level != tt.wantLevel || exp != tt.wantExp {
				t.Errorf("ApplyExpWithMaxLevel(%d, %d) = (%d, %d), want (%d, %d)", tt.exp, tt.maxLevel, level, exp, tt.wantLevel, tt.wantExp)
			}
		})
	}
}
