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
