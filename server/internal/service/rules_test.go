package service

import (
	"testing"

	"lunar-tear/server/internal/gametime"
)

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

func TestAttemptsToday(t *testing.T) {
	now := gametime.NowMillis()
	today := gametime.StartOfDayMillisAt(now)
	tests := []struct {
		name   string
		count  int32
		latest int64
		want   int32
	}{
		{"never played", 0, 0, 0},
		{"played today", 2, today, 2},
		{"played before today's reset", 3, today - 1, 0},
	}
	for _, tt := range tests {
		if got := attemptsToday(tt.count, tt.latest, now); got != tt.want {
			t.Errorf("%s: got %d, want %d", tt.name, got, tt.want)
		}
	}
}

func TestFinishPaysDailyReward(t *testing.T) {
	tests := []struct {
		name                string
		attemptsBefore      int32
		isRetired, isDryRun bool
		want                bool
	}{
		{"first completed battle", 0, false, false, true},
		{"second battle", 1, false, false, false},
		{"retired", 0, true, false, false},
		{"mock battle", 0, false, true, false},
	}
	for _, tt := range tests {
		if got := finishPaysDailyReward(tt.attemptsBefore, tt.isRetired, tt.isDryRun); got != tt.want {
			t.Errorf("%s: got %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestBigHuntWeeklyScore(t *testing.T) {
	if got := bigHuntWeeklyScore(0, 900); got != 900 {
		t.Errorf("fresh week: got %d, want 900", got)
	}
	if got := bigHuntWeeklyScore(1200, 900); got != 1200 {
		t.Errorf("row above season best: got %d, want 1200", got)
	}
}
