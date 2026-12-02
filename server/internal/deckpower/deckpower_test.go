package deckpower

import (
	"testing"

	pb "lunar-tear/server/gen/proto"
	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/model"
)

func TestMulPermilTruncatesTowardZero(t *testing.T) {
	tests := []struct {
		name          string
		value, permil int32
		want          int32
	}{
		{"exact", 2000, 500, 1000},
		{"positive remainder dropped", 1999, 500, 999},
		{"negative remainder dropped toward zero", -1999, 500, -999},
		{"product beyond 32 bits", 3000000, 2000, 6000000},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := mulPermil(tt.value, tt.permil); got != tt.want {
				t.Errorf("mulPermil(%d, %d) = %d, want %d", tt.value, tt.permil, got, tt.want)
			}
		})
	}
}

func TestHalvedTruncatesTowardZero(t *testing.T) {
	got := halved(stats{hp: 7, attack: -7, vitality: 8})
	if want := (stats{hp: 3, attack: -3, vitality: 4}); got != want {
		t.Errorf("halved = %+v, want %+v", got, want)
	}
}

func TestRowsDiff(t *testing.T) {
	base := stats{hp: 1000, attack: 500, vitality: 200}
	rows := []statusRow{
		{model.StatusCalculationTypeAdd, stats{hp: 10, attack: 20, vitality: 30}},
		{model.StatusCalculationTypeMultiply, stats{hp: 100, attack: 250, vitality: 5}},
		{model.StatusCalculationTypeAdd, stats{hp: 1}},
		{model.StatusCalculationTypeMultiply, stats{hp: 100}},
	}

	tests := []struct {
		name    string
		addOnly bool
		want    stats
	}{
		{"add and multiply", false, stats{hp: 11 + 200, attack: 20 + 125, vitality: 30 + 1}},
		{"add only", true, stats{hp: 11, attack: 20, vitality: 30}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := rowsDiff(base, rows, tt.addOnly); got != tt.want {
				t.Errorf("rowsDiff = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestOrganizationMatches(t *testing.T) {
	const (
		costume   = model.AbilityBehaviourStatusOrganizationConditionTypeCostume
		weapon    = model.AbilityBehaviourStatusOrganizationConditionTypeWeapon
		companion = model.AbilityBehaviourStatusOrganizationConditionTypeCompanion
		all       = model.AbilityBehaviourStatusOrganizationConditionTypeAll
	)

	tests := []struct {
		name   string
		status masterdata.AbilityStatusEffect
		target model.AbilityBehaviourStatusOrganizationConditionType
		want   bool
	}{
		{"same organization", masterdata.AbilityStatusEffect{Organization: weapon, Change: model.StatusCalculationTypeAdd}, weapon, true},
		{"other organization", masterdata.AbilityStatusEffect{Organization: weapon, Change: model.StatusCalculationTypeAdd}, companion, false},
		{"all reaches the costume with add", masterdata.AbilityStatusEffect{Organization: all, Change: model.StatusCalculationTypeAdd}, costume, true},
		{"all skips the weapon with add", masterdata.AbilityStatusEffect{Organization: all, Change: model.StatusCalculationTypeAdd}, weapon, false},
		{"all reaches the weapon with multiply", masterdata.AbilityStatusEffect{Organization: all, Change: model.StatusCalculationTypeMultiply}, weapon, true},
		{"all reaches the companion with multiply", masterdata.AbilityStatusEffect{Organization: all, Change: model.StatusCalculationTypeMultiply}, companion, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := organizationMatches(tt.status, tt.target); got != tt.want {
				t.Errorf("organizationMatches = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAttributeMatches(t *testing.T) {
	tests := []struct {
		name      string
		attribute model.AttributeType
		condition model.AttributeConditionType
		want      bool
	}{
		{"all matches anything", model.AttributeTypeUnknown, model.AttributeConditionTypeAll, true},
		{"same attribute", model.AttributeTypeFire, model.AttributeConditionTypeFire, true},
		{"different attribute", model.AttributeTypeFire, model.AttributeConditionTypeWater, false},
		{"nothing maps to its own condition value", model.AttributeTypeNothing, model.AttributeConditionTypeNothing, true},
		{"unknown attribute fails a specific condition", model.AttributeTypeUnknown, model.AttributeConditionTypeDark, false},
		{"unknown condition matches nothing", model.AttributeTypeDark, model.AttributeConditionTypeUnknown, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := attributeMatches(tt.attribute, tt.condition); got != tt.want {
				t.Errorf("attributeMatches = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestThresholdValue(t *testing.T) {
	linear := masterdata.StatusFormula{Base: 100, Func: masterdata.NumericalFunc{Type: model.NumericalFunctionTypeLinear, Params: []int32{10, 0}}}

	tests := []struct {
		name  string
		level int32
		want  int32
	}{
		{"below the threshold", 5, 150},
		{"at the threshold", 10, 200},
		{"over the threshold only a share of the growth counts", 20, 200 + 50},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := thresholdValue(linear, tt.level, 10, 500); got != tt.want {
				t.Errorf("thresholdValue(level %d) = %d, want %d", tt.level, got, tt.want)
			}
		})
	}
}

func TestPartsStatusPowerPicksConstantByCalculationAndKind(t *testing.T) {
	cat := &masterdata.DeckPowerCatalog{Constants: map[model.PowerCalculationConstantValueType]int32{
		model.PowerCalculationConstantValueTypePartsAddPowerAttackCoefficient: 1500,
		model.PowerCalculationConstantValueTypePartsMulPowerHpBaseValue:       2000,
	}}

	tests := []struct {
		name  string
		kind  model.StatusKindType
		calc  model.StatusCalculationType
		value int32
		want  int32
	}{
		{"add attack", model.StatusKindTypeAttack, model.StatusCalculationTypeAdd, 100, 150},
		{"multiply hp", model.StatusKindTypeHp, model.StatusCalculationTypeMultiply, 100, 200},
		{"unconfigured kind", model.StatusKindTypeVitality, model.StatusCalculationTypeAdd, 100, 0},
		{"unknown calculation", model.StatusKindTypeAttack, model.StatusCalculationTypeUnknown, 100, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := partsStatusPower(cat, tt.kind, tt.calc, tt.value); got != tt.want {
				t.Errorf("partsStatusPower = %d, want %d", got, tt.want)
			}
		})
	}
}

func syntheticCatalog() *masterdata.DeckPowerCatalog {
	flat := func(base int32) masterdata.StatusFormula { return masterdata.StatusFormula{Base: base} }

	return &masterdata.DeckPowerCatalog{
		Costume:   &masterdata.CostumeCatalog{Costumes: map[int32]masterdata.EntityMCostume{1: {CostumeId: 1, SkillfulWeaponType: 7}}},
		Weapon:    &masterdata.WeaponCatalog{Weapons: map[int32]masterdata.EntityMWeapon{10: {WeaponId: 10, WeaponType: 7}, 11: {WeaponId: 11, WeaponType: 8}}},
		Companion: &masterdata.CompanionCatalog{CompanionById: map[int32]masterdata.EntityMCompanion{}},
		Parts:     &masterdata.PartsCatalog{},
		Opponent:  &masterdata.PvpOpponentCatalog{},
		Constants: map[model.PowerCalculationConstantValueType]int32{
			model.PowerCalculationConstantValueTypeCostumeHpCoefficient:       100,
			model.PowerCalculationConstantValueTypeCostumeAttackCoefficient:   1000,
			model.PowerCalculationConstantValueTypeCostumeVitalityCoefficient: 500,
			model.PowerCalculationConstantValueTypeWeaponHpCoefficient:        1000,
			model.PowerCalculationConstantValueTypeWeaponAttackCoefficient:    1000,
			model.PowerCalculationConstantValueTypeWeaponVitalityCoefficient:  1000,
		},
		CostumeStatus: map[int32]masterdata.StatusFormulas{1: {Hp: flat(1000), Attack: flat(200), Vitality: flat(100)}},
		WeaponStatus: map[int32]masterdata.StatusFormulas{
			10: {Hp: flat(400), Attack: flat(40), Vitality: flat(20)},
			11: {Hp: flat(400), Attack: flat(40), Vitality: flat(20)},
		},
	}
}

func TestCalculateAddsCostumeAndWeaponPower(t *testing.T) {
	deck := []*pb.PvpDeckCharacter{
		{
			Costume:    &pb.CostumeInfo{CostumeId: 1, Level: 1},
			MainWeapon: &pb.WeaponInfo{WeaponId: 10, Level: 1},
			SubWeapon:  []*pb.WeaponInfo{{WeaponId: 11, Level: 1}},
		},
	}

	got := Calculate(deck, syntheticCatalog())

	costume := int32(100 + 200 + 50)
	main := int32(400 + 40 + 20)
	subNotSkillful := int32(100 + 10 + 5)
	if want := costume + main + subNotSkillful; got.Total != want || got.Characters[0] != want {
		t.Errorf("Calculate = %+v, want total %d: costume %d, skillful main %d, quartered sub %d", got, want, costume, main, subNotSkillful)
	}
}

func TestCalculateKeepsSlotsOfUnknownCostumesAtZero(t *testing.T) {
	deck := []*pb.PvpDeckCharacter{
		{Costume: &pb.CostumeInfo{CostumeId: 99}, MainWeapon: &pb.WeaponInfo{WeaponId: 10}},
		{Costume: &pb.CostumeInfo{CostumeId: 1, Level: 1}, MainWeapon: &pb.WeaponInfo{WeaponId: 10, Level: 1}},
	}

	got := Calculate(deck, syntheticCatalog())

	if got.Characters[0] != 0 || got.Characters[1] != got.Total || got.Total == 0 {
		t.Errorf("Calculate = %+v, want the unknown costume to count as zero and the other to carry the total", got)
	}
}
