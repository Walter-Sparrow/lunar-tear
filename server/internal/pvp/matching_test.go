package pvp

import (
	"math/rand"
	"reflect"
	"slices"
	"testing"
)

const testSlots = 3

func sameGrade(grade int32, userIds ...int64) []Candidate {
	out := make([]Candidate, len(userIds))
	for i, userId := range userIds {
		out[i] = Candidate{UserId: userId, Grade: grade, Rank: 100}
	}

	return out
}

func TestSelectOpponentsFixedOutcomes(t *testing.T) {
	const grade, rank int32 = 5, 100

	tests := []struct {
		name       string
		candidates []Candidate
		shown      []int64
		want       []int64
	}{
		{"no candidates", nil, nil, nil},
		{"one candidate", sameGrade(grade, 1), nil, []int64{1}},
		{"two candidates", sameGrade(grade, 1, 2), nil, []int64{1, 2}},
		{"exactly as many as slots", sameGrade(grade, 1, 2, 3), nil, []int64{1, 2, 3}},
		{
			"nearest ranks from other grades fill, ties go to the lower user id",
			[]Candidate{
				{UserId: 1, Grade: grade, Rank: 500},
				{UserId: 2, Grade: 4, Rank: 90},
				{UserId: 3, Grade: 4, Rank: 130},
				{UserId: 4, Grade: 6, Rank: 95},
				{UserId: 5, Grade: 6, Rank: 110},
			},
			nil,
			[]int64{1, 2, 4},
		},
		{
			"other grades fill only a short own grade",
			append(sameGrade(grade, 1, 2, 3), Candidate{UserId: 9, Grade: 4, Rank: 100}),
			nil,
			[]int64{1, 2, 3},
		},
		{"refresh avoids shown opponents when the pool allows", sameGrade(grade, 1, 2, 3, 4, 5), []int64{1, 2}, []int64{3, 4, 5}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SelectOpponents(grade, rank, tt.candidates, tt.shown, testSlots, rand.New(rand.NewSource(1)))
			slices.Sort(got)
			if !slices.Equal(got, tt.want) && !(len(got) == 0 && len(tt.want) == 0) {
				t.Errorf("SelectOpponents = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSelectOpponentsRandomChoices(t *testing.T) {
	const grade int32 = 5

	t.Run("many candidates yield distinct own grade picks", func(t *testing.T) {
		candidates := append(sameGrade(grade, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10), sameGrade(4, 11, 12)...)

		for seed := int64(0); seed < 20; seed++ {
			got := SelectOpponents(grade, 100, candidates, nil, testSlots, rand.New(rand.NewSource(seed)))

			seen := map[int64]bool{}
			for _, userId := range got {
				if userId < 1 || userId > 10 || seen[userId] {
					t.Fatalf("seed %d: SelectOpponents = %v, want distinct own grade users", seed, got)
				}
				seen[userId] = true
			}
			if len(got) != testSlots {
				t.Fatalf("seed %d: got %d picks, want %d", seed, len(got), testSlots)
			}
		}
	})

	t.Run("shown opponents only fill what unshown ones cannot", func(t *testing.T) {
		for seed := int64(0); seed < 20; seed++ {
			got := SelectOpponents(grade, 100, sameGrade(grade, 1, 2, 3, 4), []int64{1, 2}, testSlots, rand.New(rand.NewSource(seed)))

			if len(got) != testSlots || !slices.Contains(got, 3) || !slices.Contains(got, 4) {
				t.Fatalf("seed %d: SelectOpponents = %v, want 3 and 4 plus one shown", seed, got)
			}
		}
	})

	t.Run("unshown other grades beat shown own grade", func(t *testing.T) {
		candidates := append(sameGrade(grade, 1, 2, 3), Candidate{UserId: 4, Grade: 4, Rank: 100}, Candidate{UserId: 5, Grade: 4, Rank: 100})

		for seed := int64(0); seed < 20; seed++ {
			got := SelectOpponents(grade, 100, candidates, []int64{1, 2, 3}, testSlots, rand.New(rand.NewSource(seed)))

			if len(got) != testSlots || !slices.Contains(got, 4) || !slices.Contains(got, 5) {
				t.Fatalf("seed %d: SelectOpponents = %v, want 4 and 5 plus one shown", seed, got)
			}
		}
	})

	t.Run("same seed gives the same picks regardless of input order", func(t *testing.T) {
		candidates := sameGrade(grade, 1, 2, 3, 4, 5, 6, 7, 8)
		reversed := slices.Clone(candidates)
		slices.Reverse(reversed)

		first := SelectOpponents(grade, 100, candidates, nil, testSlots, rand.New(rand.NewSource(42)))
		second := SelectOpponents(grade, 100, reversed, nil, testSlots, rand.New(rand.NewSource(42)))

		if !reflect.DeepEqual(first, second) {
			t.Errorf("picks differ: %v vs %v", first, second)
		}
	})
}
