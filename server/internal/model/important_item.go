package model

type ImportantItemType int32

const (
	ImportantItemTypeUnknown      ImportantItemType = 0
	ImportantItemTypeCageMemory   ImportantItemType = 4
	ImportantItemTypeStainedGlass ImportantItemType = 5
)

type StainedGlassStatusUpTargetType int32

const (
	StainedGlassStatusUpTargetTypeUnknown        StainedGlassStatusUpTargetType = 0
	StainedGlassStatusUpTargetTypeCharacter      StainedGlassStatusUpTargetType = 1
	StainedGlassStatusUpTargetTypeSkillfulWeapon StainedGlassStatusUpTargetType = 2
)
