package bighunt

import "testing"

func TestUserScore(t *testing.T) {
	tests := []struct {
		name                               string
		damage                             int64
		difficulty, faintedCount, maxCombo int32
		wantBase, wantScore                int64
	}{
		{"no one fainted", 1694564239, 26000, 0, 16, 16945642, 501591003},
		{"two fainted", 57790540, 7000, 2, 21, 577905, 5663469},
		{"three fainted", 57743390, 7000, 3, 21, 577433, 5370126},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			base := BaseScore(tt.damage)
			survival := SurvivalBonusPermil(int(tt.faintedCount))
			combo := MaxComboBonusPermil(tt.maxCombo)

			if base != tt.wantBase {
				t.Errorf("BaseScore = %d, want %d", base, tt.wantBase)
			}
			if got := UserScore(base, tt.difficulty, survival, combo); got != tt.wantScore {
				t.Errorf("UserScore = %d, want %d", got, tt.wantScore)
			}
		})
	}
}

func TestSurvivalBonusPermil(t *testing.T) {
	tests := []struct {
		faintedCount int
		want         int32
	}{
		{0, 2000},
		{1, 1500},
		{3, 500},
		{4, 0},
		{9, 0},
	}

	for _, tt := range tests {
		if got := SurvivalBonusPermil(tt.faintedCount); got != tt.want {
			t.Errorf("SurvivalBonusPermil(%d) = %d, want %d", tt.faintedCount, got, tt.want)
		}
	}
}

func TestMaxComboBonusPermil(t *testing.T) {
	tests := []struct {
		maxCombo int32
		want     int32
	}{
		{0, 0},
		{5, 0},
		{6, 200},
		{10, 200},
		{11, 400},
		{40, 1400},
		{41, 1600},
		{45, 1600},
		{46, 1800},
		{500, 1800},
	}

	for _, tt := range tests {
		if got := MaxComboBonusPermil(tt.maxCombo); got != tt.want {
			t.Errorf("MaxComboBonusPermil(%d) = %d, want %d", tt.maxCombo, got, tt.want)
		}
	}
}
