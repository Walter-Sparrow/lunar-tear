package pvp

import (
	"math/rand"
	"slices"
	"testing"
)

func sameGrade(grade int32, ids ...int64) []Candidate {
	out := make([]Candidate, len(ids))
	for i, id := range ids {
		out[i] = Candidate{Id: id, Grade: grade, Rank: 100}
	}

	return out
}

func TestSelectOpponents(t *testing.T) {
	const grade, rank int32 = 5, 100
	const slots = 3

	tests := []struct {
		name       string
		candidates []Candidate
		shown      []int64
		want       []int64
	}{
		{"fewer candidates than slots", sameGrade(grade, 1, 2), nil, []int64{1, 2}},
		{
			"nearest ranks of other grades fill, ties go to the lower id",
			[]Candidate{
				{Id: 1, Grade: grade, Rank: 500},
				{Id: 2, Grade: 4, Rank: 90},
				{Id: 3, Grade: 4, Rank: 130},
				{Id: 4, Grade: 6, Rank: 95},
				{Id: 5, Grade: 6, Rank: 110},
			},
			nil,
			[]int64{1, 2, 4},
		},
		{"other grades are not used while the own grade fills the slots", append(sameGrade(grade, 1, 2, 3), Candidate{Id: 9, Grade: 4, Rank: 100}), nil, []int64{1, 2, 3}},
		{"a refresh avoids shown opponents", sameGrade(grade, 1, 2, 3, 4, 5), []int64{1, 2}, []int64{3, 4, 5}},
		{"shown opponents fill only what the others cannot", sameGrade(grade, 1, 2, 3, 4), []int64{1, 2}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SelectOpponents(grade, rank, tt.candidates, tt.shown, slots, rand.New(rand.NewSource(1)))
			slices.Sort(got)

			if tt.want == nil {
				if len(got) != slots || !slices.Contains(got, 3) || !slices.Contains(got, 4) {
					t.Errorf("SelectOpponents = %v, want 3 and 4 plus one shown", got)
				}
				return
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("SelectOpponents = %v, want %v", got, tt.want)
			}
		})
	}
}
