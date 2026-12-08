package bighunt

const (
	damagePerBaseScore int64 = 100
	fullSurvivalPermil int32 = 2000
	faintPenaltyPermil int32 = 500
)

type comboStep struct {
	minCombo int32
	permil   int32
}

var comboSteps = []comboStep{
	{46, 1800},
	{41, 1600},
	{36, 1400},
	{31, 1200},
	{26, 1000},
	{21, 800},
	{16, 600},
	{11, 400},
	{6, 200},
}

func BaseScore(totalDamage int64) int64 {
	return totalDamage / damagePerBaseScore
}

func SurvivalBonusPermil(faintedCount int) int32 {
	return max(fullSurvivalPermil-faintPenaltyPermil*int32(faintedCount), 0)
}

func MaxComboBonusPermil(maxCombo int32) int32 {
	for _, step := range comboSteps {
		if maxCombo >= step.minCombo {
			return step.permil
		}
	}

	return 0
}

func UserScore(baseScore int64, difficultyPermil, survivalPermil, comboPermil int32) int64 {
	return baseScore * int64(1000+difficultyPermil+survivalPermil+comboPermil) / 1000
}
