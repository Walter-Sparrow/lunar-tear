package masterdata

import (
	"fmt"
	"sort"

	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/utils"
)

type BattleDropInfo struct {
	QuestSceneId         int32
	BattleDropCategoryId int32
}

type SceneChoiceKey struct {
	QuestSceneId  int32
	QuestFlowType model.QuestFlowType
	ChoiceNumber  int32
}

type QuestCatalog struct {
	SceneById                          map[int32]EntityMQuestScene
	MissionById                        map[int32]EntityMQuestMission
	QuestById                          map[int32]EntityMQuest
	MissionIdsByQuestId                map[int32][]int32
	InvisibleMissionIdsByQuestId       map[int32][]int32
	MissionConditionValuesByGroupId    map[int32][]int32
	RouteIdByQuestId                   map[int32]int32
	SceneIdsByQuestId                  map[int32][]int32
	OrderedQuestIds                    []int32
	FirstClearRewardsByGroupId         map[int32][]EntityMQuestFirstClearRewardGroup
	FirstClearRewardSwitchesByQuestId  map[int32][]EntityMQuestFirstClearRewardSwitch
	MissionRewardsByMissionId          map[int32][]EntityMQuestMissionReward
	WeaponIdsByReleaseConditionGroupId map[int32][]int32
	ReleaseConditionsByGroupId         map[int32][]EntityMWeaponStoryReleaseConditionGroup
	SceneGrantsBySceneId               map[int32][]EntityMUserQuestSceneGrantPossession
	BattleDropRewardById               map[int32]EntityMBattleDropReward
	PickupRewardIdsByGroupId           map[int32][]int32
	BattleDropsByQuestId               map[int32][]BattleDropInfo
	ReplayFlowRewardsByGroupId         map[int32][]EntityMQuestReplayFlowRewardGroup
	SceneChoiceEffectIdByKey           map[SceneChoiceKey]int32
	SceneChoiceGroupingIdByEffectId    map[int32]int32
	RentalQuestIds                     map[int32]bool
	TutorialUnlockConditions           []EntityMTutorialUnlockCondition
	ChapterLastSceneByQuestId          map[int32]int32
	SeasonIdByRouteId                  map[int32]int32
	RoutesBySeason                     map[int32][]int32
	RouteCompletionQuestId             map[int32]int32
	BattleOnlyTargetSceneByQuestId     map[int32]int32
	MainQuestChapterIdByQuestId        map[int32]int32
	MainQuestDifficultyByQuestId       map[int32]int32
	EventQuestTypeByChapterId          map[int32]int32
	PartsRunByDropRewardId             map[int32][]int32
	DungeonFloorByQuestId              map[int32]int32
	QuestBonus                         *QuestBonusCatalog
	GuerrillaFreeOpens                 []EntityMEventQuestGuerrillaFreeOpen
	DailyQuests                        *DailyQuestCatalog

	UserExpThresholds       []int32
	CharacterExpThresholds  []int32
	CostumeExpByRarity      map[int32][]int32
	CostumeMaxLevelByRarity map[int32]NumericalFunc
	MaxStaminaByLevel       map[int32]int32

	CostumeById           map[int32]EntityMCostume
	WeaponById            map[int32]EntityMWeapon
	CostumeEnhancedById   map[int32]EntityMCostumeEnhanced
	CompanionEnhancedById map[int32]EntityMCompanionEnhanced

	WeaponSkillSlots   map[int32][]int32
	WeaponAbilitySlots map[int32][]int32

	*PartsCatalog
}

func LoadQuestCatalog(partsCatalog *PartsCatalog) (*QuestCatalog, error) {
	scenes, err := utils.ReadTable[EntityMQuestScene]("m_quest_scene")
	if err != nil {
		return nil, fmt.Errorf("load quest scene table: %w", err)
	}
	sort.Slice(scenes, func(i, j int) bool {
		if scenes[i].QuestId != scenes[j].QuestId {
			return scenes[i].QuestId < scenes[j].QuestId
		}
		if scenes[i].SortOrder != scenes[j].SortOrder {
			return scenes[i].SortOrder < scenes[j].SortOrder
		}
		return scenes[i].QuestSceneId < scenes[j].QuestSceneId
	})

	missions, err := utils.ReadTable[EntityMQuestMission]("m_quest_mission")
	if err != nil {
		return nil, fmt.Errorf("load quest mission table: %w", err)
	}

	missionValueRows, err := utils.ReadTable[EntityMQuestMissionConditionValueGroup]("m_quest_mission_condition_value_group")
	if err != nil {
		return nil, fmt.Errorf("load quest mission condition value group table: %w", err)
	}
	sort.Slice(missionValueRows, func(i, j int) bool {
		if missionValueRows[i].QuestMissionConditionValueGroupId != missionValueRows[j].QuestMissionConditionValueGroupId {
			return missionValueRows[i].QuestMissionConditionValueGroupId < missionValueRows[j].QuestMissionConditionValueGroupId
		}
		return missionValueRows[i].SortOrder < missionValueRows[j].SortOrder
	})

	quests, err := utils.ReadTable[EntityMQuest]("m_quest")
	if err != nil {
		return nil, fmt.Errorf("load quest table: %w", err)
	}

	missionGroups, err := utils.ReadTable[EntityMQuestMissionGroup]("m_quest_mission_group")
	if err != nil {
		return nil, fmt.Errorf("load quest mission group table: %w", err)
	}
	sort.Slice(missionGroups, func(i, j int) bool {
		if missionGroups[i].QuestMissionGroupId != missionGroups[j].QuestMissionGroupId {
			return missionGroups[i].QuestMissionGroupId < missionGroups[j].QuestMissionGroupId
		}
		if missionGroups[i].SortOrder != missionGroups[j].SortOrder {
			return missionGroups[i].SortOrder < missionGroups[j].SortOrder
		}
		return missionGroups[i].QuestMissionId < missionGroups[j].QuestMissionId
	})

	sequences, err := utils.ReadTable[EntityMMainQuestSequence]("m_main_quest_sequence")
	if err != nil {
		return nil, fmt.Errorf("load main quest sequence table: %w", err)
	}
	sort.Slice(sequences, func(i, j int) bool {
		if sequences[i].MainQuestSequenceId != sequences[j].MainQuestSequenceId {
			return sequences[i].MainQuestSequenceId < sequences[j].MainQuestSequenceId
		}
		if sequences[i].SortOrder != sequences[j].SortOrder {
			return sequences[i].SortOrder < sequences[j].SortOrder
		}
		return sequences[i].QuestId < sequences[j].QuestId
	})

	chapters, err := utils.ReadTable[EntityMMainQuestChapter]("m_main_quest_chapter")
	if err != nil {
		return nil, fmt.Errorf("load main quest chapter table: %w", err)
	}

	routes, err := utils.ReadTable[EntityMMainQuestRoute]("m_main_quest_route")
	if err != nil {
		return nil, fmt.Errorf("load main quest route table: %w", err)
	}
	seasonIdByRouteId := make(map[int32]int32, len(routes))
	routesBySeason := make(map[int32][]int32, len(routes))
	sortOrderByRoute := make(map[int32]int32, len(routes))
	for _, r := range routes {
		seasonIdByRouteId[r.MainQuestRouteId] = r.MainQuestSeasonId
		routesBySeason[r.MainQuestSeasonId] = append(routesBySeason[r.MainQuestSeasonId], r.MainQuestRouteId)
		sortOrderByRoute[r.MainQuestRouteId] = r.SortOrder
	}
	for seasonId, ids := range routesBySeason {
		s := ids
		sort.Slice(s, func(i, j int) bool { return sortOrderByRoute[s[i]] > sortOrderByRoute[s[j]] })
		routesBySeason[seasonId] = s
	}

	anotherReplayConds, err := utils.ReadTable[EntityMMainQuestRouteAnotherReplayFlowUnlockCondition]("m_main_quest_route_another_replay_flow_unlock_condition")
	if err != nil {
		return nil, fmt.Errorf("load main quest route another replay flow unlock condition table: %w", err)
	}
	evaluateConds, err := utils.ReadTable[EntityMEvaluateCondition]("m_evaluate_condition")
	if err != nil {
		return nil, fmt.Errorf("load evaluate condition table: %w", err)
	}
	valueGroupByConditionId := make(map[int32]int32, len(evaluateConds))
	for _, c := range evaluateConds {
		valueGroupByConditionId[c.EvaluateConditionId] = c.EvaluateConditionValueGroupId
	}
	evaluateValueGroups, err := utils.ReadTable[EntityMEvaluateConditionValueGroup]("m_evaluate_condition_value_group")
	if err != nil {
		return nil, fmt.Errorf("load evaluate condition value group table: %w", err)
	}
	valueByGroupId := make(map[int32]int32, len(evaluateValueGroups))
	for _, vg := range evaluateValueGroups {
		if _, exists := valueByGroupId[vg.EvaluateConditionValueGroupId]; exists {
			continue
		}
		valueByGroupId[vg.EvaluateConditionValueGroupId] = int32(vg.Value)
	}
	routeCompletionQuestId := make(map[int32]int32, len(anotherReplayConds))
	for _, c := range anotherReplayConds {
		valueGroupId, ok := valueGroupByConditionId[c.UnlockEvaluateConditionId]
		if !ok {
			continue
		}
		questId, ok := valueByGroupId[valueGroupId]
		if !ok {
			continue
		}
		routeCompletionQuestId[c.MainQuestRouteId] = questId
	}

	firstClearSwitches, err := utils.ReadTable[EntityMQuestFirstClearRewardSwitch]("m_quest_first_clear_reward_switch")
	if err != nil {
		return nil, fmt.Errorf("load quest first clear reward switch table: %w", err)
	}

	firstClearRewards, err := utils.ReadTable[EntityMQuestFirstClearRewardGroup]("m_quest_first_clear_reward_group")
	if err != nil {
		return nil, fmt.Errorf("load quest first clear reward group table: %w", err)
	}
	sort.Slice(firstClearRewards, func(i, j int) bool {
		if firstClearRewards[i].QuestFirstClearRewardGroupId != firstClearRewards[j].QuestFirstClearRewardGroupId {
			return firstClearRewards[i].QuestFirstClearRewardGroupId < firstClearRewards[j].QuestFirstClearRewardGroupId
		}
		if firstClearRewards[i].SortOrder != firstClearRewards[j].SortOrder {
			return firstClearRewards[i].SortOrder < firstClearRewards[j].SortOrder
		}
		return firstClearRewards[i].QuestFirstClearRewardType < firstClearRewards[j].QuestFirstClearRewardType
	})

	replayFlowRewards, err := utils.ReadTable[EntityMQuestReplayFlowRewardGroup]("m_quest_replay_flow_reward_group")
	if err != nil {
		return nil, fmt.Errorf("load quest replay flow reward group table: %w", err)
	}
	sort.Slice(replayFlowRewards, func(i, j int) bool {
		if replayFlowRewards[i].QuestReplayFlowRewardGroupId != replayFlowRewards[j].QuestReplayFlowRewardGroupId {
			return replayFlowRewards[i].QuestReplayFlowRewardGroupId < replayFlowRewards[j].QuestReplayFlowRewardGroupId
		}
		return replayFlowRewards[i].SortOrder < replayFlowRewards[j].SortOrder
	})

	sceneChoices, err := utils.ReadTable[EntityMQuestSceneChoice]("m_quest_scene_choice")
	if err != nil {
		return nil, fmt.Errorf("load quest scene choice table: %w", err)
	}
	sceneChoiceEffectIdByKey := make(map[SceneChoiceKey]int32, len(sceneChoices))
	for _, choice := range sceneChoices {
		sceneChoiceEffectIdByKey[SceneChoiceKey{
			QuestSceneId:  choice.MainFlowQuestSceneId,
			QuestFlowType: model.QuestFlowType(choice.QuestFlowType),
			ChoiceNumber:  choice.ChoiceNumber,
		}] = choice.QuestSceneChoiceEffectId
	}

	sceneChoiceEffects, err := utils.ReadTable[EntityMQuestSceneChoiceEffect]("m_quest_scene_choice_effect")
	if err != nil {
		return nil, fmt.Errorf("load quest scene choice effect table: %w", err)
	}
	sceneChoiceGroupingIdByEffectId := make(map[int32]int32, len(sceneChoiceEffects))
	for _, effect := range sceneChoiceEffects {
		sceneChoiceGroupingIdByEffectId[effect.QuestSceneChoiceEffectId] = effect.QuestSceneChoiceGroupingId
	}

	missionRewards, err := utils.ReadTable[EntityMQuestMissionReward]("m_quest_mission_reward")
	if err != nil {
		return nil, fmt.Errorf("load quest mission reward table: %w", err)
	}

	weapons, err := utils.ReadTable[EntityMWeapon]("m_weapon")
	if err != nil {
		return nil, fmt.Errorf("load weapon table: %w", err)
	}

	weaponSkillGroups, err := utils.ReadTable[EntityMWeaponSkillGroup]("m_weapon_skill_group")
	if err != nil {
		return nil, fmt.Errorf("load weapon skill group table: %w", err)
	}

	weaponAbilityGroups, err := utils.ReadTable[EntityMWeaponAbilityGroup]("m_weapon_ability_group")
	if err != nil {
		return nil, fmt.Errorf("load weapon ability group table: %w", err)
	}

	releaseConditions, err := readWeaponStoryReleaseConditions()
	if err != nil {
		return nil, err
	}

	costumeMasters, err := utils.ReadTable[EntityMCostume]("m_costume")
	if err != nil {
		return nil, fmt.Errorf("load costume table: %w", err)
	}

	costumeRarities, err := utils.ReadTable[EntityMCostumeRarity]("m_costume_rarity")
	if err != nil {
		return nil, fmt.Errorf("load costume rarity table: %w", err)
	}

	sceneGrants, err := utils.ReadTable[EntityMUserQuestSceneGrantPossession]("m_user_quest_scene_grant_possession")
	if err != nil {
		return nil, fmt.Errorf("load quest scene grant table: %w", err)
	}

	battleDropRewards, err := utils.ReadTable[EntityMBattleDropReward]("m_battle_drop_reward")
	if err != nil {
		return nil, fmt.Errorf("load battle drop reward table: %w", err)
	}

	pickupRewardGroups, err := utils.ReadTable[EntityMQuestPickupRewardGroup]("m_quest_pickup_reward_group")
	if err != nil {
		return nil, fmt.Errorf("load quest pickup reward group table: %w", err)
	}
	sort.Slice(pickupRewardGroups, func(i, j int) bool {
		if pickupRewardGroups[i].QuestPickupRewardGroupId != pickupRewardGroups[j].QuestPickupRewardGroupId {
			return pickupRewardGroups[i].QuestPickupRewardGroupId < pickupRewardGroups[j].QuestPickupRewardGroupId
		}
		return pickupRewardGroups[i].SortOrder < pickupRewardGroups[j].SortOrder
	})

	sceneBattles, err := utils.ReadTable[EntityMQuestSceneBattle]("m_quest_scene_battle")
	if err != nil {
		return nil, fmt.Errorf("load quest scene battle table: %w", err)
	}

	battleGroups, err := utils.ReadTable[EntityMBattleGroup]("m_battle_group")
	if err != nil {
		return nil, fmt.Errorf("load battle group table: %w", err)
	}

	battles, err := utils.ReadTable[EntityMBattle]("m_battle")
	if err != nil {
		return nil, fmt.Errorf("load battle table: %w", err)
	}

	npcDecks, err := utils.ReadTable[EntityMBattleNpcDeck]("m_battle_npc_deck")
	if err != nil {
		return nil, fmt.Errorf("load battle npc deck table: %w", err)
	}

	npcDropCategories, err := utils.ReadTable[EntityMBattleNpcDeckCharacterDropCategory]("m_battle_npc_deck_character_drop_category")
	if err != nil {
		return nil, fmt.Errorf("load battle npc drop category table: %w", err)
	}

	rentalDecks, err := utils.ReadTable[EntityMBattleRentalDeck]("m_battle_rental_deck")
	if err != nil {
		return nil, fmt.Errorf("load battle rental deck table: %w", err)
	}

	tutorialUnlockConds, err := utils.ReadTable[EntityMTutorialUnlockCondition]("m_tutorial_unlock_condition")
	if err != nil {
		return nil, fmt.Errorf("load tutorial unlock condition table: %w", err)
	}

	battleOnlyTargetSceneByQuestId := make(map[int32]int32)
	for _, scene := range scenes {
		if scene.IsBattleOnlyTarget {
			if _, exists := battleOnlyTargetSceneByQuestId[scene.QuestId]; !exists {
				battleOnlyTargetSceneByQuestId[scene.QuestId] = scene.QuestSceneId
			}
		}
	}

	paramMapRows, err := LoadParameterMap()
	if err != nil {
		return nil, err
	}

	userLevels, err := utils.ReadTable[EntityMUserLevel]("m_user_level")
	if err != nil {
		return nil, fmt.Errorf("load user level table: %w", err)
	}
	maxStaminaByLevel := make(map[int32]int32, len(userLevels))
	for _, ul := range userLevels {
		maxStaminaByLevel[ul.UserLevel] = ul.MaxStamina
	}

	funcResolver, err := LoadFunctionResolver()
	if err != nil {
		return nil, fmt.Errorf("load function resolver: %w", err)
	}

	costumeExpByRarity := make(map[int32][]int32, len(costumeRarities))
	costumeMaxLevelByRarity := make(map[int32]NumericalFunc, len(costumeRarities))
	for _, r := range costumeRarities {
		if _, ok := costumeExpByRarity[r.RarityType]; !ok {
			costumeExpByRarity[r.RarityType] = BuildExpThresholds(paramMapRows, r.RequiredExpForLevelUpNumericalParameterMapId)
		}
		if _, ok := costumeMaxLevelByRarity[r.RarityType]; !ok {
			if f, found := funcResolver.Resolve(r.MaxLevelNumericalFunctionId); found {
				costumeMaxLevelByRarity[r.RarityType] = f
			}
		}
	}

	costumeById := make(map[int32]EntityMCostume, len(costumeMasters))
	for _, cm := range costumeMasters {
		costumeById[cm.CostumeId] = cm
	}

	costumeEnhancedRows, err := utils.ReadTable[EntityMCostumeEnhanced]("m_costume_enhanced")
	if err != nil {
		return nil, fmt.Errorf("load costume enhanced table: %w", err)
	}
	costumeEnhancedById := make(map[int32]EntityMCostumeEnhanced, len(costumeEnhancedRows))
	for _, r := range costumeEnhancedRows {
		costumeEnhancedById[r.CostumeEnhancedId] = r
	}

	companionEnhancedRows, err := utils.ReadTable[EntityMCompanionEnhanced]("m_companion_enhanced")
	if err != nil {
		return nil, fmt.Errorf("load companion enhanced table: %w", err)
	}
	companionEnhancedById := make(map[int32]EntityMCompanionEnhanced, len(companionEnhancedRows))
	for _, r := range companionEnhancedRows {
		companionEnhancedById[r.CompanionEnhancedId] = r
	}

	weaponById := make(map[int32]EntityMWeapon, len(weapons))
	for _, w := range weapons {
		weaponById[w.WeaponId] = w
	}

	skillSlots := make(map[int32][]int32)
	for _, row := range weaponSkillGroups {
		skillSlots[row.WeaponSkillGroupId] = append(skillSlots[row.WeaponSkillGroupId], row.SlotNumber)
	}
	abilitySlots := make(map[int32][]int32)
	for _, row := range weaponAbilityGroups {
		abilitySlots[row.WeaponAbilityGroupId] = append(abilitySlots[row.WeaponAbilityGroupId], row.SlotNumber)
	}

	sceneById := make(map[int32]EntityMQuestScene, len(scenes))
	sceneIdsByQuestId := make(map[int32][]int32)
	for _, scene := range scenes {
		sceneById[scene.QuestSceneId] = scene
		sceneIdsByQuestId[scene.QuestId] = append(sceneIdsByQuestId[scene.QuestId], scene.QuestSceneId)
	}

	missionById := make(map[int32]EntityMQuestMission, len(missions))
	for _, mission := range missions {
		missionById[mission.QuestMissionId] = mission
	}

	missionConditionValuesByGroupId := make(map[int32][]int32)
	for _, row := range missionValueRows {
		missionConditionValuesByGroupId[row.QuestMissionConditionValueGroupId] = append(
			missionConditionValuesByGroupId[row.QuestMissionConditionValueGroupId], row.ConditionValue)
	}

	questById := make(map[int32]EntityMQuest, len(quests))
	for _, quest := range quests {
		questById[quest.QuestId] = quest
	}

	missionIdsByGroupId := make(map[int32][]int32, len(missionGroups))
	for _, mg := range missionGroups {
		missionIdsByGroupId[mg.QuestMissionGroupId] = append(
			missionIdsByGroupId[mg.QuestMissionGroupId], mg.QuestMissionId)
	}
	missionIdsByQuestId := make(map[int32][]int32)
	invisibleMissionIdsByQuestId := make(map[int32][]int32)
	for questId, quest := range questById {
		if missionIds := missionIdsByGroupId[quest.QuestMissionGroupId]; len(missionIds) > 0 {
			missionIdsByQuestId[questId] = append([]int32(nil), missionIds...)
		}
		if missionIds := missionIdsByGroupId[quest.InvisibleQuestMissionGroupId]; len(missionIds) > 0 {
			invisibleMissionIdsByQuestId[questId] = append([]int32(nil), missionIds...)
		}
	}

	chapterBySequenceId := make(map[int32]EntityMMainQuestChapter, len(chapters))
	for _, chapter := range chapters {
		chapterBySequenceId[chapter.MainQuestSequenceGroupId] = chapter
	}
	routeIdByQuestId := make(map[int32]int32)
	for _, sequence := range sequences {
		if chapter, ok := chapterBySequenceId[sequence.MainQuestSequenceId]; ok {
			routeIdByQuestId[sequence.QuestId] = chapter.MainQuestRouteId
		}
	}

	sequenceGroups, err := utils.ReadTable[EntityMMainQuestSequenceGroup]("m_main_quest_sequence_group")
	if err != nil {
		return nil, fmt.Errorf("load main quest sequence group table: %w", err)
	}
	questIdsBySequenceId := make(map[int32][]int32)
	for _, sequence := range sequences {
		questIdsBySequenceId[sequence.MainQuestSequenceId] = append(questIdsBySequenceId[sequence.MainQuestSequenceId], sequence.QuestId)
	}
	sequenceGroupsByGroupId := make(map[int32][]EntityMMainQuestSequenceGroup)
	for _, row := range sequenceGroups {
		sequenceGroupsByGroupId[row.MainQuestSequenceGroupId] = append(sequenceGroupsByGroupId[row.MainQuestSequenceGroupId], row)
	}
	mainQuestChapterIdByQuestId := make(map[int32]int32)
	mainQuestDifficultyByQuestId := make(map[int32]int32)
	for _, chapter := range chapters {
		for _, row := range sequenceGroupsByGroupId[chapter.MainQuestSequenceGroupId] {
			for _, questId := range questIdsBySequenceId[row.MainQuestSequenceId] {
				mainQuestChapterIdByQuestId[questId] = chapter.MainQuestChapterId
				mainQuestDifficultyByQuestId[questId] = row.DifficultyType
			}
		}
	}

	eventChapters, err := utils.ReadTable[EntityMEventQuestChapter]("m_event_quest_chapter")
	if err != nil {
		return nil, fmt.Errorf("load event quest chapter table: %w", err)
	}
	eventQuestTypeByChapterId := make(map[int32]int32, len(eventChapters))
	for _, ec := range eventChapters {
		eventQuestTypeByChapterId[ec.EventQuestChapterId] = ec.EventQuestType
	}

	eventSequenceGroups, err := utils.ReadTable[EntityMEventQuestSequenceGroup]("m_event_quest_sequence_group")
	if err != nil {
		return nil, fmt.Errorf("load event quest sequence group table: %w", err)
	}
	eventSequences, err := utils.ReadTable[EntityMEventQuestSequence]("m_event_quest_sequence")
	if err != nil {
		return nil, fmt.Errorf("load event quest sequence table: %w", err)
	}
	eventSequenceIdsByGroupId := make(map[int32][]int32, len(eventSequenceGroups))
	for _, g := range eventSequenceGroups {
		eventSequenceIdsByGroupId[g.EventQuestSequenceGroupId] = append(eventSequenceIdsByGroupId[g.EventQuestSequenceGroupId], g.EventQuestSequenceId)
	}
	eventSequencesById := make(map[int32][]EntityMEventQuestSequence, len(eventSequences))
	for _, seq := range eventSequences {
		eventSequencesById[seq.EventQuestSequenceId] = append(eventSequencesById[seq.EventQuestSequenceId], seq)
	}
	dungeonFloorByQuestId := make(map[int32]int32)
	for _, ec := range eventChapters {
		if model.EventQuestType(ec.EventQuestType) != model.EventQuestTypeDungeon {
			continue
		}
		for _, sequenceId := range eventSequenceIdsByGroupId[ec.EventQuestSequenceGroupId] {
			for _, seq := range eventSequencesById[sequenceId] {
				dungeonFloorByQuestId[seq.QuestId] = seq.SortOrder
			}
		}
	}

	sortedChapters := make([]EntityMMainQuestChapter, len(chapters))
	copy(sortedChapters, chapters)
	sort.Slice(sortedChapters, func(i, j int) bool {
		return sortedChapters[i].SortOrder < sortedChapters[j].SortOrder
	})
	sequencesByGroupId := make(map[int32][]EntityMMainQuestSequence)
	for _, seq := range sequences {
		sequencesByGroupId[seq.MainQuestSequenceId] = append(sequencesByGroupId[seq.MainQuestSequenceId], seq)
	}
	var orderedQuestIds []int32
	for _, chapter := range sortedChapters {
		for _, seq := range sequencesByGroupId[chapter.MainQuestSequenceGroupId] {
			orderedQuestIds = append(orderedQuestIds, seq.QuestId)
		}
	}

	chapterLastSceneByQuestId := make(map[int32]int32)
	for _, chapter := range sortedChapters {
		seqs := sequencesByGroupId[chapter.MainQuestSequenceGroupId]
		var chapterLastScene int32
		for i := len(seqs) - 1; i >= 0; i-- {
			if sids := sceneIdsByQuestId[seqs[i].QuestId]; len(sids) > 0 {
				chapterLastScene = sids[len(sids)-1]
				break
			}
		}
		if chapterLastScene != 0 {
			for _, seq := range seqs {
				chapterLastSceneByQuestId[seq.QuestId] = chapterLastScene
			}
		}
	}

	firstClearRewardsByGroupId := make(map[int32][]EntityMQuestFirstClearRewardGroup, len(firstClearRewards))
	for _, reward := range firstClearRewards {
		firstClearRewardsByGroupId[reward.QuestFirstClearRewardGroupId] = append(
			firstClearRewardsByGroupId[reward.QuestFirstClearRewardGroupId], reward)
	}

	replayFlowRewardsByGroupId := make(map[int32][]EntityMQuestReplayFlowRewardGroup, len(replayFlowRewards))
	for _, reward := range replayFlowRewards {
		replayFlowRewardsByGroupId[reward.QuestReplayFlowRewardGroupId] = append(
			replayFlowRewardsByGroupId[reward.QuestReplayFlowRewardGroupId], reward)
	}

	firstClearRewardSwitchesByQuestId := make(map[int32][]EntityMQuestFirstClearRewardSwitch, len(firstClearSwitches))
	for _, switchRow := range firstClearSwitches {
		firstClearRewardSwitchesByQuestId[switchRow.QuestId] = append(
			firstClearRewardSwitchesByQuestId[switchRow.QuestId], switchRow)
	}

	missionRewardsByMissionId := make(map[int32][]EntityMQuestMissionReward, len(missionRewards))
	for _, reward := range missionRewards {
		missionRewardsByMissionId[reward.QuestMissionRewardId] = append(
			missionRewardsByMissionId[reward.QuestMissionRewardId], reward)
	}

	weaponIdsByReleaseConditionGroupId := make(map[int32][]int32)
	for _, w := range weaponById {
		if w.WeaponStoryReleaseConditionGroupId != 0 {
			weaponIdsByReleaseConditionGroupId[w.WeaponStoryReleaseConditionGroupId] = append(
				weaponIdsByReleaseConditionGroupId[w.WeaponStoryReleaseConditionGroupId], w.WeaponId)
		}
	}

	releaseConditionsByGroupId := make(map[int32][]EntityMWeaponStoryReleaseConditionGroup)
	for _, c := range releaseConditions {
		releaseConditionsByGroupId[c.WeaponStoryReleaseConditionGroupId] = append(
			releaseConditionsByGroupId[c.WeaponStoryReleaseConditionGroupId], c)
	}

	sceneGrantsBySceneId := make(map[int32][]EntityMUserQuestSceneGrantPossession)
	for _, sg := range sceneGrants {
		sceneGrantsBySceneId[sg.QuestSceneId] = append(sceneGrantsBySceneId[sg.QuestSceneId], sg)
	}

	battleDropRewardById := make(map[int32]EntityMBattleDropReward, len(battleDropRewards))
	for _, bdr := range battleDropRewards {
		battleDropRewardById[bdr.BattleDropRewardId] = bdr
	}

	partsRunByDropRewardId := buildPartsRuns(battleDropRewards, partsCatalog)

	pickupRewardIdsByGroupId := make(map[int32][]int32)
	for _, pg := range pickupRewardGroups {
		pickupRewardIdsByGroupId[pg.QuestPickupRewardGroupId] = append(
			pickupRewardIdsByGroupId[pg.QuestPickupRewardGroupId], pg.BattleDropRewardId)
	}

	battleGroupBySceneId := make(map[int32]int32, len(sceneBattles))
	for _, sb := range sceneBattles {
		battleGroupBySceneId[sb.QuestSceneId] = sb.BattleGroupId
	}

	battleIdsByGroupId := make(map[int32][]int32)
	for _, bg := range battleGroups {
		battleIdsByGroupId[bg.BattleGroupId] = append(battleIdsByGroupId[bg.BattleGroupId], bg.BattleId)
	}

	type npcDeckKey struct {
		BattleNpcId         int64
		DeckType            int32
		BattleNpcDeckNumber int32
	}
	npcDeckByKey := make(map[npcDeckKey]EntityMBattleNpcDeck, len(npcDecks))
	for _, d := range npcDecks {
		npcDeckByKey[npcDeckKey{d.BattleNpcId, d.DeckType, d.BattleNpcDeckNumber}] = d
	}

	battleByIdMap := make(map[int32]EntityMBattle, len(battles))
	for _, b := range battles {
		battleByIdMap[b.BattleId] = b
	}

	type dropCatKey struct {
		BattleNpcId int64
		Uuid        string
	}
	dropCategoryByKey := make(map[dropCatKey]int32, len(npcDropCategories))
	for _, dc := range npcDropCategories {
		dropCategoryByKey[dropCatKey{dc.BattleNpcId, dc.BattleNpcDeckCharacterUuid}] = dc.BattleDropCategoryId
	}

	battleDropsByQuestId := make(map[int32][]BattleDropInfo)
	for questId := range questById {
		sids := sceneIdsByQuestId[questId]
		seen := make(map[BattleDropInfo]bool)
		var drops []BattleDropInfo
		for _, sceneId := range sids {
			groupId, ok := battleGroupBySceneId[sceneId]
			if !ok {
				continue
			}
			for _, battleId := range battleIdsByGroupId[groupId] {
				b, ok := battleByIdMap[battleId]
				if !ok {
					continue
				}
				dk := npcDeckKey{b.BattleNpcId, b.DeckType, b.BattleNpcDeckNumber}
				deck, ok := npcDeckByKey[dk]
				if !ok {
					continue
				}
				for _, uuid := range []string{deck.BattleNpcDeckCharacterUuid01, deck.BattleNpcDeckCharacterUuid02, deck.BattleNpcDeckCharacterUuid03} {
					if uuid == "" {
						continue
					}
					catId, ok := dropCategoryByKey[dropCatKey{b.BattleNpcId, uuid}]
					if !ok {
						continue
					}
					info := BattleDropInfo{QuestSceneId: sceneId, BattleDropCategoryId: catId}
					if !seen[info] {
						seen[info] = true
						drops = append(drops, info)
					}
				}
			}
		}
		if len(drops) > 0 {
			battleDropsByQuestId[questId] = drops
		}
	}

	rentalBattleGroups := make(map[int32]bool, len(rentalDecks))
	for _, rd := range rentalDecks {
		rentalBattleGroups[rd.BattleGroupId] = true
	}
	rentalQuestIds := rentalQuestIdsByFirstFieldScene(scenes, battleGroupBySceneId, rentalBattleGroups)

	questBonus, err := loadQuestBonusCatalog()
	if err != nil {
		return nil, err
	}

	guerrillaFreeOpens, err := utils.ReadTable[EntityMEventQuestGuerrillaFreeOpen]("m_event_quest_guerrilla_free_open")
	if err != nil {
		return nil, fmt.Errorf("load guerrilla free open table: %w", err)
	}

	dailyQuests, err := loadDailyQuestCatalog()
	if err != nil {
		return nil, err
	}

	return &QuestCatalog{
		GuerrillaFreeOpens:                 guerrillaFreeOpens,
		DailyQuests:                        dailyQuests,
		SceneById:                          sceneById,
		MissionById:                        missionById,
		QuestById:                          questById,
		MissionIdsByQuestId:                missionIdsByQuestId,
		InvisibleMissionIdsByQuestId:       invisibleMissionIdsByQuestId,
		MissionConditionValuesByGroupId:    missionConditionValuesByGroupId,
		RouteIdByQuestId:                   routeIdByQuestId,
		SceneIdsByQuestId:                  sceneIdsByQuestId,
		OrderedQuestIds:                    orderedQuestIds,
		FirstClearRewardsByGroupId:         firstClearRewardsByGroupId,
		FirstClearRewardSwitchesByQuestId:  firstClearRewardSwitchesByQuestId,
		MissionRewardsByMissionId:          missionRewardsByMissionId,
		WeaponIdsByReleaseConditionGroupId: weaponIdsByReleaseConditionGroupId,
		ReleaseConditionsByGroupId:         releaseConditionsByGroupId,
		SceneGrantsBySceneId:               sceneGrantsBySceneId,
		BattleDropRewardById:               battleDropRewardById,
		PickupRewardIdsByGroupId:           pickupRewardIdsByGroupId,
		BattleDropsByQuestId:               battleDropsByQuestId,
		ReplayFlowRewardsByGroupId:         replayFlowRewardsByGroupId,
		SceneChoiceEffectIdByKey:           sceneChoiceEffectIdByKey,
		SceneChoiceGroupingIdByEffectId:    sceneChoiceGroupingIdByEffectId,
		RentalQuestIds:                     rentalQuestIds,
		TutorialUnlockConditions:           tutorialUnlockConds,
		ChapterLastSceneByQuestId:          chapterLastSceneByQuestId,
		SeasonIdByRouteId:                  seasonIdByRouteId,
		RoutesBySeason:                     routesBySeason,
		RouteCompletionQuestId:             routeCompletionQuestId,
		BattleOnlyTargetSceneByQuestId:     battleOnlyTargetSceneByQuestId,
		MainQuestChapterIdByQuestId:        mainQuestChapterIdByQuestId,
		MainQuestDifficultyByQuestId:       mainQuestDifficultyByQuestId,
		EventQuestTypeByChapterId:          eventQuestTypeByChapterId,
		PartsRunByDropRewardId:             partsRunByDropRewardId,
		DungeonFloorByQuestId:              dungeonFloorByQuestId,
		QuestBonus:                         questBonus,

		UserExpThresholds:       BuildExpThresholds(paramMapRows, 1),
		CharacterExpThresholds:  BuildExpThresholds(paramMapRows, 31),
		CostumeExpByRarity:      costumeExpByRarity,
		CostumeMaxLevelByRarity: costumeMaxLevelByRarity,
		MaxStaminaByLevel:       maxStaminaByLevel,

		CostumeById:           costumeById,
		WeaponById:            weaponById,
		CostumeEnhancedById:   costumeEnhancedById,
		CompanionEnhancedById: companionEnhancedById,

		WeaponSkillSlots:   skillSlots,
		WeaponAbilitySlots: abilitySlots,

		PartsCatalog: partsCatalog,
	}, nil
}

func (q *QuestCatalog) BattleOnlyTargetSceneIdFor(questId int32) (int32, bool) {
	v, ok := q.BattleOnlyTargetSceneByQuestId[questId]
	return v, ok
}

func buildPartsRuns(rewards []EntityMBattleDropReward, parts *PartsCatalog) map[int32][]int32 {
	var partsRewards []EntityMBattleDropReward
	for _, r := range rewards {
		if model.PossessionType(r.PossessionType) == model.PossessionTypeParts {
			partsRewards = append(partsRewards, r)
		}
	}
	sort.Slice(partsRewards, func(i, j int) bool { return partsRewards[i].BattleDropRewardId < partsRewards[j].BattleDropRewardId })

	sameRun := func(prev, cur EntityMBattleDropReward) bool {
		p, c := parts.PartsById[prev.PossessionId], parts.PartsById[cur.PossessionId]

		return cur.BattleDropRewardId == prev.BattleDropRewardId+1 &&
			parts.PartsSeriesByGroupId[p.PartsGroupId] == parts.PartsSeriesByGroupId[c.PartsGroupId] &&
			p.RarityType == c.RarityType &&
			p.PartsInitialLotteryId == c.PartsInitialLotteryId
	}

	runByDropRewardId := make(map[int32][]int32, len(partsRewards))
	for start := 0; start < len(partsRewards); {
		end := start + 1
		for end < len(partsRewards) && sameRun(partsRewards[end-1], partsRewards[end]) {
			end++
		}

		run := make([]int32, 0, end-start)
		for _, r := range partsRewards[start:end] {
			run = append(run, r.PossessionId)
		}
		for _, r := range partsRewards[start:end] {
			runByDropRewardId[r.BattleDropRewardId] = run
		}

		start = end
	}

	return runByDropRewardId
}

func (c *QuestCatalog) GuerrillaFreeOpenAt(nowMillis int64) (EntityMEventQuestGuerrillaFreeOpen, bool) {
	for _, row := range c.GuerrillaFreeOpens {
		if nowMillis >= row.StartDatetime && nowMillis < row.EndDatetime {
			return row, true
		}
	}

	return EntityMEventQuestGuerrillaFreeOpen{}, false
}

// The client's IsRentalDeck looks only at the quest's first field scene (lowest scene id); a later battle with an NPC deck does not lock the deck screen.
func rentalQuestIdsByFirstFieldScene(scenes []EntityMQuestScene, battleGroupBySceneId map[int32]int32, rentalBattleGroups map[int32]bool) map[int32]bool {
	firstFieldSceneId := make(map[int32]int32)
	for _, scene := range scenes {
		if model.QuestSceneType(scene.QuestSceneType) != model.QuestSceneTypeField {
			continue
		}

		if first, ok := firstFieldSceneId[scene.QuestId]; !ok || scene.QuestSceneId < first {
			firstFieldSceneId[scene.QuestId] = scene.QuestSceneId
		}
	}

	rentalQuestIds := make(map[int32]bool)
	for questId, sceneId := range firstFieldSceneId {
		if groupId, ok := battleGroupBySceneId[sceneId]; ok && rentalBattleGroups[groupId] {
			rentalQuestIds[questId] = true
		}
	}

	return rentalQuestIds
}
