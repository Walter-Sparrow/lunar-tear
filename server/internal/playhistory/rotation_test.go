package playhistory

import (
	"slices"
	"testing"

	"lunar-tear/server/internal/model"
)

func TestSelect(t *testing.T) {
	tests := []struct {
		name          string
		weeklyVersion int64
		want          []model.PlayHistoryType
	}{
		{
			"week zero shows the first members",
			0,
			[]model.PlayHistoryType{4, 6, 14, 15, 19, 20, 13, 18},
		},
		{
			"week one advances every group",
			weekMillis,
			[]model.PlayHistoryType{3, 11, 16, 17, 21, 22, 5, 18},
		},
		{
			"a three member group reaches its last member",
			2 * weekMillis,
			[]model.PlayHistoryType{1, 6, 14, 15, 23, 24, 7, 18},
		},
		{
			"a ten member group wraps after five weeks",
			5 * weekMillis,
			[]model.PlayHistoryType{3, 11, 16, 17, 19, 20, 7, 18},
		},
		{
			"a mid week version stays in its week",
			weekMillis + 3600,
			[]model.PlayHistoryType{3, 11, 16, 17, 21, 22, 5, 18},
		},
	}

	for _, tt := range tests {
		if got := Select(tt.weeklyVersion); !slices.Equal(got, tt.want) {
			t.Errorf("%s: Select(%d) = %v, want %v", tt.name, tt.weeklyVersion, got, tt.want)
		}
	}
}
