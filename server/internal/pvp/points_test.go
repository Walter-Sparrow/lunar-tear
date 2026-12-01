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
		{"win at the initial points", InitialPoints, InitialPoints, true, 144, -144},
		{"win against a weaker opponent one step down", 16644, 16500, true, 132, -132},
		{"win at the gap of one step up", 16500, 16644, true, 156, -156},
		{"truncation toward zero for a small positive gap", 20000, 20143, true, 144, -144},
		{"truncation toward zero for a small negative gap", 20143, 20000, true, 144, -144},
		{"win at the lower clamp", 21216, 20064, true, 48, -48},
		{"win far beyond the lower clamp", 21216, 5000, true, 48, -48},
		{"win at the upper clamp", 20000, 21152, true, 240, -240},
		{"win far beyond the upper clamp", 20000, 40000, true, 240, -240},
		{"win with a gap of 576 to 719 above", 53232, 53808, true, 192, -192},
		{"win with a gap of 719 above", 53232, 53951, true, 192, -192},
		{"win with a gap of 720 above", 53232, 53952, true, 204, -204},
		{"loss at parity", 20000, 20000, false, -144, 144},
		{"loss against a much weaker opponent", 21216, 20064, false, -240, 240},
		{"loss against a much stronger opponent", 20000, 21152, false, -48, 48},
		{"attacker floor at zero on a loss", 100, 100, false, -100, 144},
		{"defender floor at zero on a win", 100, 100, true, 144, -100},
		{"both at zero on a win", 0, 0, true, 144, 0},
		{"attacker at zero cannot lose more", 0, 5000, false, 0, 48},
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
