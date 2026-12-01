package pvp

import (
	"lunar-tear/server/internal/masterdata"
)

const InitialPoints int32 = 16500

// Footage of the original game shows 144 points for a win at equal points and 48 as
// the smallest win. The step of 12 per 144 points of gap and the largest amount (240)
// are fitted to five known results and may need retuning.
const (
	pointsPerStep    int32 = 12
	parityMultiplier int32 = 12
	gapPerStep       int32 = 144
	gapLimit         int32 = 1152
)

type Settlement struct {
	AttackerPoints int32
	AttackerChange int32
	OpponentPoints int32
	OpponentChange int32
}

func Settle(attackerPoints, opponentPoints int32, attackerWon bool) Settlement {
	gap := min(max(opponentPoints-attackerPoints, -gapLimit), gapLimit)
	steps := gap / gapPerStep

	if attackerWon {
		amount := pointsPerStep * (parityMultiplier + steps)

		return settlement(attackerPoints, amount, opponentPoints, -amount)
	}

	amount := pointsPerStep * (parityMultiplier - steps)

	return settlement(attackerPoints, -amount, opponentPoints, amount)
}

func settlement(attackerPoints, attackerChange, opponentPoints, opponentChange int32) Settlement {
	attackerChange = max(attackerChange, -attackerPoints)
	opponentChange = max(opponentChange, -opponentPoints)

	return Settlement{
		AttackerPoints: attackerPoints + attackerChange,
		AttackerChange: attackerChange,
		OpponentPoints: opponentPoints + opponentChange,
		OpponentChange: opponentChange,
	}
}

func GradeFor(catalog *masterdata.PvpCatalog, gradeGroupId int32, points int32) (masterdata.EntityMPvpGradeGroup, bool) {
	var found masterdata.EntityMPvpGradeGroup
	ok := false

	for _, grade := range catalog.GradesByGroup[gradeGroupId] {
		if grade.NecessaryPvpPoint > points {
			break
		}
		found = grade
		ok = true
	}

	return found, ok
}

func NextWinStreak(storedStreak int32, updatedAtMillis, seasonStartMillis int64, attackerWon bool) int32 {
	if updatedAtMillis < seasonStartMillis {
		storedStreak = 0
	}

	if !attackerWon {
		return 0
	}

	return storedStreak + 1
}

const permilScale int32 = 1000

func AttackPoints(totalPoints, defensePointsGained int32) int32 {
	return totalPoints - defensePointsGained
}

func DefenseWinRatePermil(defenseWins, defenseLosses int32) int32 {
	total := defenseWins + defenseLosses
	if total == 0 {
		return 0
	}

	return defenseWins * permilScale / total
}
