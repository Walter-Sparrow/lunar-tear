package missionflow

import (
	"math"

	"lunar-tear/server/internal/gametime"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
)

func rise(before, after int32) int32 {
	return max(after-before, 0)
}

func playHistoryRise(v *updateView, types ...model.PlayHistoryType) int32 {
	var total int64
	for _, historyType := range types {
		total += max(v.user.PlayHistory[historyType]-v.before.PlayHistory[historyType], 0)
	}

	return int32(min(total, math.MaxInt32))
}

func countQuestClears(v *updateView, t *target) int32 {
	if t.isLoadout() {
		return countLoadoutClears(v, t)
	}
	if t.hasRule(model.MissionTargetRuleDungeonFloorWithLoadout) {
		return v.countClearsOfDecks(t, func(deckNumber int32) bool { return v.deckMatches(deckNumber, t.Loadout) })
	}

	if t.hasRule(model.MissionTargetRuleQuestWithAllCharacters) {
		return v.countClearsOfDecks(t, func(deckNumber int32) bool { return v.deckHoldsAllCharacters(deckNumber, t.All) })
	}
	if t.hasRule(model.MissionTargetRuleQuestWithoutTutorials) && v.playedAnyTutorial(t.TutorialTypes) {
		return 0
	}

	var total int32
	for questId, quest := range v.user.Quests {
		if t.contains(questId) {
			total += rise(v.before.Quests[questId].ClearCount, quest.ClearCount)
		}
	}

	return total
}

func (v *updateView) playedAnyTutorial(tutorialTypes []model.TutorialType) bool {
	for _, tutorialType := range tutorialTypes {
		if _, played := v.user.Tutorials[int32(tutorialType)]; played {
			return true
		}
	}

	return false
}

func countQuestClearsWithoutSkip(v *updateView, t *target) int32 {
	if t.hasRule(model.MissionTargetRuleQuestWithOnlyLoadout) {
		return v.countClearsOfDecks(t, func(deckNumber int32) bool { return v.deckHoldsOnly(deckNumber, t.Only) })
	}

	return v.countClearsOfDecks(t, func(int32) bool { return true })
}

func countLoadoutClears(v *updateView, t *target) int32 {
	var total int32
	for questId, quest := range v.user.Quests {
		cleared := rise(v.before.Quests[questId].ClearCount, quest.ClearCount)
		if cleared > 0 && v.deckMatches(quest.UserDeckNumber, t) {
			total += cleared
		}
	}

	return total
}

// A skip request carries only skips, so a risen skip counter means every clear in the update was one.
func (v *updateView) countClearsOfDecks(t *target, deckFits func(userDeckNumber int32) bool) int32 {
	if playHistoryRise(v, model.PlayHistoryTypeQuestSkipClears) > 0 {
		return 0
	}

	var total int32
	for questId, quest := range v.user.Quests {
		cleared := rise(v.before.Quests[questId].ClearCount, quest.ClearCount)
		if cleared > 0 && t.contains(questId) && deckFits(quest.UserDeckNumber) {
			total += cleared
		}
	}

	return total
}

func (v *updateView) deckMatches(userDeckNumber int32, t *target) bool {
	for _, slot := range store.ReadDeckSlots(v.user, model.DeckTypeQuest, userDeckNumber) {
		if costume, owned := v.user.Costumes[slot.UserCostumeUuid]; owned && v.cat.inLoadout(costume.CostumeId, t) {
			return true
		}
	}

	return false
}

func (v *updateView) deckHoldsOnly(userDeckNumber int32, t *target) bool {
	var held bool
	for _, slot := range store.ReadDeckSlots(v.user, model.DeckTypeQuest, userDeckNumber) {
		costume, owned := v.user.Costumes[slot.UserCostumeUuid]
		if !owned {
			continue
		}
		if !v.cat.inLoadout(costume.CostumeId, t) {
			return false
		}

		held = true
	}

	return held
}

func (v *updateView) deckHoldsAllCharacters(userDeckNumber int32, required *target) bool {
	held := make(map[int32]struct{})
	for _, slot := range store.ReadDeckSlots(v.user, model.DeckTypeQuest, userDeckNumber) {
		if costume, owned := v.user.Costumes[slot.UserCostumeUuid]; owned {
			held[v.cat.costumeChars[costume.CostumeId]] = struct{}{}
		}
	}

	for _, characterId := range required.Ids {
		if _, ok := held[characterId]; !ok {
			return false
		}
	}

	return true
}

func (c *Catalog) inLoadout(costumeId int32, t *target) bool {
	return t.contains(c.loadoutIdOf(costumeId, t))
}

func (c *Catalog) loadoutIdOf(costumeId int32, t *target) int32 {
	if t.Domain == model.MissionTargetDomainLoadoutCharacter {
		return c.costumeChars[costumeId]
	}

	return costumeId
}

func countBossDefeats(v *updateView, _ *target) int32 {
	var total int64
	for questId, quest := range v.user.Quests {
		total += int64(rise(v.before.Quests[questId].ClearCount, quest.ClearCount)) * int64(v.cat.questBosses[questId])
	}

	return int32(min(total, int64(math.MaxInt32)))
}

func countRetiredBattles(v *updateView, _ *target) int32 {
	return playHistoryRise(v, model.PlayHistoryTypeQuestBattlesRetired)
}

func countMamaTaps(v *updateView, _ *target) int32 {
	return playHistoryRise(v, model.PlayHistoryTypeMamaTaps)
}

func countWizardsDefeated(v *updateView, _ *target) int32 {
	return playHistoryRise(v, model.PlayHistoryTypeWizardsDefeated)
}

func countKarmaSlotUnlocks(v *updateView, _ *target) int32 {
	var total int32
	for key := range v.user.CostumeLotteryEffects {
		if _, existed := v.before.CostumeLotteryEffects[key]; !existed {
			total++
		}
	}

	return total
}

func countKarmaDraws(v *updateView, _ *target) int32 {
	var total int32
	for key, effect := range v.user.CostumeLotteryEffects {
		if previous, existed := v.before.CostumeLotteryEffects[key]; existed && previous.OddsNumber == 0 && effect.OddsNumber != 0 {
			total++
		}
	}

	for uuid, pending := range v.user.CostumeLotteryEffectPending {
		if previous, existed := v.before.CostumeLotteryEffectPending[uuid]; !existed || previous.LatestVersion != pending.LatestVersion {
			total++
		}
	}

	return total
}

func countQuestStamina(v *updateView, _ *target) int32 {
	var total int64
	for questId, quest := range v.user.Quests {
		total += int64(rise(v.before.Quests[questId].ClearCount, quest.ClearCount)) * int64(v.cat.questStamina[questId])
	}

	return int32(min(total, int64(math.MaxInt32)))
}

func countWeaponLimitBreaks(v *updateView, t *target) int32 {
	var total int32
	for uuid, weapon := range v.user.Weapons {
		if previous, existed := v.before.Weapons[uuid]; existed && t.contains(weapon.WeaponId) {
			total += rise(previous.LimitBreakCount, weapon.LimitBreakCount)
		}
	}

	return total
}

func countCostumeLimitBreaks(v *updateView, t *target) int32 {
	var total int32
	for uuid, costume := range v.user.Costumes {
		if previous, existed := v.before.Costumes[uuid]; existed && t.contains(costume.CostumeId) {
			total += rise(previous.LimitBreakCount, costume.LimitBreakCount)
		}
	}

	return total
}

func countWeaponSkillRises(v *updateView, t *target) int32 {
	var total int32
	for uuid, skills := range v.user.WeaponSkills {
		weapon, owned := v.user.Weapons[uuid]
		if !owned || !t.contains(weapon.WeaponId) {
			continue
		}

		levelBySlot := make(map[int32]int32, len(v.before.WeaponSkills[uuid]))
		for _, previous := range v.before.WeaponSkills[uuid] {
			levelBySlot[previous.SlotNumber] = previous.Level
		}

		for _, skill := range skills {
			if previous, existed := levelBySlot[skill.SlotNumber]; existed {
				total += rise(previous, skill.Level)
			}
		}
	}

	return total
}

func countCostumeActiveSkillRises(v *updateView, t *target) int32 {
	var total int32
	for uuid, skill := range v.user.CostumeActiveSkills {
		costume, owned := v.user.Costumes[uuid]
		previous, existed := v.before.CostumeActiveSkills[uuid]
		if owned && existed && t.contains(costume.CostumeId) {
			total += rise(previous.Level, skill.Level)
		}
	}

	return total
}

func countCostumeAwakens(v *updateView, t *target) int32 {
	var total int32
	for uuid, costume := range v.user.Costumes {
		if previous, existed := v.before.Costumes[uuid]; existed && t.contains(costume.CostumeId) {
			total += rise(previous.AwakenCount, costume.AwakenCount)
		}
	}

	return total
}

func countWeaponAwakens(v *updateView, _ *target) int32 {
	var total int32
	for uuid := range v.user.WeaponAwakens {
		if _, awoken := v.before.WeaponAwakens[uuid]; !awoken {
			total++
		}
	}

	return total
}

func countWeaponEvolutions(v *updateView, t *target) int32 {
	var total int32
	for uuid, weapon := range v.user.Weapons {
		if previous, existed := v.before.Weapons[uuid]; existed && isEvolution(previous, weapon, t) {
			total++
		}
	}

	return total
}

func isEvolution(before, after store.WeaponState, t *target) bool {
	return before.WeaponId != after.WeaponId && (t.contains(before.WeaponId) || t.contains(after.WeaponId))
}

func pvpConcluded(v *updateView) bool {
	return v.user.PvpStatus.WinStreakCountUpdateDatetime > v.before.PvpStatus.WinStreakCountUpdateDatetime
}

func pvpWon(v *updateView) bool {
	return v.user.PvpStatus.WinStreakCount > 0
}

func countPvpMatches(v *updateView, _ *target) int32 {
	if pvpConcluded(v) {
		return 1
	}

	return 0
}

func countPvpWins(v *updateView, _ *target) int32 {
	if pvpConcluded(v) && pvpWon(v) {
		return 1
	}

	return 0
}

func countExploreGames(v *updateView, t *target) int32 {
	if t != nil {
		return countExploreRuns(v, t)
	}

	return playHistoryRise(v, model.PlayHistoryTypeShootingGames, model.PlayHistoryTypeExplorationTwoGames)
}

func countExploreRuns(v *updateView, t *target) int32 {
	run := v.user.LatestExploreRun
	if run.FinishDatetime == v.before.LatestExploreRun.FinishDatetime || !t.contains(run.ExploreId) {
		return 0
	}

	return 1
}

func countPartyEliminations(v *updateView, _ *target) int32 {
	return playHistoryRise(v, model.PlayHistoryTypePartyEliminated)
}

func countWalkedDistance(v *updateView, _ *target) int32 {
	return playHistoryRise(v, model.PlayHistoryTypeDistanceWalked)
}

func countLoginRises(v *updateView, _ *target) int32 {
	return rise(v.before.Login.TotalLoginCount, v.user.Login.TotalLoginCount)
}

func countCheersSent(v *updateView, _ *target) int32 {
	return playHistoryRise(v, model.PlayHistoryTypeCheersSent)
}

func countBigHuntPlays(v *updateView, _ *target) int32 {
	var total int32
	for bossQuestId, status := range v.user.BigHuntStatuses {
		previous := v.before.BigHuntStatuses[bossQuestId]
		if status.LatestChallengeDatetime <= previous.LatestChallengeDatetime {
			continue
		}

		attemptsBefore := previous.DailyChallengeCount
		if previous.LatestChallengeDatetime < gametime.StartOfDayMillisAt(status.LatestChallengeDatetime) {
			attemptsBefore = 0
		}

		total += rise(attemptsBefore, status.DailyChallengeCount)
	}

	return total
}

func countBigHuntKnockDowns(v *updateView, _ *target) int32 {
	run, finished := v.finishedBigHuntRun()
	if !finished {
		return 0
	}

	return run.KnockDownCount
}

func countEnhanceRequests(historyType model.PlayHistoryType) func(*updateView, *target) int32 {
	return func(v *updateView, _ *target) int32 {
		if playHistoryRise(v, historyType) > 0 {
			return 1
		}

		return 0
	}
}

func countCompanionEnhances(v *updateView, _ *target) int32 {
	return playHistoryRise(v, model.PlayHistoryTypeCompanionsEnhanced)
}

func countPartsEnhances(v *updateView, _ *target) int32 {
	if v.user.ConsumableItems[v.cat.goldItemId] >= v.before.ConsumableItems[v.cat.goldItemId] {
		return 0
	}

	var total int32
	for uuid, part := range v.user.Parts {
		if previous, existed := v.before.Parts[uuid]; existed && part.LatestVersion != previous.LatestVersion {
			total++
		}
	}

	return total
}

func countShopPurchases(v *updateView, t *target) int32 {
	var total int32
	for shopItemId, item := range v.user.ShopItems {
		if t.contains(shopItemId) {
			total += rise(v.boughtCountBefore(shopItemId, item), item.BoughtCount)
		}
	}

	return total
}

func countGachaDraws(v *updateView, t *target) int32 {
	var total int32
	for gachaId, banner := range v.user.Gacha.BannerStates {
		if t.contains(gachaId) {
			total += rise(v.before.Gacha.BannerStates[gachaId].DrawCount, banner.DrawCount)
		}
	}

	return total
}

func (v *updateView) boughtCountBefore(shopItemId int32, item store.UserShopItemState) int32 {
	previous := v.before.ShopItems[shopItemId]
	if item.LatestBoughtCountChangedDatetime == previous.LatestBoughtCountChangedDatetime {
		return previous.BoughtCount
	}

	if stock, limited := v.cat.shopStock[shopItemId]; limited && stock.Expired(previous.BoughtCount, previous.LatestBoughtCountChangedDatetime, v.nowMillis) {
		return 0
	}

	return previous.BoughtCount
}
