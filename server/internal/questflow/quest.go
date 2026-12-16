package questflow

import (
	"fmt"
	"log"
	"math"

	"lunar-tear/server/internal/campaign"
	"lunar-tear/server/internal/gametime"
	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
)

func recordClears(state store.UserQuestState, count int32, nowMillis int64) store.UserQuestState {
	if state.LastClearDatetime < gametime.StartOfDayMillisAt(nowMillis) {
		state.DailyClearCount = 0
	}

	state.ClearCount += count
	state.DailyClearCount += count
	state.LastClearDatetime = nowMillis

	return state
}

func (h *QuestHandler) initQuestState(user *store.UserState, questId int32) {
	quest := user.Quests[questId]
	quest.QuestId = questId
	user.Quests[questId] = quest

	for _, missionId := range h.MissionIdsByQuestId[questId] {
		key := store.QuestMissionKey{QuestId: questId, QuestMissionId: missionId}
		mission := user.QuestMissions[key]
		mission.QuestId = questId
		mission.QuestMissionId = missionId
		user.QuestMissions[key] = mission
	}
}

func isMainQuestPlayable(quest masterdata.EntityMQuest) bool {
	if quest.IsRunInTheBackground {
		// A background quest is still actively played — and must NOT be
		// auto-cleared on start — when it carries battle content (a non-zero
		// recommended deck power, e.g. quests 500/515/30515). Pure cutscene
		// background quests have RecommendedDeckPower == 0.
		return quest.RecommendedDeckPower > 0
	}
	return quest.IsCountedAsQuest
}

func (h *QuestHandler) clearQuestMissions(user *store.UserState, questId int32, nowMillis int64) {
	for _, missionId := range h.MissionIdsByQuestId[questId] {
		key := store.QuestMissionKey{QuestId: questId, QuestMissionId: missionId}
		mission := user.QuestMissions[key]
		mission.IsClear = true
		mission.ProgressValue = 1
		mission.LatestClearDatetime = nowMillis
		user.QuestMissions[key] = mission
	}
}

func (h *QuestHandler) HandleQuestStart(user *store.UserState, questId int32, isBattleOnly, isMainFlow bool, userDeckNumber int32, nowMillis int64) {
	h.handleQuestStartInternal(user, questId, isBattleOnly, isMainFlow, userDeckNumber, false, nowMillis)
}

func (h *QuestHandler) HandleQuestStartReplay(user *store.UserState, questId int32, isBattleOnly bool, userDeckNumber int32, nowMillis int64) {
	h.handleQuestStartInternal(user, questId, isBattleOnly, false, userDeckNumber, true, nowMillis)
}

func (h *QuestHandler) handleQuestStartInternal(user *store.UserState, questId int32, isBattleOnly, isMainFlow bool, userDeckNumber int32, isReplayFlow bool, nowMillis int64) {
	quest, ok := h.QuestById[questId]
	if !ok {
		panic(fmt.Sprintf("unknown questId=%d for HandleQuestStart", questId))
	}

	h.initQuestState(user, questId)
	if quest.Stamina > 0 {
		stamina := h.staminaWithCampaign(user, quest.Stamina, h.targetForMain(questId), nowMillis)
		store.ConsumeStamina(user, stamina, h.MaxStaminaByLevel[user.Status.Level]*1000, nowMillis)
	}

	questState := user.Quests[questId]
	questState.IsBattleOnly = isBattleOnly
	questState.UserDeckNumber = userDeckNumber

	isCleared := questState.QuestStateType == model.UserQuestStateTypeCleared
	isMenuPick := !isReplayFlow && !isMainFlow

	switch {
	case isMenuPick:
		snapshotMainQuestIfNeeded(user)
		sceneId := h.menuPickSceneId(questId, isBattleOnly)
		user.MainQuest.ProgressQuestSceneId = sceneId
		user.MainQuest.ProgressHeadQuestSceneId = sceneId
		user.MainQuest.ProgressQuestFlowType = int32(model.QuestFlowTypeMainFlow)
		user.PortalCageStatus.IsCurrentProgress = false
		user.PortalCageStatus.LatestVersion = nowMillis
		user.SideStoryActiveProgress = store.SideStoryActiveProgress{LatestVersion: nowMillis}
		user.MainQuest.LatestVersion = nowMillis
		log.Printf("[HandleQuestStart] QuestMenuPick quest=%d isBattleOnly=%v scene=%d cleared=%v",
			questId, isBattleOnly, sceneId, isCleared)
		if isCleared {
			questState.LatestStartDatetime = nowMillis
			user.Quests[questId] = questState
			return
		}

	case isReplayFlow:
		user.Quests[questId] = questState
		h.applyReplayStart(user, quest, questId, isBattleOnly, nowMillis)
		return
	}

	if isCleared {
		questState.QuestStateType = model.UserQuestStateTypeActive
		questState.LatestStartDatetime = nowMillis
		user.Quests[questId] = questState
		return
	}

	if isMainQuestPlayable(quest) {
		user.MainQuest.CurrentQuestFlowType = int32(model.QuestFlowTypeMainFlow)
		questState.QuestStateType = model.UserQuestStateTypeActive
		questState.LatestStartDatetime = nowMillis
	} else {
		questState.QuestStateType = model.UserQuestStateTypeCleared
		questState.ClearCount = 1
		questState.DailyClearCount = 1
		questState.LastClearDatetime = nowMillis
		h.registerBeginnerCampaign(user, questId, nowMillis)
		if sceneIds := h.SceneIdsByQuestId[questId]; len(sceneIds) > 0 {
			firstSceneId := sceneIds[0]
			prevSceneId := user.MainQuest.CurrentQuestSceneId
			h.advanceMainFlowScene(user, questId, firstSceneId)
			user.MainQuest.CurrentQuestFlowType = int32(model.QuestFlowTypeMainFlow)
			log.Printf("[HandleQuestStart] background quest %d auto-cleared, scene %d -> %d", questId, prevSceneId, firstSceneId)
		}
	}
	user.Quests[questId] = questState
}

func snapshotMainQuestIfNeeded(user *store.UserState) {
	if user.MainQuest.SavedContext.Active {
		return
	}
	user.MainQuest.SavedContext = store.SavedQuestContext{
		Active:                  true,
		CurrentQuestSceneId:     user.MainQuest.CurrentQuestSceneId,
		HeadQuestSceneId:        user.MainQuest.HeadQuestSceneId,
		CurrentMainQuestRouteId: user.MainQuest.CurrentMainQuestRouteId,
		MainQuestSeasonId:       user.MainQuest.MainQuestSeasonId,
		IsReachedLastQuestScene: user.MainQuest.IsReachedLastQuestScene,
		PortalCageInProgress:    user.PortalCageStatus.IsCurrentProgress,
		CurrentQuestFlowType:    user.MainQuest.CurrentQuestFlowType,
	}
}

func (h *QuestHandler) applyReplayStart(user *store.UserState, quest masterdata.EntityMQuest, questId int32, isBattleOnly bool, nowMillis int64) {
	flowType := h.replayFlowTypeFromQuestId(user, questId)
	if model.IsReplayQuestFlowType(user.MainQuest.CurrentQuestFlowType) {
		flowType = model.QuestFlowType(user.MainQuest.CurrentQuestFlowType)
	}
	user.MainQuest.CurrentQuestFlowType = int32(flowType)
	user.MainQuest.LatestVersion = nowMillis

	questState := user.Quests[questId]
	questState.LatestStartDatetime = nowMillis

	if isMainQuestPlayable(quest) {
		questState.QuestStateType = model.UserQuestStateTypeActive
		user.Quests[questId] = questState
	} else {
		if questState.QuestStateType != model.UserQuestStateTypeCleared {
			questState.QuestStateType = model.UserQuestStateTypeCleared
			questState = recordClears(questState, 1, nowMillis)
		}
		user.Quests[questId] = questState
		if sceneIds := h.SceneIdsByQuestId[questId]; len(sceneIds) > 0 {
			h.advanceReplayFlowScene(user, sceneIds[0])
		}
	}

	log.Printf("[HandleQuestStart] replay quest=%d flowType=%s isBattleOnly=%v playable=%v current=%d head=%d",
		questId, flowType, isBattleOnly, isMainQuestPlayable(quest),
		user.MainQuest.ReplayFlowCurrentQuestSceneId,
		user.MainQuest.ReplayFlowHeadQuestSceneId)
}

func (h *QuestHandler) menuPickSceneId(questId int32, isBattleOnly bool) int32 {
	if isBattleOnly {
		if v, ok := h.BattleOnlyTargetSceneIdFor(questId); ok {
			return v
		}
	}
	if scenes := h.SceneIdsByQuestId[questId]; len(scenes) > 0 {
		return scenes[0]
	}
	return 0
}

func (h *QuestHandler) applyQuestVictory(user *store.UserState, questId int32, target campaign.QuestTarget, outcome *FinishOutcome, nowMillis int64, wasReplay bool) {
	questState := user.Quests[questId]
	h.applyExpAndGoldRewards(user, questId, target, nowMillis)
	if !questState.IsRewardGranted {
		if !wasReplay {
			h.applyFirstClearItemRewards(user, questId, nowMillis)
			outcome.ChangedWeaponStoryIds = append(outcome.ChangedWeaponStoryIds,
				h.grantWeaponStoryUnlocksForQuestScene(user, questId, model.QuestResultTypeHalfResult, nowMillis)...)
			outcome.ChangedWeaponStoryIds = append(outcome.ChangedWeaponStoryIds,
				h.grantWeaponStoryUnlocksForQuestScene(user, questId, model.QuestResultTypeFullResult, nowMillis)...)
		}

		for _, r := range outcome.MissionClearRewards {
			h.applyRewardPossession(user, r.PossessionType, r.PossessionId, r.Count, nowMillis)
		}
		for _, r := range outcome.MissionClearCompleteRewards {
			h.applyRewardPossession(user, r.PossessionType, r.PossessionId, r.Count, nowMillis)
		}
		questState.IsRewardGranted = true
	}
	raritySet, subCountSet := parseAutoSaleRules(user.AutoSaleSettings)
	h.grantDropRewards(user, outcome.DropRewards, raritySet, subCountSet, nowMillis)
	for _, reward := range outcome.ReplayFlowFirstClearRewards {
		h.applyRewardPossession(user, reward.PossessionType, reward.PossessionId, reward.Count, nowMillis)
	}
	if len(outcome.ReplayFlowFirstClearRewards) > 0 {
		user.QuestReplayFlowRewardGroups[h.QuestById[questId].QuestReplayFlowRewardGroupId] = store.QuestReplayFlowRewardGroup{
			ReceiveDatetime: nowMillis,
			LatestVersion:   nowMillis,
		}
	}
	questState.QuestStateType = model.UserQuestStateTypeCleared
	questState = recordClears(questState, 1, nowMillis)
	questState.IsBattleOnly = false
	user.Quests[questId] = questState
	h.registerBeginnerCampaign(user, questId, nowMillis)
}

func (h *QuestHandler) finalizeChainPreviousQuest(user *store.UserState, questId int32, nowMillis int64) {
	if _, ok := h.QuestById[questId]; !ok {
		return
	}
	h.initQuestState(user, questId)
	questState := user.Quests[questId]
	if questState.QuestStateType == model.UserQuestStateTypeCleared {
		return
	}
	if !questState.IsRewardGranted {
		h.applyQuestRewards(user, questId, h.targetForMain(questId), nowMillis)
		questState.IsRewardGranted = true
	}
	questState.QuestStateType = model.UserQuestStateTypeCleared
	questState = recordClears(questState, 1, nowMillis)
	questState.IsBattleOnly = false
	user.Quests[questId] = questState
	h.registerBeginnerCampaign(user, questId, nowMillis)
	h.clearQuestMissions(user, questId, nowMillis)
	log.Printf("[HandleMainQuestSceneProgress] finalized chain-previous quest %d (cleared)", questId)
}

func questStateAfterDefeat(clearCount int32) model.UserQuestStateType {
	if clearCount > 0 {
		return model.UserQuestStateTypeCleared
	}
	return model.UserQuestStateTypeChallenged
}

func settleQuestStateAfterFinish(user *store.UserState, questId int32, isVictory bool) {
	if isVictory {
		return
	}

	qs := user.Quests[questId]
	qs.QuestStateType = questStateAfterDefeat(qs.ClearCount)
	user.Quests[questId] = qs
}

func (h *QuestHandler) HandleQuestFinish(user *store.UserState, questId int32, isRetired, isAnnihilated bool, nowMillis int64) FinishOutcome {
	quest, ok := h.QuestById[questId]
	if !ok {
		panic(fmt.Sprintf("unknown questId=%d for HandleQuestFinish", questId))
	}

	h.initQuestState(user, questId)

	wasReplay := model.IsReplayQuestFlowType(user.MainQuest.CurrentQuestFlowType)
	wasMenuReplay := user.MainQuest.SavedContext.Active

	isVictory := !isRetired && !isAnnihilated

	var outcome FinishOutcome
	if isVictory {
		target := h.targetForMain(questId)
		outcome = h.evaluateFinishOutcome(user, questId, target, wasReplay, nowMillis)
		h.applyQuestVictory(user, questId, target, &outcome, nowMillis, wasReplay)

		// A replay-flow finish must NOT move the MainFlow scene pointer: the
		// finished quest is a replay-variant (30000+) with no chapter, so a
		// replay scene left in CurrentQuestSceneId makes the client world map's
		// CalculatorWorldMap.GetCurrentSeasonId resolve chapter 0 and NRE. The
		// replay's own position is tracked in ReplayFlowCurrentQuestSceneId.
		if isMainQuestPlayable(quest) && !wasMenuReplay && !wasReplay {
			lastSceneId := h.getLastMainFlowSceneId(questId)
			h.advanceMainFlowScene(user, questId, lastSceneId)
		}
	}

	consumed := h.staminaWithCampaign(user, quest.Stamina, h.targetForMain(questId), nowMillis)
	if isRetired && !isAnnihilated && consumed > 1 {
		refund := consumed - 1
		maxMillis := h.MaxStaminaByLevel[user.Status.Level] * 1000
		store.RecoverStamina(user, refund*1000, maxMillis, nowMillis)
	}

	settleQuestStateAfterFinish(user, questId, isVictory)

	user.MainQuest.ProgressQuestSceneId = 0
	user.MainQuest.ProgressHeadQuestSceneId = 0
	if !wasReplay {
		// Keep replay flow types on replay finish so the client's
		// Story.ApplyNewestPlayingScene keeps _isReplayed=true (popup result UI).
		user.MainQuest.ProgressQuestFlowType = 0
		user.MainQuest.CurrentQuestFlowType = int32(model.QuestFlowTypeUnknown)
	}

	if wasMenuReplay {
		ctx := user.MainQuest.SavedContext
		user.MainQuest.CurrentQuestSceneId = ctx.CurrentQuestSceneId
		user.MainQuest.HeadQuestSceneId = ctx.HeadQuestSceneId
		user.MainQuest.CurrentMainQuestRouteId = ctx.CurrentMainQuestRouteId
		user.MainQuest.MainQuestSeasonId = ctx.MainQuestSeasonId
		user.MainQuest.IsReachedLastQuestScene = ctx.IsReachedLastQuestScene
		user.MainQuest.CurrentQuestFlowType = ctx.CurrentQuestFlowType
		user.PortalCageStatus.IsCurrentProgress = ctx.PortalCageInProgress
		user.PortalCageStatus.LatestVersion = nowMillis
		user.MainQuest.SavedContext = store.SavedQuestContext{}
		user.MainQuest.LatestVersion = nowMillis
		log.Printf("[HandleQuestFinish] restored snapshot for quest %d (route=%d season=%d scene=%d head=%d cage=%v flow=%d)",
			questId, ctx.CurrentMainQuestRouteId, ctx.MainQuestSeasonId,
			ctx.CurrentQuestSceneId, ctx.HeadQuestSceneId, ctx.PortalCageInProgress, ctx.CurrentQuestFlowType)
	}

	if isVictory {
		h.clearQuestMissions(user, questId, nowMillis)
	}

	return outcome
}

func (h *QuestHandler) CheckQuestSkip(user *store.UserState, questId int32, questType model.QuestType, chapterId, skipCount int32, nowMillis int64) model.NetworkMessageCode {
	questDef, ok := h.QuestById[questId]
	if !ok || !questDef.IsUsableSkipTicket {
		return model.NetworkMessageCodeProcessFailed
	}

	if skipCount < 1 || skipCount > h.Config.QuestSkipMaxCountAtOnce {
		return model.NetworkMessageCodeProcessFailed
	}

	questState := user.Quests[questId]
	if questState.ClearCount < 1 && questState.QuestStateType != model.UserQuestStateTypeCleared {
		return model.NetworkMessageCodeProcessFailed
	}

	if !store.HasPossession(user, model.PossessionTypeConsumableItem, h.Config.ConsumableItemIdForQuestSkipTicket, skipCount) {
		return model.NetworkMessageCodeProcessFailed
	}

	if questDef.DailyClearableCount != 0 {
		clearedToday := questState.DailyClearCount
		if questState.LastClearDatetime < gametime.StartOfDayMillisAt(nowMillis) {
			clearedToday = 0
		}
		if clearedToday+skipCount > questDef.DailyClearableCount {
			return model.NetworkMessageCodeProcessFailed
		}
	}

	target := h.targetForQuestType(questType, chapterId, questId)
	totalStamina := int64(h.staminaWithCampaign(user, questDef.Stamina, target, nowMillis)) * int64(skipCount)
	if totalStamina > math.MaxInt32 || !store.HasStamina(user, int32(totalStamina), h.MaxStaminaByLevel[user.Status.Level]*1000, nowMillis) {
		return model.NetworkMessageCodeNotEnoughStamina
	}

	return 0
}

func (h *QuestHandler) HandleQuestSkip(user *store.UserState, questId int32, questType model.QuestType, chapterId, userDeckNumber, skipCount int32, nowMillis int64) FinishOutcome {
	questDef, ok := h.QuestById[questId]
	if !ok {
		panic(fmt.Sprintf("unknown questId=%d for HandleQuestSkip", questId))
	}

	target := h.targetForQuestType(questType, chapterId, questId)
	maxMillis := h.MaxStaminaByLevel[user.Status.Level] * 1000
	perSkipStamina := h.staminaWithCampaign(user, questDef.Stamina, target, nowMillis)
	store.ConsumeStamina(user, perSkipStamina*skipCount, maxMillis, nowMillis)

	skipTicketId := h.Config.ConsumableItemIdForQuestSkipTicket
	user.ConsumableItems[skipTicketId] -= skipCount
	raritySet, subCountSet := parseAutoSaleRules(user.AutoSaleSettings)
	gold := h.clearGoldWithCampaign(user, questDef.Gold, target, nowMillis)
	var allDrops []RewardGrant
	for range skipCount {
		drops := h.computeDropRewards(user, questDef, target, userDeckNumber, nowMillis)
		h.grantDropRewards(user, drops, raritySet, subCountSet, nowMillis)
		allDrops = append(allDrops, drops...)

		if gold != 0 {
			user.ConsumableItems[h.Config.ConsumableItemIdForGold] += gold
		}
		h.applyExpRewards(user, questId, userDeckNumber, nowMillis)
	}

	questState := user.Quests[questId]
	questState.UserDeckNumber = userDeckNumber
	questState = recordClears(questState, skipCount, nowMillis)
	user.Quests[questId] = questState

	log.Printf("[HandleQuestSkip] questId=%d skipCount=%d drops=%d gold=%d", questId, skipCount, len(allDrops), gold*skipCount)
	return FinishOutcome{DropRewards: allDrops}
}

func (h *QuestHandler) HandleQuestRestart(user *store.UserState, questId int32, nowMillis int64) {
	questDef, ok := h.QuestById[questId]
	// Only seed CurrentQuestFlowType when it's not already set (initial
	// natural progression). Don't clobber an in-flight ReplayFlow (Map Play
	// resume).
	if ok && isMainQuestPlayable(questDef) && user.MainQuest.CurrentQuestFlowType == 0 {
		user.MainQuest.CurrentQuestFlowType = int32(model.QuestFlowTypeMainFlow)
	}

	quest := user.Quests[questId]
	quest.QuestId = questId
	quest.QuestStateType = model.UserQuestStateTypeActive
	quest.LatestStartDatetime = nowMillis
	user.Quests[questId] = quest

	for _, missionId := range h.MissionIdsByQuestId[questId] {
		key := store.QuestMissionKey{QuestId: questId, QuestMissionId: missionId}
		m := user.QuestMissions[key]
		m.QuestId = questId
		m.QuestMissionId = missionId
		m.IsClear = false
		m.ProgressValue = 0
		m.LatestClearDatetime = 0
		user.QuestMissions[key] = m
	}
}
