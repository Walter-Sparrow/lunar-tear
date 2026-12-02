package model

type AttributeType int32

const (
	AttributeTypeUnknown AttributeType = 0
	AttributeTypeDark    AttributeType = 1
	AttributeTypeFire    AttributeType = 2
	AttributeTypeLight   AttributeType = 3
	AttributeTypeNothing AttributeType = 4
	AttributeTypeWater   AttributeType = 5
	AttributeTypeWind    AttributeType = 6
)

type AttributeConditionType int32

const (
	AttributeConditionTypeUnknown AttributeConditionType = 0
	AttributeConditionTypeDark    AttributeConditionType = 1
	AttributeConditionTypeFire    AttributeConditionType = 2
	AttributeConditionTypeLight   AttributeConditionType = 3
	AttributeConditionTypeWater   AttributeConditionType = 5
	AttributeConditionTypeWind    AttributeConditionType = 6
	AttributeConditionTypeNothing AttributeConditionType = 7
	AttributeConditionTypeAll     AttributeConditionType = 8
)

type AbilityBehaviourType int32

const (
	AbilityBehaviourTypeUnknown        AbilityBehaviourType = 0
	AbilityBehaviourTypePassiveSkill   AbilityBehaviourType = 1
	AbilityBehaviourTypeResistAbnormal AbilityBehaviourType = 2
	AbilityBehaviourTypeStatus         AbilityBehaviourType = 3
	AbilityBehaviourTypeBless          AbilityBehaviourType = 4
	AbilityBehaviourTypeStatusDown     AbilityBehaviourType = 5
)

type AbilityBehaviourStatusApplyScopeType int32

const (
	AbilityBehaviourStatusApplyScopeTypeUnknown AbilityBehaviourStatusApplyScopeType = 0
	AbilityBehaviourStatusApplyScopeTypeActor   AbilityBehaviourStatusApplyScopeType = 1
	AbilityBehaviourStatusApplyScopeTypeParty   AbilityBehaviourStatusApplyScopeType = 2
)

type AbilityBehaviourStatusOrganizationConditionType int32

const (
	AbilityBehaviourStatusOrganizationConditionTypeUnknown   AbilityBehaviourStatusOrganizationConditionType = 0
	AbilityBehaviourStatusOrganizationConditionTypeCostume   AbilityBehaviourStatusOrganizationConditionType = 1
	AbilityBehaviourStatusOrganizationConditionTypeWeapon    AbilityBehaviourStatusOrganizationConditionType = 2
	AbilityBehaviourStatusOrganizationConditionTypeCompanion AbilityBehaviourStatusOrganizationConditionType = 3
	AbilityBehaviourStatusOrganizationConditionTypeAll       AbilityBehaviourStatusOrganizationConditionType = 4
)

type PowerCalculationReferenceStatusType int32

const (
	PowerCalculationReferenceStatusTypeUnknown PowerCalculationReferenceStatusType = 0
	PowerCalculationReferenceStatusTypeSelf    PowerCalculationReferenceStatusType = 1
	PowerCalculationReferenceStatusTypeParty   PowerCalculationReferenceStatusType = 2
	PowerCalculationReferenceStatusTypeNone    PowerCalculationReferenceStatusType = 3
)

type PowerCalculationConstantValueType int32

const (
	PowerCalculationConstantValueTypeUnknown                                PowerCalculationConstantValueType = 0
	PowerCalculationConstantValueTypeCostumeAttackCoefficient               PowerCalculationConstantValueType = 1
	PowerCalculationConstantValueTypeCostumeHpCoefficient                   PowerCalculationConstantValueType = 2
	PowerCalculationConstantValueTypeCostumeVitalityCoefficient             PowerCalculationConstantValueType = 3
	PowerCalculationConstantValueTypeWeaponAttackCoefficient                PowerCalculationConstantValueType = 4
	PowerCalculationConstantValueTypeWeaponHpCoefficient                    PowerCalculationConstantValueType = 5
	PowerCalculationConstantValueTypeWeaponVitalityCoefficient              PowerCalculationConstantValueType = 6
	PowerCalculationConstantValueTypeCompanionAttackCoefficient             PowerCalculationConstantValueType = 7
	PowerCalculationConstantValueTypeCompanionHpCoefficient                 PowerCalculationConstantValueType = 8
	PowerCalculationConstantValueTypeCompanionVitalityCoefficient           PowerCalculationConstantValueType = 9
	PowerCalculationConstantValueTypePartsAddPowerAgilityCoefficient        PowerCalculationConstantValueType = 10
	PowerCalculationConstantValueTypePartsAddPowerAttackCoefficient         PowerCalculationConstantValueType = 11
	PowerCalculationConstantValueTypePartsAddPowerCriticalAttackCoefficient PowerCalculationConstantValueType = 12
	PowerCalculationConstantValueTypePartsAddPowerCriticalRatioCoefficient  PowerCalculationConstantValueType = 13
	PowerCalculationConstantValueTypePartsAddPowerEvasionRatioCoefficient   PowerCalculationConstantValueType = 14
	PowerCalculationConstantValueTypePartsAddPowerHpCoefficient             PowerCalculationConstantValueType = 15
	PowerCalculationConstantValueTypePartsAddPowerVitalityCoefficient       PowerCalculationConstantValueType = 16
	PowerCalculationConstantValueTypePartsMulPowerAgilityBaseValue          PowerCalculationConstantValueType = 17
	PowerCalculationConstantValueTypePartsMulPowerAttackBaseValue           PowerCalculationConstantValueType = 18
	PowerCalculationConstantValueTypePartsMulPowerCriticalAttackBaseValue   PowerCalculationConstantValueType = 19
	PowerCalculationConstantValueTypePartsMulPowerCriticalRatioBaseValue    PowerCalculationConstantValueType = 20
	PowerCalculationConstantValueTypePartsMulPowerEvasionRatioBaseValue     PowerCalculationConstantValueType = 21
	PowerCalculationConstantValueTypePartsMulPowerHpBaseValue               PowerCalculationConstantValueType = 22
	PowerCalculationConstantValueTypePartsMulPowerVitalityBaseValue         PowerCalculationConstantValueType = 23
)
