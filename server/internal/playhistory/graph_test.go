package playhistory

import (
	"slices"
	"testing"

	"lunar-tear/server/internal/gametime"
	"lunar-tear/server/internal/model"
)

func TestGraph(t *testing.T) {
	now := int64(1_800_000_000_000)
	today := gametime.StartOfDayMillisAt(now)
	oldest := today - 6*dayMillis

	tests := []struct {
		name     string
		activity map[ActivityKey]int64
		want     []int32
	}{
		{"no activity stays at the center", nil, []int32{0, 0, 0, 0, 0, 0}},
		{
			"a lone category reaches the outer ring",
			map[ActivityKey]int64{{model.PlayHistoryCategoryMania, today}: 3},
			[]int32{0, 0, 800, 0, 0, 0},
		},
		{
			"levels scale against the busiest category",
			map[ActivityKey]int64{
				{model.PlayHistoryCategoryGreed, today}:  10,
				{model.PlayHistoryCategoryVice, today}:   6,
				{model.PlayHistoryCategoryMania, today}:  1,
				{model.PlayHistoryCategoryZeal, today}:   5,
				{model.PlayHistoryCategoryWisdom, today}: 4,
			},
			[]int32{800, 400, 0, 400, 0, 200},
		},
		{
			"days sum inside the window and drop outside it",
			map[ActivityKey]int64{
				{model.PlayHistoryCategoryWill, oldest}:              2,
				{model.PlayHistoryCategoryWill, today}:               2,
				{model.PlayHistoryCategoryGreed, oldest - dayMillis}: 50,
				{model.PlayHistoryCategoryWisdom, today}:             4,
			},
			[]int32{0, 0, 0, 0, 800, 800},
		},
	}

	for _, tt := range tests {
		var got []int32
		for _, point := range Graph(tt.activity, now) {
			got = append(got, point.Permil)
		}
		if !slices.Equal(got, tt.want) {
			t.Errorf("%s: Graph = %v, want %v", tt.name, got, tt.want)
		}
	}
}
