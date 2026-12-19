package model

type MissionCategoryType int32

const (
	MissionCategoryTypeUnknown            MissionCategoryType = 0
	MissionCategoryTypeDaily              MissionCategoryType = 1
	MissionCategoryTypeChallenge          MissionCategoryType = 2
	MissionCategoryTypeSpecial            MissionCategoryType = 3
	MissionCategoryTypeWebviewMission     MissionCategoryType = 4
	MissionCategoryTypeComplete           MissionCategoryType = 5
	MissionCategoryTypeShopPurchase       MissionCategoryType = 6
	MissionCategoryTypeEvaluate           MissionCategoryType = 7
	MissionCategoryTypeMomPoint           MissionCategoryType = 8
	MissionCategoryTypeMissionPassDaily   MissionCategoryType = 9
	MissionCategoryTypeMissionPassSpecial MissionCategoryType = 10
)

type MissionClearConditionType int32

const (
	MissionClearConditionTypeUnknown                                MissionClearConditionType = 0
	MissionClearConditionTypeQuestClearByCount                      MissionClearConditionType = 1
	MissionClearConditionTypeQuestClearById                         MissionClearConditionType = 2
	MissionClearConditionTypePossessionAddByCount                   MissionClearConditionType = 3
	MissionClearConditionTypeWeaponEnhanceByCount                   MissionClearConditionType = 5
	MissionClearConditionTypeWeaponEnhanceSkillByCount              MissionClearConditionType = 6
	MissionClearConditionTypeWeaponEvolveByCount                    MissionClearConditionType = 7
	MissionClearConditionTypeWeaponLimitBreakByCount                MissionClearConditionType = 8
	MissionClearConditionTypeCostumeEnhanceByCount                  MissionClearConditionType = 9
	MissionClearConditionTypeCostumeActiveSkillEnhanceByCount       MissionClearConditionType = 10
	MissionClearConditionTypeCostumeLimitBreakByCount               MissionClearConditionType = 11
	MissionClearConditionTypeCompanionEnhanceByCount                MissionClearConditionType = 12
	MissionClearConditionTypePartsEnhanceByCount                    MissionClearConditionType = 13
	MissionClearConditionTypePartsAddByCount                        MissionClearConditionType = 14
	MissionClearConditionTypePvpFinishByCount                       MissionClearConditionType = 15
	MissionClearConditionTypePvpFinishByWinCount                    MissionClearConditionType = 16
	MissionClearConditionTypePvpFinishByWinStreakCount              MissionClearConditionType = 17
	MissionClearConditionTypeGachaDrawByCount                       MissionClearConditionType = 18
	MissionClearConditionTypeGachaExecByCount                       MissionClearConditionType = 19
	MissionClearConditionTypeGachaDrawByGachaLabelType              MissionClearConditionType = 20
	MissionClearConditionTypeShopBuyByCount                         MissionClearConditionType = 21
	MissionClearConditionTypeUserLevel                              MissionClearConditionType = 22
	MissionClearConditionTypeUserLoginByCount                       MissionClearConditionType = 23
	MissionClearConditionTypeMissionClearByCount                    MissionClearConditionType = 25
	MissionClearConditionTypeExploreFinishByCount                   MissionClearConditionType = 26
	MissionClearConditionTypeSetFavoriteCharacter                   MissionClearConditionType = 27
	MissionClearConditionTypeMaxDeckPower                           MissionClearConditionType = 28
	MissionClearConditionTypeExploreHighScore                       MissionClearConditionType = 29
	MissionClearConditionTypeMissionClearForAllDaily                MissionClearConditionType = 30
	MissionClearConditionTypeMamaTapByCount                         MissionClearConditionType = 31
	MissionClearConditionTypeTowerWalkedDistance                    MissionClearConditionType = 32
	MissionClearConditionTypeCageOrnamentRewardAcquiredByCount      MissionClearConditionType = 33
	MissionClearConditionTypeDefeatBossCount                        MissionClearConditionType = 35
	MissionClearConditionTypeQuestBattleRetiredCount                MissionClearConditionType = 36
	MissionClearConditionTypeQuestBattleAnnihilatedCount            MissionClearConditionType = 37
	MissionClearConditionTypeCompleteTransferSettings               MissionClearConditionType = 38
	MissionClearConditionTypeLibraryElementCount                    MissionClearConditionType = 39
	MissionClearConditionTypeCostumeMaxLevel                        MissionClearConditionType = 40
	MissionClearConditionTypeCostumeSkillMaxLevel                   MissionClearConditionType = 41
	MissionClearConditionTypeCostumeAbilityMaxLevel                 MissionClearConditionType = 42
	MissionClearConditionTypeWeaponMaxLevel                         MissionClearConditionType = 43
	MissionClearConditionTypeWeaponSkillMaxLevel                    MissionClearConditionType = 44
	MissionClearConditionTypeWeaponAbilityMaxLevel                  MissionClearConditionType = 45
	MissionClearConditionTypeCompanionMaxLevel                      MissionClearConditionType = 46
	MissionClearConditionTypePartsMaxLevel                          MissionClearConditionType = 47
	MissionClearConditionTypeQuiz                                   MissionClearConditionType = 48
	MissionClearConditionTypePossessionComplete                     MissionClearConditionType = 49
	MissionClearConditionTypeCheerFriendByCount                     MissionClearConditionType = 50
	MissionClearConditionTypeBigHuntPlayByCount                     MissionClearConditionType = 51
	MissionClearConditionTypeBigHuntBossKnockDown                   MissionClearConditionType = 52
	MissionClearConditionTypeBigHuntHighScore                       MissionClearConditionType = 53
	MissionClearConditionTypeCharacterBoardPanelReleaseByCount      MissionClearConditionType = 54
	MissionClearConditionTypeDefeatWizardCount                      MissionClearConditionType = 55
	MissionClearConditionTypeUserMessageMatchWord                   MissionClearConditionType = 56
	MissionClearConditionTypeTitleTransitionByCount                 MissionClearConditionType = 57
	MissionClearConditionTypeWeaponProtectByCount                   MissionClearConditionType = 58
	MissionClearConditionTypeExploreScore                           MissionClearConditionType = 59
	MissionClearConditionTypeReportCount                            MissionClearConditionType = 60
	MissionClearConditionTypeRhythmInteractionTapCount              MissionClearConditionType = 61
	MissionClearConditionTypeQuestClearByCountWithoutSkip           MissionClearConditionType = 62
	MissionClearConditionTypeCharacterBoardFullOpen                 MissionClearConditionType = 63
	MissionClearConditionTypeWeaponCountWithLevelGe                 MissionClearConditionType = 64
	MissionClearConditionTypeConsumeStaminaAmount                   MissionClearConditionType = 65
	MissionClearConditionTypeCostumeAwakenCount                     MissionClearConditionType = 66
	MissionClearConditionTypeUserLoginByCountFromUnlock             MissionClearConditionType = 67
	MissionClearConditionTypeMissionClearForAllDailyBySubCategoryId MissionClearConditionType = 68
	MissionClearConditionTypePvpRank                                MissionClearConditionType = 69
	MissionClearConditionTypeWeaponAwakenCount                      MissionClearConditionType = 70
	MissionClearConditionTypeCharacterRebirthCount                  MissionClearConditionType = 71
	MissionClearConditionTypeCostumeLotteryEffectSlotUnlockCount    MissionClearConditionType = 72
	MissionClearConditionTypeCostumeLotteryEffectDrawCount          MissionClearConditionType = 73
	MissionClearConditionTypePvpFinishByWinStreakCountFromUnlock    MissionClearConditionType = 74
)

type MissionTargetDomain string

const (
	MissionTargetDomainQuest            MissionTargetDomain = "quest"
	MissionTargetDomainWeapon           MissionTargetDomain = "weapon"
	MissionTargetDomainCostume          MissionTargetDomain = "costume"
	MissionTargetDomainShop             MissionTargetDomain = "shop"
	MissionTargetDomainGacha            MissionTargetDomain = "gacha"
	MissionTargetDomainExplore          MissionTargetDomain = "explore"
	MissionTargetDomainBigHuntBoss      MissionTargetDomain = "bigHuntBoss"
	MissionTargetDomainMessageWord      MissionTargetDomain = "messageWord"
	MissionTargetDomainLoadoutCostume   MissionTargetDomain = "loadoutCostume"
	MissionTargetDomainLoadoutCharacter MissionTargetDomain = "loadoutCharacter"
)

type MissionTargetRule string

const (
	MissionTargetRuleDungeonFloorWithLoadout MissionTargetRule = "dungeon_floor_with_loadout"
	MissionTargetRuleQuestWithOnlyLoadout    MissionTargetRule = "quest_with_only_loadout"
	MissionTargetRuleBossScoreWithLoadout    MissionTargetRule = "boss_score_with_loadout"
	MissionTargetRuleQuestWithAllCharacters  MissionTargetRule = "quest_with_all_characters"
	MissionTargetRuleQuestWithoutTutorials   MissionTargetRule = "quest_without_tutorials"
)

type MissionUnlockConditionType int32

const (
	MissionUnlockConditionTypeUnknown                              MissionUnlockConditionType = 0
	MissionUnlockConditionTypeGrant                                MissionUnlockConditionType = 1
	MissionUnlockConditionTypeQuestClear                           MissionUnlockConditionType = 2
	MissionUnlockConditionTypeMissionClearById                     MissionUnlockConditionType = 3
	MissionUnlockConditionTypeMissionClearForAllDaily              MissionUnlockConditionType = 4
	MissionUnlockConditionTypeWebviewPanelMissionClearByPageNumber MissionUnlockConditionType = 5
	MissionUnlockConditionTypeEvaluate                             MissionUnlockConditionType = 6
)
