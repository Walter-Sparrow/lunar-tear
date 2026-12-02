package campaign

import "testing"

func TestRateBonusApply(t *testing.T) {
	replace := func(permil int32) rateEffect { return rateEffect{replacesBase: true, permil: permil} }
	add := func(permil int32) rateEffect { return rateEffect{permil: permil} }

	tests := []struct {
		name    string
		base    int32
		effects []rateEffect
		want    int32
	}{
		{"no campaign keeps the base", 780, nil, 780},
		{"additional adds to the base", 780, []rateEffect{add(30)}, 810},
		{"replacement sets the rate", 780, []rateEffect{replace(1000)}, 1000},
		{"replacement may lower the rate", 780, []rateEffect{replace(500)}, 500},
		{"additional is capped at 1000", 780, []rateEffect{add(300)}, 1000},
		{"the best campaign wins", 780, []rateEffect{add(30), replace(500), add(100)}, 880},
		{"campaigns do not stack", 600, []rateEffect{add(100), add(100)}, 700},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := (RateBonus{effects: tt.effects}).Apply(tt.base); got != tt.want {
				t.Errorf("Apply(%d) = %d, want %d", tt.base, got, tt.want)
			}
		})
	}
}

func TestDropRateMulSplit(t *testing.T) {
	tests := []struct {
		name          string
		mul           DropRateMul
		base          int32
		wantWhole     int32
		wantRemainder int32
	}{
		{"no campaign", DropRateMul{}, 3, 3, 0},
		{"half of one drop", DropRateMul{ratePermil: 500}, 1, 1, 500},
		{"fifty percent of two drops", DropRateMul{ratePermil: 500}, 2, 3, 0},
		{"fifty percent of three drops", DropRateMul{ratePermil: 500}, 3, 4, 500},
		{"double", DropRateMul{ratePermil: 1000}, 1, 2, 0},
		{"rate and count multiply before one split", DropRateMul{ratePermil: 500, countPermil: 500}, 1, 2, 250},
		{"count alone", DropRateMul{countPermil: 250}, 2, 2, 500},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			whole, remainder := tt.mul.split(tt.base)
			if whole != tt.wantWhole || remainder != tt.wantRemainder {
				t.Errorf("split(%d) = (%d, %d), want (%d, %d)", tt.base, whole, remainder, tt.wantWhole, tt.wantRemainder)
			}
		})
	}
}
