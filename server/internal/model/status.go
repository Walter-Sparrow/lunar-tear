package model

type StatusKindType int32

const (
	StatusKindTypeUnknown        StatusKindType = 0
	StatusKindTypeAgility        StatusKindType = 1
	StatusKindTypeAttack         StatusKindType = 2
	StatusKindTypeCriticalAttack StatusKindType = 3
	StatusKindTypeCriticalRatio  StatusKindType = 4
	StatusKindTypeEvasionRatio   StatusKindType = 5
	StatusKindTypeHp             StatusKindType = 6
	StatusKindTypeVitality       StatusKindType = 7
)

type CostumeLevelBonusType int32

const (
	CostumeLevelBonusTypeUnknown           CostumeLevelBonusType = 0
	CostumeLevelBonusTypeAgilityAdd        CostumeLevelBonusType = 1
	CostumeLevelBonusTypeAgilityMultiply   CostumeLevelBonusType = 2
	CostumeLevelBonusTypeAttackAdd         CostumeLevelBonusType = 3
	CostumeLevelBonusTypeAttackMultiply    CostumeLevelBonusType = 4
	CostumeLevelBonusTypeCriticalAttackAdd CostumeLevelBonusType = 5
	CostumeLevelBonusTypeCriticalRatioAdd  CostumeLevelBonusType = 6
	CostumeLevelBonusTypeHpAdd             CostumeLevelBonusType = 7
	CostumeLevelBonusTypeHpMultiply        CostumeLevelBonusType = 8
	CostumeLevelBonusTypeVitalityAdd       CostumeLevelBonusType = 9
	CostumeLevelBonusTypeVitalityMultiply  CostumeLevelBonusType = 10
)

type CostumeAwakenEffectType int32

const (
	CostumeAwakenEffectTypeUnknown     CostumeAwakenEffectType = 0
	CostumeAwakenEffectTypeStatusUp    CostumeAwakenEffectType = 1
	CostumeAwakenEffectTypeAbility     CostumeAwakenEffectType = 2
	CostumeAwakenEffectTypeItemAcquire CostumeAwakenEffectType = 3
)

type CostumeAutoOrganizationConditionType int32

const (
	CostumeAutoOrganizationConditionTypeUnknown                  CostumeAutoOrganizationConditionType = 0
	CostumeAutoOrganizationConditionTypeRecoveryCoefficientFire  CostumeAutoOrganizationConditionType = 1
	CostumeAutoOrganizationConditionTypeRecoveryCoefficientWater CostumeAutoOrganizationConditionType = 2
	CostumeAutoOrganizationConditionTypeRecoveryCoefficientWind  CostumeAutoOrganizationConditionType = 3
	CostumeAutoOrganizationConditionTypeRecoveryCoefficientLight CostumeAutoOrganizationConditionType = 4
	CostumeAutoOrganizationConditionTypeRecoveryCoefficientDark  CostumeAutoOrganizationConditionType = 5
	CostumeAutoOrganizationConditionTypeAttackerIgnoreTarget     CostumeAutoOrganizationConditionType = 6
)

type CostumeLotteryEffectType int32

const (
	CostumeLotteryEffectTypeUnknown  CostumeLotteryEffectType = 0
	CostumeLotteryEffectTypeAbility  CostumeLotteryEffectType = 1
	CostumeLotteryEffectTypeStatusUp CostumeLotteryEffectType = 2
)

type WeaponAwakenEffectType int32

const (
	WeaponAwakenEffectTypeUnknown  WeaponAwakenEffectType = 0
	WeaponAwakenEffectTypeStatusUp WeaponAwakenEffectType = 1
	WeaponAwakenEffectTypeAbility  WeaponAwakenEffectType = 2
)
