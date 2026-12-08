package pvp

import (
	"testing"

	"lunar-tear/server/internal/masterdata"
)

func TestSettle(t *testing.T) {
	tests := []struct {
		name                                   string
		attacker, opponent                     int32
		attackerWon                            bool
		wantAttackerChange, wantOpponentChange int32
	}{
		{"even match win", 20000, 20000, true, 204, -204},
		{"even match loss", 20000, 20000, false, -204, 204},
		{"a gap of 287 is no step", 20000, 20287, true, 204, -204},
		{"a gap of -287 is no step", 20000, 19713, true, 204, -204},
		{"a gap of 288 is one step", 20000, 20288, true, 216, -216},
		{"a gap of -288 is minus one step", 20000, 19712, true, 192, -192},
		{"a stronger opponent makes a loss cheaper", 20000, 20288, false, -192, 192},
		{"a lead of 600 lost", 20600, 20000, false, -228, 228},
		{"win clamps at the upper limit", 20000, 40000, true, 276, -276},
		{"loss clamps at the upper limit", 20000, 40000, false, -132, 132},
		{"win clamps at the lower limit", 40000, 20000, true, 12, -12},
		{"loss clamps at the lower limit", 40000, 20000, false, -396, 396},
		{"attacker floor at zero on a loss", 100, 100, false, -100, 204},
		{"defender floor at zero on a win", 100, 100, true, 204, -100},
		{"both at zero on a win", 0, 0, true, 204, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Settle(tt.attacker, tt.opponent, tt.attackerWon)
			want := Settlement{
				AttackerPoints: tt.attacker + tt.wantAttackerChange,
				AttackerChange: tt.wantAttackerChange,
				OpponentPoints: tt.opponent + tt.wantOpponentChange,
				OpponentChange: tt.wantOpponentChange,
			}
			if got != want {
				t.Errorf("Settle = %+v, want %+v", got, want)
			}
		})
	}
}

func TestSeasonStartPoints(t *testing.T) {
	tests := []struct {
		maxDeckPower int32
		want         int32
	}{
		{0, 18000},
		{119999, 18000},
		{120000, 22000},
		{219999, 22000},
		{220000, 29000},
		{319999, 29000},
		{320000, 36000},
	}
	for _, tt := range tests {
		if got := SeasonStartPoints(tt.maxDeckPower); got != tt.want {
			t.Errorf("SeasonStartPoints(%d) = %d, want %d", tt.maxDeckPower, got, tt.want)
		}
	}
}

func TestSettleChangesAreStepMultiplesAndSymmetric(t *testing.T) {
	const own int32 = 50000

	for gap := int32(-3000); gap <= 3000; gap += 7 {
		for _, won := range []bool{true, false} {
			got := Settle(own, own+gap, won)

			if got.AttackerChange%pointsPerStep != 0 {
				t.Fatalf("gap %d won %v: change %d is not a multiple of %d", gap, won, got.AttackerChange, pointsPerStep)
			}
			if got.AttackerChange != -got.OpponentChange {
				t.Fatalf("gap %d won %v: changes %d and %d are not opposite", gap, won, got.AttackerChange, got.OpponentChange)
			}
			if (got.AttackerChange > 0) != won {
				t.Fatalf("gap %d won %v: attacker change %d has the wrong sign", gap, won, got.AttackerChange)
			}
		}
	}
}

func TestGradeFor(t *testing.T) {
	catalog := &masterdata.PvpCatalog{GradesByGroup: map[int32][]masterdata.EntityMPvpGradeGroup{
		2: {
			{PvpGradeGroupId: 2, PvpGradeId: 1, NecessaryPvpPoint: 0},
			{PvpGradeGroupId: 2, PvpGradeId: 2, NecessaryPvpPoint: 1000},
			{PvpGradeGroupId: 2, PvpGradeId: 3, NecessaryPvpPoint: 2000},
		},
	}}

	tests := []struct {
		name   string
		group  int32
		points int32
		want   int32
	}{
		{"zero points", 2, 0, 1},
		{"below second threshold", 2, 999, 1},
		{"at second threshold", 2, 1000, 2},
		{"below top threshold", 2, 1999, 2},
		{"at top threshold", 2, 2000, 3},
		{"above the top", 2, 900000, 3},
		{"unknown group", 8, 5000, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := GradeFor(catalog, tt.group, tt.points)
			if ok != (tt.want != 0) || got.PvpGradeId != tt.want {
				t.Errorf("GradeFor = %d, %v, want %d", got.PvpGradeId, ok, tt.want)
			}
		})
	}
}

func TestNextWinStreak(t *testing.T) {
	const seasonStart int64 = 1000

	tests := []struct {
		name      string
		stored    int32
		updatedAt int64
		won       bool
		want      int32
	}{
		{"win extends the streak", 3, 2000, true, 4},
		{"the streak stops at 999", 999, 2000, true, 999},
		{"loss or retire resets the streak", 3, 2000, false, 0},
		{"update at the season start belongs to this season", 3, seasonStart, true, 4},
		{"first win of a new season starts from zero", 5, seasonStart - 1, true, 1},
		{"first loss of a new season stays zero", 5, seasonStart - 1, false, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NextWinStreak(tt.stored, tt.updatedAt, seasonStart, tt.won); got != tt.want {
				t.Errorf("NextWinStreak = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestDefenseWinRatePermil(t *testing.T) {
	tests := []struct {
		name         string
		wins, losses int32
		want         int32
	}{
		{"no defenses", 0, 0, 0},
		{"only wins", 3, 0, 1000},
		{"truncates", 2, 1, 666},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DefenseWinRatePermil(tt.wins, tt.losses); got != tt.want {
				t.Errorf("DefenseWinRatePermil = %d, want %d", got, tt.want)
			}
		})
	}
}
