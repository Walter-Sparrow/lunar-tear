package missionflow

import (
	"math"
	"slices"

	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
)

type applyMode int

const (
	applySet applyMode = iota
	applyAdd
	applyStreak
)

func (m applyMode) next(current, value int32) int32 {
	switch m {
	case applyAdd:
		return saturatingAdd(current, value)
	case applyStreak:
		if value == 0 {
			return 0
		}

		return saturatingAdd(current, value)
	}

	return value
}

func (m applyMode) floor(current int32) int32 {
	if m == applyStreak {
		return 0
	}

	return current
}

func saturatingAdd(a, b int32) int32 {
	return int32(min(int64(a)+int64(b), math.MaxInt32))
}

type conditionSource struct {
	obtain      func(*updateView, *target) (int32, bool)
	obtainFor   func(*updateView, *servedMission) (int32, bool)
	atGrant     func(*updateView, *target) (int32, bool)
	mode        applyMode
	domains     []model.MissionTargetDomain
	takesTarget bool
	needsTarget bool
}

var conditionSources = map[model.MissionClearConditionType]conditionSource{
	model.MissionClearConditionTypeUserLevel:                         {obtain: fromState(readUserLevel), atGrant: fromState(readUserLevel), mode: applySet},
	model.MissionClearConditionTypeUserLoginByCount:                  {obtain: fromState(readTotalLoginCount), atGrant: fromState(readTotalLoginCount), mode: applySet},
	model.MissionClearConditionTypeMaxDeckPower:                      {obtain: fromState(readMaxDeckPower), atGrant: fromState(readMaxDeckPower), mode: applySet},
	model.MissionClearConditionTypeCostumeMaxLevel:                   {obtain: observeRaised(costumeLevels), atGrant: highestLevel(costumeLevels), mode: applySet, takesTarget: true},
	model.MissionClearConditionTypeCostumeSkillMaxLevel:              {obtain: observeRaised(costumeSkillLevels), atGrant: highestLevel(costumeSkillLevels), mode: applySet, takesTarget: true},
	model.MissionClearConditionTypeCostumeAbilityMaxLevel:            {obtain: observeRaised(costumeAbilityLevels), atGrant: highestLevel(costumeAbilityLevels), mode: applySet, takesTarget: true},
	model.MissionClearConditionTypeWeaponMaxLevel:                    {obtain: observeRaised(weaponLevels), atGrant: highestLevel(weaponLevels), mode: applySet, takesTarget: true},
	model.MissionClearConditionTypeWeaponSkillMaxLevel:               {obtain: observeRaised(weaponSkillLevels), atGrant: highestLevel(weaponSkillLevels), mode: applySet, takesTarget: true},
	model.MissionClearConditionTypeWeaponAbilityMaxLevel:             {obtain: observeRaised(weaponAbilityLevels), atGrant: highestLevel(weaponAbilityLevels), mode: applySet, takesTarget: true},
	model.MissionClearConditionTypeCharacterBoardPanelReleaseByCount: {obtain: fromState(readReleasedPanels), atGrant: fromState(readReleasedPanels), mode: applySet, takesTarget: true},
	model.MissionClearConditionTypeReportCount:                       {obtain: fromState(readReportCount), atGrant: fromState(readReportCount), mode: applySet},
	model.MissionClearConditionTypeCharacterRebirthCount:             {obtain: fromState(readRebirthCount), atGrant: fromState(readRebirthCount), mode: applySet, takesTarget: true, needsTarget: true},
	model.MissionClearConditionTypeSetFavoriteCharacter:              {obtain: fromState(readFavoriteCostumeSet), atGrant: fromState(readFavoriteCostumeSet), mode: applySet},
	model.MissionClearConditionTypeLibraryElementCount:               {obtain: fromState(readLibraryElements), atGrant: fromState(readLibraryElements), mode: applySet},
	model.MissionClearConditionTypeCompleteTransferSettings:          {obtain: fromState(readTransferCompleted), atGrant: fromState(readTransferCompleted), mode: applySet},
	model.MissionClearConditionTypeUserMessageMatchWord:              {obtain: observeMessageWord, mode: applySet, domains: accepting(model.MissionTargetDomainMessageWord), takesTarget: true, needsTarget: true},
	model.MissionClearConditionTypeRhythmInteractionTapCount:         {obtain: observeRhythmTaps, mode: applySet, domains: accepting(model.MissionTargetDomainQuest), takesTarget: true, needsTarget: true},
	model.MissionClearConditionTypeExploreHighScore:                  {obtain: observeExploreRunScore, mode: applySet, domains: accepting(model.MissionTargetDomainExplore), takesTarget: true},
	model.MissionClearConditionTypeBigHuntHighScore:                  {obtain: observeBigHuntRunScore, mode: applySet, domains: accepting(model.MissionTargetDomainBigHuntBoss), takesTarget: true},

	model.MissionClearConditionTypeQuestClearByCount:                   {obtain: counted(countQuestClears), atGrant: lifetimeQuestClears, mode: applyAdd, domains: accepting(model.MissionTargetDomainQuest, model.MissionTargetDomainLoadoutCostume, model.MissionTargetDomainLoadoutCharacter), takesTarget: true},
	model.MissionClearConditionTypeQuestClearByCountWithoutSkip:        {obtain: counted(countQuestClearsWithoutSkip), mode: applyAdd, domains: accepting(model.MissionTargetDomainQuest), takesTarget: true, needsTarget: true},
	model.MissionClearConditionTypeConsumeStaminaAmount:                {obtain: counted(countQuestStamina), mode: applyAdd},
	model.MissionClearConditionTypeWeaponLimitBreakByCount:             {obtain: counted(countWeaponLimitBreaks), mode: applyAdd, domains: accepting(model.MissionTargetDomainWeapon), takesTarget: true},
	model.MissionClearConditionTypeCostumeLimitBreakByCount:            {obtain: counted(countCostumeLimitBreaks), mode: applyAdd, domains: accepting(model.MissionTargetDomainCostume), takesTarget: true},
	model.MissionClearConditionTypeWeaponEnhanceSkillByCount:           {obtain: counted(countWeaponSkillRises), mode: applyAdd, domains: accepting(model.MissionTargetDomainWeapon), takesTarget: true},
	model.MissionClearConditionTypeCostumeActiveSkillEnhanceByCount:    {obtain: counted(countCostumeActiveSkillRises), mode: applyAdd, domains: accepting(model.MissionTargetDomainCostume), takesTarget: true},
	model.MissionClearConditionTypeCostumeAwakenCount:                  {obtain: counted(countCostumeAwakens), mode: applyAdd, domains: accepting(model.MissionTargetDomainCostume), takesTarget: true},
	model.MissionClearConditionTypeWeaponAwakenCount:                   {obtain: counted(countWeaponAwakens), mode: applyAdd},
	model.MissionClearConditionTypeWeaponEvolveByCount:                 {obtain: counted(countWeaponEvolutions), mode: applyAdd, domains: accepting(model.MissionTargetDomainWeapon), takesTarget: true},
	model.MissionClearConditionTypePvpFinishByCount:                    {obtain: counted(countPvpMatches), mode: applyAdd},
	model.MissionClearConditionTypePvpFinishByWinCount:                 {obtain: counted(countPvpWins), mode: applyAdd},
	model.MissionClearConditionTypeExploreFinishByCount:                {obtain: counted(countExploreGames), mode: applyAdd, domains: accepting(model.MissionTargetDomainExplore), takesTarget: true},
	model.MissionClearConditionTypeBigHuntPlayByCount:                  {obtain: counted(countBigHuntPlays), mode: applyAdd},
	model.MissionClearConditionTypeWeaponEnhanceByCount:                {obtain: counted(countEnhanceRequests(model.PlayHistoryTypeWeaponsEnhanced)), mode: applyAdd},
	model.MissionClearConditionTypeCostumeEnhanceByCount:               {obtain: counted(countEnhanceRequests(model.PlayHistoryTypeCharactersEnhanced)), mode: applyAdd},
	model.MissionClearConditionTypeCompanionEnhanceByCount:             {obtain: counted(countCompanionEnhances), mode: applyAdd},
	model.MissionClearConditionTypePartsEnhanceByCount:                 {obtain: counted(countPartsEnhances), mode: applyAdd},
	model.MissionClearConditionTypeShopBuyByCount:                      {obtain: counted(countShopPurchases), mode: applyAdd, domains: accepting(model.MissionTargetDomainShop), takesTarget: true},
	model.MissionClearConditionTypeGachaDrawByCount:                    {obtain: counted(countGachaDraws), mode: applyAdd, domains: accepting(model.MissionTargetDomainGacha), takesTarget: true},
	model.MissionClearConditionTypeQuestBattleAnnihilatedCount:         {obtain: counted(countPartyEliminations), mode: applyAdd},
	model.MissionClearConditionTypeTowerWalkedDistance:                 {obtain: counted(countWalkedDistance), mode: applyAdd},
	model.MissionClearConditionTypeUserLoginByCountFromUnlock:          {obtain: counted(countLoginRises), atGrant: firstLoginDay, mode: applyAdd},
	model.MissionClearConditionTypeCheerFriendByCount:                  {obtain: counted(countCheersSent), mode: applyAdd},
	model.MissionClearConditionTypeBigHuntBossKnockDown:                {obtain: counted(countBigHuntKnockDowns), mode: applyAdd},
	model.MissionClearConditionTypeDefeatBossCount:                     {obtain: counted(countBossDefeats), mode: applyAdd},
	model.MissionClearConditionTypeQuestBattleRetiredCount:             {obtain: counted(countRetiredBattles), mode: applyAdd},
	model.MissionClearConditionTypeMamaTapByCount:                      {obtain: counted(countMamaTaps), mode: applyAdd},
	model.MissionClearConditionTypeDefeatWizardCount:                   {obtain: counted(countWizardsDefeated), mode: applyAdd},
	model.MissionClearConditionTypeCostumeLotteryEffectSlotUnlockCount: {obtain: counted(countKarmaSlotUnlocks), mode: applyAdd},
	model.MissionClearConditionTypeCostumeLotteryEffectDrawCount:       {obtain: counted(countKarmaDraws), mode: applyAdd},

	model.MissionClearConditionTypeMissionClearForAllDailyBySubCategoryId: {obtainFor: observeDailiesCleared, mode: applySet},
	model.MissionClearConditionTypeMissionClearByCount:                    {obtainFor: observeChallengesCleared, mode: applySet},
	model.MissionClearConditionTypePvpRank:                                {obtainFor: observePvpRank, mode: applySet},
	model.MissionClearConditionTypePossessionComplete:                     {obtainFor: observePossessionsOwned, mode: applySet},

	model.MissionClearConditionTypePvpFinishByWinStreakCount:           {obtain: observePvpStreakStep, mode: applyStreak},
	model.MissionClearConditionTypePvpFinishByWinStreakCountFromUnlock: {obtain: observePvpStreakStep, mode: applyStreak},
}

func accepting(domains ...model.MissionTargetDomain) []model.MissionTargetDomain {
	return domains
}

func (s conditionSource) accepts(domain model.MissionTargetDomain) bool {
	return len(s.domains) == 0 || slices.Contains(s.domains, domain)
}

func fromState(read func(*updateView, *target) int32) func(*updateView, *target) (int32, bool) {
	return func(v *updateView, t *target) (int32, bool) {
		return read(v, t), true
	}
}

func counted(count func(*updateView, *target) int32) func(*updateView, *target) (int32, bool) {
	return func(v *updateView, t *target) (int32, bool) {
		delta := count(v, t)

		return delta, delta > 0
	}
}

type valueKey struct {
	conditionType model.MissionClearConditionType
	optionGroupId int32
	detailGroupId int32
}

type observation struct {
	value    int32
	observed bool
}

type updateView struct {
	before       *store.UserState
	user         *store.UserState
	cat          *Catalog
	nowMillis    int64
	values       map[valueKey]observation
	groupPanels  map[int32]int32
	reportNeeded map[int32]struct{}
}

func newUpdateView(before, after *store.UserState, cat *Catalog, nowMillis int64) *updateView {
	return &updateView{before: before, user: after, cat: cat, nowMillis: nowMillis, values: make(map[valueKey]observation)}
}

func (v *updateView) value(m *servedMission) (int32, bool) {
	if m.source.obtainFor != nil {
		return m.source.obtainFor(v, m)
	}

	key := valueKey{m.conditionType, m.optionGroupId, m.detailGroupId}
	if cached, ok := v.values[key]; ok {
		return cached.value, cached.observed
	}

	value, observed := m.source.obtain(v, m.target)
	v.values[key] = observation{value, observed}

	return value, observed
}
