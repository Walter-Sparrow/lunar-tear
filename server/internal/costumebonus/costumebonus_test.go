package costumebonus

import (
	"reflect"
	"testing"

	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
)

func levelBonusCatalog() *masterdata.CostumeBonusCatalog {
	return &masterdata.CostumeBonusCatalog{
		Costumes: map[int32]masterdata.EntityMCostume{
			1: {CostumeId: 1, CharacterId: 100, CostumeLevelBonusId: 10},
			2: {CostumeId: 2, CharacterId: 100, CostumeLevelBonusId: 11},
			3: {CostumeId: 3, CharacterId: 200, CostumeLevelBonusId: 10},
		},
		LevelBonuses: map[int32][]masterdata.EntityMCostumeLevelBonus{
			10: {
				{CostumeLevelBonusId: 10, Level: 5, CostumeLevelBonusType: int32(model.CostumeLevelBonusTypeAgilityAdd), EffectValue: 1},
				{CostumeLevelBonusId: 10, Level: 5, CostumeLevelBonusType: int32(model.CostumeLevelBonusTypeAgilityMultiply), EffectValue: 2},
				{CostumeLevelBonusId: 10, Level: 10, CostumeLevelBonusType: int32(model.CostumeLevelBonusTypeAttackAdd), EffectValue: 3},
				{CostumeLevelBonusId: 10, Level: 10, CostumeLevelBonusType: int32(model.CostumeLevelBonusTypeAttackMultiply), EffectValue: 4},
				{CostumeLevelBonusId: 10, Level: 15, CostumeLevelBonusType: int32(model.CostumeLevelBonusTypeCriticalAttackAdd), EffectValue: 5},
				{CostumeLevelBonusId: 10, Level: 15, CostumeLevelBonusType: int32(model.CostumeLevelBonusTypeCriticalRatioAdd), EffectValue: 6},
				{CostumeLevelBonusId: 10, Level: 20, CostumeLevelBonusType: int32(model.CostumeLevelBonusTypeHpAdd), EffectValue: 7},
				{CostumeLevelBonusId: 10, Level: 20, CostumeLevelBonusType: int32(model.CostumeLevelBonusTypeHpMultiply), EffectValue: 8},
				{CostumeLevelBonusId: 10, Level: 25, CostumeLevelBonusType: int32(model.CostumeLevelBonusTypeVitalityAdd), EffectValue: 9},
				{CostumeLevelBonusId: 10, Level: 25, CostumeLevelBonusType: int32(model.CostumeLevelBonusTypeVitalityMultiply), EffectValue: 10},
				{CostumeLevelBonusId: 10, Level: 25, CostumeLevelBonusType: 99, EffectValue: 1000},
			},
			11: {
				{CostumeLevelBonusId: 11, Level: 5, CostumeLevelBonusType: int32(model.CostumeLevelBonusTypeAttackAdd), EffectValue: 100},
			},
		},
	}
}

func TestLevelBonusesAllTypesMapToStatAndCalculation(t *testing.T) {
	costumes := map[string]store.CostumeState{
		"a": {CostumeId: 1, Level: 25, LatestVersion: 4},
	}

	got := LevelBonusesByCharacter(levelBonusCatalog(), costumes)

	want := map[int32]Bonus{
		100: {
			Add:           Stats{Agility: 1, Attack: 3, CriticalAttack: 5, CriticalRatio: 6, Hp: 7, Vitality: 9},
			Multiply:      Stats{Agility: 2, Attack: 4, Hp: 8, Vitality: 10},
			LatestVersion: 4,
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestLevelBonusesThresholdIsInclusive(t *testing.T) {
	costumes := map[string]store.CostumeState{
		"a": {CostumeId: 1, Level: 10},
	}

	got := LevelBonusesByCharacter(levelBonusCatalog(), costumes)[100]

	want := Bonus{
		Add:      Stats{Agility: 1, Attack: 3},
		Multiply: Stats{Agility: 2, Attack: 4},
	}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestLevelBonusesSumCostumesOfOneCharacterAndTakeMaxVersion(t *testing.T) {
	costumes := map[string]store.CostumeState{
		"a": {CostumeId: 1, Level: 5, LatestVersion: 3},
		"b": {CostumeId: 2, Level: 5, LatestVersion: 9},
		"c": {CostumeId: 3, Level: 5, LatestVersion: 20},
	}

	got := LevelBonusesByCharacter(levelBonusCatalog(), costumes)

	if len(got) != 2 {
		t.Fatalf("got %d characters, want 2", len(got))
	}
	if want := (Bonus{Add: Stats{Agility: 1, Attack: 100}, Multiply: Stats{Agility: 2}, LatestVersion: 9}); got[100] != want {
		t.Fatalf("character 100: got %+v, want %+v", got[100], want)
	}
	if want := (Bonus{Add: Stats{Agility: 1}, Multiply: Stats{Agility: 2}, LatestVersion: 20}); got[200] != want {
		t.Fatalf("character 200: got %+v, want %+v", got[200], want)
	}
}

func TestLevelBonusesCostumeBelowFirstThresholdStillYieldsZeroBonus(t *testing.T) {
	costumes := map[string]store.CostumeState{
		"a": {CostumeId: 1, Level: 1, LatestVersion: 2},
	}

	got := LevelBonusesByCharacter(levelBonusCatalog(), costumes)

	want := map[int32]Bonus{100: {LatestVersion: 2}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestLevelBonusesSkipCostumeMissingFromMasterData(t *testing.T) {
	costumes := map[string]store.CostumeState{
		"a": {CostumeId: 999, Level: 50},
	}

	if got := LevelBonusesByCharacter(levelBonusCatalog(), costumes); len(got) != 0 {
		t.Fatalf("got %+v, want none", got)
	}
}

func TestReleasedLevels(t *testing.T) {
	costumes := map[string]store.CostumeState{
		"a": {CostumeId: 1, Level: 14, LatestVersion: 5},
		"b": {CostumeId: 2, Level: 3, LatestVersion: 6},
		"c": {CostumeId: 3, Level: 5, LatestVersion: 7},
	}

	got := ReleasedLevelsByCostumeId(levelBonusCatalog(), costumes)

	want := map[int32]ReleasedLevel{
		1: {Level: 10, LatestVersion: 5},
		2: {Level: 0, LatestVersion: 6},
		3: {Level: 5, LatestVersion: 7},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestReleasedLevelsDuplicateCostumeIdUsesHigherLevel(t *testing.T) {
	costumes := map[string]store.CostumeState{
		"a": {CostumeId: 1, Level: 5, LatestVersion: 50},
		"b": {CostumeId: 1, Level: 20, LatestVersion: 8},
	}

	got := ReleasedLevelsByCostumeId(levelBonusCatalog(), costumes)

	want := map[int32]ReleasedLevel{1: {Level: 20, LatestVersion: 8}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func lotteryCatalog() *masterdata.CostumeBonusCatalog {
	return &masterdata.CostumeBonusCatalog{
		LotteryEffects: map[masterdata.CostumeLotterySlotKey]masterdata.EntityMCostumeLotteryEffect{
			{CostumeId: 45001, SlotNumber: 1}: {CostumeId: 45001, SlotNumber: 1, CostumeLotteryEffectOddsGroupId: 1002},
			{CostumeId: 45001, SlotNumber: 2}: {CostumeId: 45001, SlotNumber: 2, CostumeLotteryEffectOddsGroupId: 1003},
			{CostumeId: 45001, SlotNumber: 3}: {CostumeId: 45001, SlotNumber: 3, CostumeLotteryEffectOddsGroupId: 1004},
		},
		LotteryOdds: map[masterdata.CostumeLotteryOddsKey]masterdata.EntityMCostumeLotteryEffectOddsGroup{
			{OddsGroupId: 1002, OddsNumber: 10}: {CostumeLotteryEffectType: int32(model.CostumeLotteryEffectTypeStatusUp), CostumeLotteryEffectTargetId: 100093},
			{OddsGroupId: 1003, OddsNumber: 4}:  {CostumeLotteryEffectType: int32(model.CostumeLotteryEffectTypeStatusUp), CostumeLotteryEffectTargetId: 100094},
			{OddsGroupId: 1004, OddsNumber: 7}:  {CostumeLotteryEffectType: int32(model.CostumeLotteryEffectTypeAbility), CostumeLotteryEffectTargetId: 300001},
		},
		StatusUpTargets: map[int32][]masterdata.EntityMCostumeLotteryEffectTargetStatusUp{
			100093: {
				{StatusKindType: int32(model.StatusKindTypeAttack), StatusCalculationType: int32(model.StatusCalculationTypeMultiply), EffectValue: 200},
				{StatusKindType: int32(model.StatusKindTypeCriticalAttack), StatusCalculationType: int32(model.StatusCalculationTypeAdd), EffectValue: 200},
			},
			100094: {
				{StatusKindType: int32(model.StatusKindTypeAttack), StatusCalculationType: int32(model.StatusCalculationTypeMultiply), EffectValue: 50},
				{StatusKindType: int32(model.StatusKindTypeHp), StatusCalculationType: int32(model.StatusCalculationTypeAdd), EffectValue: 30},
				{StatusKindType: int32(model.StatusKindTypeEvasionRatio), StatusCalculationType: int32(model.StatusCalculationTypeAdd), EffectValue: 999},
			},
		},
		AbilityTargets: map[int32]masterdata.EntityMCostumeLotteryEffectTargetAbility{
			300001: {AbilityId: 777, AbilityLevel: 3},
		},
	}
}

func TestLotteryStatusUpsWorkedExample(t *testing.T) {
	costumes := map[string]store.CostumeState{"u1": {CostumeId: 45001}}
	effects := map[store.CostumeLotteryEffectKey]store.CostumeLotteryEffectState{
		{UserCostumeUuid: "u1", SlotNumber: 1}: {OddsNumber: 10, LatestVersion: 12},
	}

	got := LotteryStatusUpsByCostume(lotteryCatalog(), costumes, effects)

	want := map[string]Bonus{
		"u1": {
			Add:           Stats{CriticalAttack: 200},
			Multiply:      Stats{Attack: 200},
			LatestVersion: 12,
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	if got["u1"].For(model.StatusCalculationTypeMultiply).Attack != 200 {
		t.Fatalf("For(multiply) did not return the multiply stats")
	}
}

func TestLotteryStatusUpsSumSlotsAndIgnoreEvasion(t *testing.T) {
	costumes := map[string]store.CostumeState{"u1": {CostumeId: 45001}}
	effects := map[store.CostumeLotteryEffectKey]store.CostumeLotteryEffectState{
		{UserCostumeUuid: "u1", SlotNumber: 1}: {OddsNumber: 10, LatestVersion: 12},
		{UserCostumeUuid: "u1", SlotNumber: 2}: {OddsNumber: 4, LatestVersion: 30},
	}

	got := LotteryStatusUpsByCostume(lotteryCatalog(), costumes, effects)

	want := map[string]Bonus{
		"u1": {
			Add:           Stats{CriticalAttack: 200, Hp: 30},
			Multiply:      Stats{Attack: 250},
			LatestVersion: 30,
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestLotteryEffectsSkipUndrawnSlotAndUnownedCostume(t *testing.T) {
	costumes := map[string]store.CostumeState{"u1": {CostumeId: 45001}}
	effects := map[store.CostumeLotteryEffectKey]store.CostumeLotteryEffectState{
		{UserCostumeUuid: "u1", SlotNumber: 1}:   {OddsNumber: 0},
		{UserCostumeUuid: "u1", SlotNumber: 3}:   {OddsNumber: 0},
		{UserCostumeUuid: "gone", SlotNumber: 1}: {OddsNumber: 10},
		{UserCostumeUuid: "gone", SlotNumber: 3}: {OddsNumber: 7},
		{UserCostumeUuid: "u1", SlotNumber: 9}:   {OddsNumber: 10},
		{UserCostumeUuid: "u1", SlotNumber: 2}:   {OddsNumber: 55},
	}

	if got := LotteryStatusUpsByCostume(lotteryCatalog(), costumes, effects); len(got) != 0 {
		t.Fatalf("status ups: got %+v, want none", got)
	}
	if got := LotteryAbilities(lotteryCatalog(), costumes, effects); len(got) != 0 {
		t.Fatalf("abilities: got %+v, want none", got)
	}
}

func TestLotteryAbilities(t *testing.T) {
	costumes := map[string]store.CostumeState{
		"u1": {CostumeId: 45001},
		"u0": {CostumeId: 45001},
	}
	effects := map[store.CostumeLotteryEffectKey]store.CostumeLotteryEffectState{
		{UserCostumeUuid: "u1", SlotNumber: 3}: {OddsNumber: 7, LatestVersion: 40},
		{UserCostumeUuid: "u0", SlotNumber: 3}: {OddsNumber: 7, LatestVersion: 41},
		{UserCostumeUuid: "u1", SlotNumber: 1}: {OddsNumber: 10, LatestVersion: 12},
	}

	got := LotteryAbilities(lotteryCatalog(), costumes, effects)

	want := []LotteryAbility{
		{UserCostumeUuid: "u0", SlotNumber: 3, AbilityId: 777, AbilityLevel: 3, LatestVersion: 41},
		{UserCostumeUuid: "u1", SlotNumber: 3, AbilityId: 777, AbilityLevel: 3, LatestVersion: 40},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	if status := LotteryStatusUpsByCostume(lotteryCatalog(), costumes, effects); status["u0"].LatestVersion != 0 {
		t.Fatalf("ability effect leaked into status ups: %+v", status["u0"])
	}
}

func TestRaiseConfirmedLevel(t *testing.T) {
	cases := []struct {
		name                           string
		confirmed, requested, released int32
		want                           int32
		raised                         bool
	}{
		{"raises to released", 0, 50, 50, 50, true},
		{"raises below released", 0, 1, 50, 1, true},
		{"above released is ignored", 1, 60, 50, 1, false},
		{"below confirmed is ignored", 50, 1, 70, 50, false},
		{"equal to confirmed is ignored", 50, 50, 70, 50, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, raised := RaiseConfirmedLevel(tc.confirmed, tc.requested, tc.released)
			if got != tc.want || raised != tc.raised {
				t.Fatalf("got (%d, %v), want (%d, %v)", got, raised, tc.want, tc.raised)
			}
		})
	}
}

func TestConfirmedLevelFollowsSeenLevel(t *testing.T) {
	c := levelBonusCatalog()
	cases := map[int32]int32{0: 0, 4: 0, 5: 5, 9: 5, 12: 10, 99: 25}
	for seen, want := range cases {
		if got := ConfirmedLevel(c, 1, seen); got != want {
			t.Fatalf("seen %d: got %d, want %d", seen, got, want)
		}
	}
}
