package service

import "testing"

func TestMatchesRequiredMaterials(t *testing.T) {
	required := map[int32]int32{10: 2, 11: 1}

	tests := []struct {
		name      string
		requested map[int32]int32
		want      bool
	}{
		{"exact", map[int32]int32{10: 2, 11: 1}, true},
		{"missing one", map[int32]int32{10: 2}, false},
		{"extra material", map[int32]int32{10: 2, 11: 1, 12: 1}, false},
		{"wrong count", map[int32]int32{10: 3, 11: 1}, false},
		{"zero extra", map[int32]int32{10: 2, 11: 1, 12: 0}, true},
	}
	for _, tt := range tests {
		if got := matchesRequiredMaterials(tt.requested, required); got != tt.want {
			t.Errorf("%s: got %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestExceedsDailyChallenges(t *testing.T) {
	tests := []struct {
		challenged, requested, limit int32
		want                         bool
	}{
		{0, 1, 1, false},
		{1, 1, 1, true},
		{0, 2, 1, true},
		{5, 5, 0, false},
		{2147483647, 1, 5, true},
	}
	for _, tt := range tests {
		if got := exceedsDailyChallenges(tt.challenged, tt.requested, tt.limit); got != tt.want {
			t.Errorf("exceedsDailyChallenges(%d, %d, %d) = %v, want %v", tt.challenged, tt.requested, tt.limit, got, tt.want)
		}
	}
}
