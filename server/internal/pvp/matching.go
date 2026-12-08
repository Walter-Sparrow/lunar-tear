package pvp

import (
	"math/rand"
	"sort"
)

const MatchingSlots = 3

type Candidate struct {
	Id    int64
	Grade int32
	Rank  int32
}

func SelectOpponents(grade, rank int32, candidates []Candidate, shownIds []int64, slots int, rng *rand.Rand) []int64 {
	shown := make(map[int64]bool, len(shownIds))
	for _, id := range shownIds {
		shown[id] = true
	}

	var fresh, repeat []Candidate
	for _, candidate := range candidates {
		if shown[candidate.Id] {
			repeat = append(repeat, candidate)
		} else {
			fresh = append(fresh, candidate)
		}
	}

	picked := pickFrom(fresh, grade, rank, slots, rng)
	picked = append(picked, pickFrom(repeat, grade, rank, slots-len(picked), rng)...)

	return picked
}

func pickFrom(pool []Candidate, grade, rank int32, slots int, rng *rand.Rand) []int64 {
	if slots <= 0 {
		return nil
	}

	var sameGrade, otherGrades []Candidate
	for _, candidate := range pool {
		if candidate.Grade == grade {
			sameGrade = append(sameGrade, candidate)
		} else {
			otherGrades = append(otherGrades, candidate)
		}
	}

	sort.Slice(sameGrade, func(i, j int) bool { return sameGrade[i].Id < sameGrade[j].Id })
	picked := make([]int64, 0, slots)
	for _, i := range rng.Perm(len(sameGrade)) {
		if len(picked) == slots {
			return picked
		}
		picked = append(picked, sameGrade[i].Id)
	}

	sort.Slice(otherGrades, func(i, j int) bool {
		distI, distJ := rankDistance(otherGrades[i].Rank, rank), rankDistance(otherGrades[j].Rank, rank)
		if distI != distJ {
			return distI < distJ
		}
		return otherGrades[i].Id < otherGrades[j].Id
	})
	for _, candidate := range otherGrades {
		if len(picked) == slots {
			break
		}
		picked = append(picked, candidate.Id)
	}

	return picked
}

func rankDistance(a, b int32) int32 {
	if a < b {
		return b - a
	}
	return a - b
}
