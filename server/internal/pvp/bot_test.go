package pvp

import (
	"math/rand"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestDrawRarityFollowsTheStrength(t *testing.T) {
	byRarity := map[int32][]int{10: {1}, 40: {1}, 99: nil}

	count := func(percent int64) map[int32]int {
		rng := rand.New(rand.NewSource(1))
		counts := map[int32]int{}
		for range 1000 {
			rarity, ok := drawRarity(byRarity, botTier{percent: percent}, rng)
			if !ok || rarity == 99 {
				t.Fatalf("drew rarity %d, %v from the non-empty rarities", rarity, ok)
			}
			counts[rarity]++
		}

		return counts
	}

	weak, strong := count(botMinPercent), count(botMaxPercent)
	if strong[40] <= weak[40] || strong[10] >= weak[10] {
		t.Errorf("the rarity mix does not shift upward with strength: weak %v, strong %v", weak, strong)
	}
	if _, ok := drawRarity(map[int32][]int{}, botTier{percent: 50}, rand.New(rand.NewSource(1))); ok {
		t.Error("drew a rarity from an empty pool")
	}
}

func TestLadderPoints(t *testing.T) {
	for _, anchor := range ladderAnchors {
		if got := curvePoints(anchor.position); got != anchor.points {
			t.Errorf("curvePoints(%d) = %d, want %d", anchor.position, got, anchor.points)
		}
	}

	points := ladderPoints(LadderSize, rand.New(rand.NewSource(1)))
	for position, want := range map[int]int32{951: 36000, 2000: 36000, 2001: 29000, 2800: 29000, 2801: 22000, 3500: 22000, 3501: 18000, 4000: 18000} {
		if got := points[position-1]; got != want {
			t.Errorf("position %d: points %d, want %d", position, got, want)
		}
	}

	for i := 0; i < int(ladderCurveLimit); i++ {
		curve := curvePoints(int32(i + 1))
		if points[i]%ladderCurveStep != 0 || points[i] > curve || points[i] < curve-ladderCurveStep*ladderJitterMax || (i > 0 && points[i] > points[i-1]) {
			t.Fatalf("position %d: points %d outside the jittered, ordered curve %d", i+1, points[i], curve)
		}
	}
}

func TestLadderForceRangesMatchTheBlockStartPoints(t *testing.T) {
	for position := ladderCurveLimit + 1; position <= LadderSize; position++ {
		low, high := ladderForceRange(position)
		if SeasonStartPoints(low) != blockPoints(position) || SeasonStartPoints(high-1) != blockPoints(position) {
			t.Fatalf("position %d: forces %d to %d do not start at %d", position, low, high, blockPoints(position))
		}
	}
}

func TestStrengthCalibrationInterpolates(t *testing.T) {
	calibration := strengthCalibration{percents: []int64{1, 51, 100}, forces: []int32{1000, 51000, 100000}}

	for force, want := range map[int32]int64{500: 1, 26000: 26, 100000: 100, 200000: 100} {
		if got := calibration.percentFor(force); got != want {
			t.Errorf("percentFor(%d) = %d, want %d", force, got, want)
		}
	}
}

func TestLadderNamesAreUniqueAndFitTheLimit(t *testing.T) {
	const maxLength = 10

	names := ladderNames(LadderSize, maxLength, rand.New(rand.NewSource(1)))
	if len(names) != LadderSize {
		t.Fatalf("got %d names, want %d", len(names), LadderSize)
	}

	seen := map[string]bool{}
	for _, name := range names {
		if length := utf8.RuneCountInString(name); length < 1 || length > maxLength || seen[strings.ToLower(name)] {
			t.Errorf("name %q is too long, empty or repeated", name)
		}
		seen[strings.ToLower(name)] = true
	}
}
