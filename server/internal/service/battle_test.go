package service

import (
	"testing"

	pb "lunar-tear/server/gen/proto"
)

func TestQuestBattleWaveMinHpPercent(t *testing.T) {
	cases := []struct {
		name      string
		costumes  []*pb.CostumeBattleInfo
		wantMinHp int32
	}{
		{"no entries", nil, 100},
		{"all full", []*pb.CostumeBattleInfo{{MaxHp: 1000, RemainingHp: 1000, IsAlive: true}}, 100},
		{"lowest member counts", []*pb.CostumeBattleInfo{
			{MaxHp: 1000, RemainingHp: 900, IsAlive: true},
			{MaxHp: 1000, RemainingHp: 805, IsAlive: true},
		}, 80},
		{"dead member is zero", []*pb.CostumeBattleInfo{
			{MaxHp: 1000, RemainingHp: 1000, IsAlive: true},
			{MaxHp: 1000, RemainingHp: 0, IsAlive: false},
		}, 0},
		{"entry without max hp is ignored", []*pb.CostumeBattleInfo{{MaxHp: 0, RemainingHp: 0, IsAlive: true}}, 100},
		{"remaining above max is capped", []*pb.CostumeBattleInfo{{MaxHp: 1000, RemainingHp: 1500, IsAlive: true}}, 100},
	}

	for _, c := range cases {
		wave := questBattleWave(&pb.BattleDetail{CostumeBattleInfo: c.costumes, CharacterDeathCount: 2, ComboCount: 9})

		if wave.MinHpPercent != c.wantMinHp {
			t.Errorf("%s: min hp = %d, want %d", c.name, wave.MinHpPercent, c.wantMinHp)
		}
		if wave.CharacterDeathCount != 2 || wave.MaxComboCount != 9 {
			t.Errorf("%s: counters not carried over: %+v", c.name, wave)
		}
	}
}
