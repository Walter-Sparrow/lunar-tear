package pvp

import (
	"math"
	"slices"

	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/store"
)

const InitialPoints int32 = 16500

// The official notices give these starting points for
// PvpInitialPointAdditionGroupId 1, the only group that exists; the master data has no table for it.
type seasonStartBracket struct {
	minDeckPower int32
	points       int32
}

var seasonStartBrackets = []seasonStartBracket{
	{320000, 36000},
	{220000, 29000},
	{120000, 22000},
	{0, 18000},
}

// The client reports the best force over every deck of the player, whatever its type (CalculatorDeck.UpdateBestDeckPowerAsync
// takes the highest DataDeck.Power of CreateDataDeckList), and the server keeps the highest report; the stored
// value is stale or a placeholder, so the force is computed here.
func BestDeckPower(user store.UserState, cat OpponentCatalogs) int32 {
	var best int32
	for key := range user.Decks {
		if card, usable := OpponentCardOf(user, key, cat); usable {
			best = max(best, card.DeckPower)
		}
	}

	return best
}

func SeasonStartPoints(maxDeckPower int32) int32 {
	for _, bracket := range seasonStartBrackets {
		if maxDeckPower >= bracket.minDeckPower {
			return bracket.points
		}
	}

	return seasonStartBrackets[len(seasonStartBrackets)-1].points
}

// Footage of the original game with both players' points known shows an even match paying and costing
// 204, every amount a multiple of 12, wins from 48 to 336, a 300-point gap paying 204 and a 1,248-point
// gap paying 252, which puts the step above 300 and at most 312. The floor of 12 is what players recall
// as the smallest change.
const (
	pointsPerStep int32 = 12
	gapPerStep    int32 = 312
	pointsBase    int32 = 204
	minAmount     int32 = 12
)

type Settlement struct {
	AttackerPoints int32
	AttackerChange int32
	OpponentPoints int32
	OpponentChange int32
}

func Settle(attackerPoints, opponentPoints int32, attackerWon bool) Settlement {
	steps := (opponentPoints - attackerPoints) / gapPerStep

	if attackerWon {
		amount := max(pointsBase+pointsPerStep*steps, minAmount)

		return settlement(attackerPoints, amount, opponentPoints, -amount)
	}

	amount := max(pointsBase-pointsPerStep*steps, minAmount)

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

const maxWinStreak int32 = 999

func GradePointRange(catalog *masterdata.PvpCatalog, gradeGroupId int32, points int32) store.PvpPointRange {
	grades := catalog.GradesByGroup[gradeGroupId]
	grade, ok := GradeFor(catalog, gradeGroupId, points)
	if !ok {
		return store.PvpPointRange{Upper: math.MaxInt32}
	}

	next := slices.IndexFunc(grades, func(g masterdata.EntityMPvpGradeGroup) bool { return g.NecessaryPvpPoint > grade.NecessaryPvpPoint })
	if next < 0 {
		return store.PvpPointRange{Lower: grade.NecessaryPvpPoint, Upper: math.MaxInt32}
	}

	return store.PvpPointRange{Lower: grade.NecessaryPvpPoint, Upper: grades[next].NecessaryPvpPoint}
}

func NextWinStreak(storedStreak int32, updatedAtMillis, seasonStartMillis int64, attackerWon bool) int32 {
	if updatedAtMillis < seasonStartMillis {
		storedStreak = 0
	}

	if !attackerWon {
		return 0
	}

	return min(storedStreak+1, maxWinStreak)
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
