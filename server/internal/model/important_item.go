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

type ImportantItemEffectType int32

const (
	ImportantItemEffectTypeUnknown        ImportantItemEffectType = 0
	ImportantItemEffectTypeUnlockFunction ImportantItemEffectType = 1
	ImportantItemEffectTypeDropRate       ImportantItemEffectType = 2
	ImportantItemEffectTypeDropCount      ImportantItemEffectType = 3
)

type ImportantItemEffectTargetQuestGroupType int32

const (
	ImportantItemEffectTargetQuestGroupTypeUnknown             ImportantItemEffectTargetQuestGroupType = 0
	ImportantItemEffectTargetQuestGroupTypeWholeQuest          ImportantItemEffectTargetQuestGroupType = 1
	ImportantItemEffectTargetQuestGroupTypeQuestType           ImportantItemEffectTargetQuestGroupType = 2
	ImportantItemEffectTargetQuestGroupTypeEventQuestType      ImportantItemEffectTargetQuestGroupType = 3
	ImportantItemEffectTargetQuestGroupTypeMainQuestChapterId  ImportantItemEffectTargetQuestGroupType = 4
	ImportantItemEffectTargetQuestGroupTypeMainQuestQuestId    ImportantItemEffectTargetQuestGroupType = 5
	ImportantItemEffectTargetQuestGroupTypeSubQuestChapterId   ImportantItemEffectTargetQuestGroupType = 6
	ImportantItemEffectTargetQuestGroupTypeSubQuestQuestId     ImportantItemEffectTargetQuestGroupType = 7
	ImportantItemEffectTargetQuestGroupTypeMainQuestDifficulty ImportantItemEffectTargetQuestGroupType = 8
)
