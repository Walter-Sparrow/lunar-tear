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
		{"a gap of 300 pays no step", 20000, 20300, true, 204, -204},
		{"a gap just below one step", 20000, 20311, true, 204, -204},
		{"a gap of one step", 20000, 20312, true, 216, -216},
		{"a gap of 1,248 pays four steps", 20000, 21248, true, 252, -252},
		{"a negative gap truncates toward zero", 20000, 19689, true, 204, -204},
		{"a negative step", 20000, 19688, true, 192, -192},
		{"a loss against a stronger opponent is cheaper", 20000, 20312, false, -192, 192},
		{"a loss against a weaker opponent costs more", 20600, 20000, false, -216, 216},
		{"a win far above the old cap", 20000, 23432, true, 336, -336},
		{"a win has a floor of 12", 40000, 20000, true, 12, -12},
		{"a loss has a floor of 12", 20000, 40000, false, -12, 12},
		{"nobody goes below zero", 100, 100, false, -100, 204},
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
	for force, want := range map[int32]int32{0: 18000, 119999: 18000, 120000: 22000, 219999: 22000, 220000: 29000, 319999: 29000, 320000: 36000} {
		if got := SeasonStartPoints(force); got != want {
			t.Errorf("SeasonStartPoints(%d) = %d, want %d", force, got, want)
		}
	}
}

func TestGradeFor(t *testing.T) {
	catalog := &masterdata.PvpCatalog{GradesByGroup: map[int32][]masterdata.EntityMPvpGradeGroup{
		2: {
			{PvpGradeId: 1, NecessaryPvpPoint: 0},
			{PvpGradeId: 2, NecessaryPvpPoint: 1000},
			{PvpGradeId: 3, NecessaryPvpPoint: 2000},
		},
	}}

	for _, tt := range []struct {
		group, points, want int32
	}{{2, 999, 1}, {2, 1000, 2}, {2, 900000, 3}, {8, 5000, 0}} {
		got, ok := GradeFor(catalog, tt.group, tt.points)
		if ok != (tt.want != 0) || got.PvpGradeId != tt.want {
			t.Errorf("GradeFor(%d, %d) = %d, %v, want %d", tt.group, tt.points, got.PvpGradeId, ok, tt.want)
		}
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
		{"loss resets the streak", 3, 2000, false, 0},
		{"a streak from the previous season starts over", 5, seasonStart - 1, true, 1},
	}
	for _, tt := range tests {
		if got := NextWinStreak(tt.stored, tt.updatedAt, seasonStart, tt.won); got != tt.want {
			t.Errorf("%s: NextWinStreak = %d, want %d", tt.name, got, tt.want)
		}
	}
}
