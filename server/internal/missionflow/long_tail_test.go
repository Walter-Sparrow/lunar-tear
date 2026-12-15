package missionflow

import (
	"testing"
	"time"

	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
)

func TestBossCountsByQuest(t *testing.T) {
	boss := int32(model.BattleEnemyTypeBoss)
	normal := int32(model.BattleEnemyTypeNormal)

	sceneIdsByQuestId := map[int32][]int32{
		1: {10},
		2: {20, 21},
		3: {30},
		4: {40},
		5: {},
	}
	sceneBattles := []masterdata.EntityMQuestSceneBattle{
		{QuestSceneId: 10, BattleGroupId: 100},
		{QuestSceneId: 20, BattleGroupId: 200},
		{QuestSceneId: 21, BattleGroupId: 201},
		{QuestSceneId: 30, BattleGroupId: 300},
		{QuestSceneId: 40, BattleGroupId: 400},
	}
	battleGroups := []masterdata.EntityMBattleGroup{
		{BattleGroupId: 100, WaveNumber: 1, BattleId: 1},
		{BattleGroupId: 200, WaveNumber: 1, BattleId: 1},
		{BattleGroupId: 200, WaveNumber: 2, BattleId: 2},
		{BattleGroupId: 201, WaveNumber: 1, BattleId: 3},
		{BattleGroupId: 300, WaveNumber: 1, BattleId: 2},
		{BattleGroupId: 400, WaveNumber: 1, BattleId: 9},
	}
	battles := []masterdata.EntityMBattle{
		{BattleId: 1, BattleNpcId: 7, DeckType: 1, BattleNpcDeckNumber: 1},
		{BattleId: 2, BattleNpcId: 7, DeckType: 1, BattleNpcDeckNumber: 2},
		{BattleId: 3, BattleNpcId: 8, DeckType: 1, BattleNpcDeckNumber: 1},
	}
	decks := []masterdata.EntityMBattleNpcDeck{
		{BattleNpcId: 7, DeckType: 1, BattleNpcDeckNumber: 1, BattleNpcDeckCharacterUuid01: "a", BattleNpcDeckCharacterUuid02: "b"},
		{BattleNpcId: 7, DeckType: 1, BattleNpcDeckNumber: 2, BattleNpcDeckCharacterUuid01: "a"},
		{BattleNpcId: 8, DeckType: 1, BattleNpcDeckNumber: 1, BattleNpcDeckCharacterUuid01: "a", BattleNpcDeckCharacterUuid02: "b", BattleNpcDeckCharacterUuid03: "c"},
	}
	characterTypes := []masterdata.EntityMBattleNpcDeckCharacterType{
		{BattleNpcId: 7, BattleNpcDeckCharacterUuid: "a", BattleEnemyType: normal},
		{BattleNpcId: 7, BattleNpcDeckCharacterUuid: "b", BattleEnemyType: boss},
		{BattleNpcId: 8, BattleNpcDeckCharacterUuid: "a", BattleEnemyType: boss},
		{BattleNpcId: 8, BattleNpcDeckCharacterUuid: "b", BattleEnemyType: boss},
		{BattleNpcId: 8, BattleNpcDeckCharacterUuid: "c", BattleEnemyType: boss},
	}

	got := bossCountsByQuest(sceneIdsByQuestId, sceneBattles, battleGroups, battles, decks, characterTypes)

	want := map[int32]int32{1: 1, 2: 4}
	if len(got) != len(want) {
		t.Fatalf("bossCountsByQuest = %v, want %v", got, want)
	}
	for questId, count := range want {
		if got[questId] != count {
			t.Fatalf("quest %d bosses = %d, want %d (all %v)", questId, got[questId], count, got)
		}
	}
}

func TestLongTailCounters(t *testing.T) {
	catalog := &Catalog{questBosses: map[int32]int32{1: 3, 2: 0, 3: 1}}

	tests := []struct {
		name   string
		count  func(*updateView, *target) int32
		before *store.UserState
		after  *store.UserState
		want   int32
	}{
		{
			name:   "a clear of a quest with three bosses defeats three",
			count:  countBossDefeats,
			before: &store.UserState{Quests: map[int32]store.UserQuestState{1: {ClearCount: 4}}},
			after:  &store.UserState{Quests: map[int32]store.UserQuestState{1: {ClearCount: 5}}},
			want:   3,
		},
		{
			name:   "several skipped runs multiply the bosses",
			count:  countBossDefeats,
			before: &store.UserState{Quests: map[int32]store.UserQuestState{1: {ClearCount: 4}, 3: {ClearCount: 1}}},
			after:  &store.UserState{Quests: map[int32]store.UserQuestState{1: {ClearCount: 6}, 3: {ClearCount: 2}}},
			want:   7,
		},
		{
			name:   "a quest without bosses defeats none",
			count:  countBossDefeats,
			before: &store.UserState{Quests: map[int32]store.UserQuestState{2: {ClearCount: 1}}},
			after:  &store.UserState{Quests: map[int32]store.UserQuestState{2: {ClearCount: 9}}},
		},
		{
			name:   "a quest unknown to the catalog defeats none",
			count:  countBossDefeats,
			before: &store.UserState{Quests: map[int32]store.UserQuestState{}},
			after:  &store.UserState{Quests: map[int32]store.UserQuestState{99: {ClearCount: 1}}},
		},
		{
			name:   "retired battles count the rise of the fact",
			count:  countRetiredBattles,
			before: &store.UserState{PlayHistory: map[model.PlayHistoryType]int64{model.PlayHistoryTypeQuestBattlesRetired: 3}},
			after:  &store.UserState{PlayHistory: map[model.PlayHistoryType]int64{model.PlayHistoryTypeQuestBattlesRetired: 4}},
			want:   1,
		},
		{
			name:   "no retire in this update",
			count:  countRetiredBattles,
			before: &store.UserState{PlayHistory: map[model.PlayHistoryType]int64{model.PlayHistoryTypeQuestBattlesRetired: 3}},
			after:  &store.UserState{PlayHistory: map[model.PlayHistoryType]int64{model.PlayHistoryTypeQuestBattlesRetired: 3}},
		},
		{
			name:   "mama taps count the rise of the fact",
			count:  countMamaTaps,
			before: &store.UserState{PlayHistory: map[model.PlayHistoryType]int64{model.PlayHistoryTypeMamaTaps: 10}},
			after:  &store.UserState{PlayHistory: map[model.PlayHistoryType]int64{model.PlayHistoryTypeMamaTaps: 25}},
			want:   15,
		},
		{
			name:   "defeated wizards count the rise of the fact",
			count:  countWizardsDefeated,
			before: &store.UserState{PlayHistory: map[model.PlayHistoryType]int64{}},
			after:  &store.UserState{PlayHistory: map[model.PlayHistoryType]int64{model.PlayHistoryTypeWizardsDefeated: 6}},
			want:   6,
		},
		{
			name:  "a new slot row is an unlock",
			count: countKarmaSlotUnlocks,
			before: &store.UserState{CostumeLotteryEffects: map[store.CostumeLotteryEffectKey]store.CostumeLotteryEffectState{
				{UserCostumeUuid: "c", SlotNumber: 1}: {OddsNumber: 2},
			}},
			after: &store.UserState{CostumeLotteryEffects: map[store.CostumeLotteryEffectKey]store.CostumeLotteryEffectState{
				{UserCostumeUuid: "c", SlotNumber: 1}: {OddsNumber: 2},
				{UserCostumeUuid: "c", SlotNumber: 2}: {},
			}},
			want: 1,
		},
		{
			name:  "a changed odds number is not an unlock",
			count: countKarmaSlotUnlocks,
			before: &store.UserState{CostumeLotteryEffects: map[store.CostumeLotteryEffectKey]store.CostumeLotteryEffectState{
				{UserCostumeUuid: "c", SlotNumber: 1}: {OddsNumber: 2},
			}},
			after: &store.UserState{CostumeLotteryEffects: map[store.CostumeLotteryEffectKey]store.CostumeLotteryEffectState{
				{UserCostumeUuid: "c", SlotNumber: 1}: {OddsNumber: 5},
			}},
		},
		{
			name:  "the first draw of a slot sets its odds number",
			count: countKarmaDraws,
			before: &store.UserState{CostumeLotteryEffects: map[store.CostumeLotteryEffectKey]store.CostumeLotteryEffectState{
				{UserCostumeUuid: "c", SlotNumber: 1}: {},
			}},
			after: &store.UserState{CostumeLotteryEffects: map[store.CostumeLotteryEffectKey]store.CostumeLotteryEffectState{
				{UserCostumeUuid: "c", SlotNumber: 1}: {OddsNumber: 3},
			}},
			want: 1,
		},
		{
			name:  "a later draw leaves a new pending row",
			count: countKarmaDraws,
			before: &store.UserState{CostumeLotteryEffects: map[store.CostumeLotteryEffectKey]store.CostumeLotteryEffectState{
				{UserCostumeUuid: "c", SlotNumber: 1}: {OddsNumber: 3},
			}},
			after: &store.UserState{
				CostumeLotteryEffects: map[store.CostumeLotteryEffectKey]store.CostumeLotteryEffectState{
					{UserCostumeUuid: "c", SlotNumber: 1}: {OddsNumber: 3},
				},
				CostumeLotteryEffectPending: map[string]store.CostumeLotteryEffectPendingState{"c": {OddsNumber: 3, LatestVersion: 50}},
			},
			want: 1,
		},
		{
			name:  "a draw over an open pending row renews it",
			count: countKarmaDraws,
			before: &store.UserState{CostumeLotteryEffectPending: map[string]store.CostumeLotteryEffectPendingState{
				"c": {OddsNumber: 3, LatestVersion: 50},
			}},
			after: &store.UserState{CostumeLotteryEffectPending: map[string]store.CostumeLotteryEffectPendingState{
				"c": {OddsNumber: 3, LatestVersion: 80},
			}},
			want: 1,
		},
		{
			name:  "confirming a pending draw is not a draw",
			count: countKarmaDraws,
			before: &store.UserState{
				CostumeLotteryEffects:       map[store.CostumeLotteryEffectKey]store.CostumeLotteryEffectState{{UserCostumeUuid: "c", SlotNumber: 1}: {OddsNumber: 3}},
				CostumeLotteryEffectPending: map[string]store.CostumeLotteryEffectPendingState{"c": {OddsNumber: 5, LatestVersion: 50}},
			},
			after: &store.UserState{
				CostumeLotteryEffects: map[store.CostumeLotteryEffectKey]store.CostumeLotteryEffectState{{UserCostumeUuid: "c", SlotNumber: 1}: {OddsNumber: 5}},
			},
		},
		{
			name:   "an unlock is not a draw",
			count:  countKarmaDraws,
			before: &store.UserState{},
			after: &store.UserState{CostumeLotteryEffects: map[store.CostumeLotteryEffectKey]store.CostumeLotteryEffectState{
				{UserCostumeUuid: "c", SlotNumber: 2}: {},
			}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			view := newUpdateView(tt.before, tt.after, catalog, 0)

			if got := tt.count(view, nil); got != tt.want {
				t.Fatalf("count = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestLongTailReaders(t *testing.T) {
	tests := []struct {
		name string
		read func(*updateView, *target) int32
		user *store.UserState
		want int32
	}{
		{
			name: "encyclopedia sums costumes weapon notes companions and memoir notes",
			read: readLibraryElements,
			user: &store.UserState{
				Costumes:        map[string]store.CostumeState{"u1": {CostumeId: 1}, "u2": {CostumeId: 1}, "u3": {CostumeId: 2}},
				WeaponNotes:     map[int32]store.WeaponNoteState{5: {}, 6: {}},
				Companions:      map[string]store.CompanionState{"c1": {CompanionId: 9}, "c2": {CompanionId: 9}},
				PartsGroupNotes: map[int32]store.PartsGroupNoteState{3: {}},
			},
			want: 2 + 2 + 1 + 1,
		},
		{
			name: "an empty encyclopedia",
			read: readLibraryElements,
			user: &store.UserState{},
		},
		{
			name: "a linked account has completed the transfer",
			read: readTransferCompleted,
			user: &store.UserState{FacebookId: 77},
			want: 1,
		},
		{
			name: "an unlinked account has not",
			read: readTransferCompleted,
			user: &store.UserState{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			view := newUpdateView(&store.UserState{}, tt.user, &Catalog{}, 0)

			if got := tt.read(view, nil); got != tt.want {
				t.Fatalf("read = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestObserveChallengesCleared(t *testing.T) {
	const now int64 = 1000

	clear := int32(model.MissionProgressStatusTypeClear)
	received := int32(model.MissionProgressStatusTypeRewardReceived)
	inProgress := int32(model.MissionProgressStatusTypeInProgress)

	catalog := &Catalog{
		challengeMissionIds: map[int32]struct{}{1: {}, 2: {}, 3: {}, 4: {}},
		timings:             map[int32]timing{4: {termStartMillis: 500}},
	}

	user := &store.UserState{Missions: map[int32]store.UserMissionState{
		1:  {MissionProgressStatusType: clear},
		2:  {MissionProgressStatusType: received},
		3:  {MissionProgressStatusType: inProgress},
		4:  {MissionProgressStatusType: clear, StartDatetime: 100},
		5:  {MissionProgressStatusType: clear},
		25: {MissionProgressStatusType: clear},
	}}

	view := newUpdateView(&store.UserState{}, user, catalog, now)

	got, observed := observeChallengesCleared(view, nil)
	if got != 2 || !observed {
		t.Fatalf("observeChallengesCleared = %d, %v; want 2, true", got, observed)
	}
}

func TestEvaluateChallengeCountSeesMissionsClearedInTheSamePass(t *testing.T) {
	now := time.UnixMilli(1000)
	inProgress := int32(model.MissionProgressStatusTypeInProgress)
	clear := int32(model.MissionProgressStatusTypeClear)

	catalog := &Catalog{
		challengeMissionIds: map[int32]struct{}{1: {}},
		missions: []servedMission{
			{
				id:            2,
				conditionType: model.MissionClearConditionTypeMissionClearByCount,
				required:      1,
				endMillis:     1 << 60,
				source:        conditionSources[model.MissionClearConditionTypeMissionClearByCount],
			},
			{
				id:            1,
				conditionType: model.MissionClearConditionTypeUserLevel,
				required:      5,
				endMillis:     1 << 60,
				source:        conditionSources[model.MissionClearConditionTypeUserLevel],
			},
		},
	}
	catalog.sortByUnlockDepth()

	before := &store.UserState{Missions: map[int32]store.UserMissionState{1: {MissionId: 1, MissionProgressStatusType: inProgress}}}
	after := &store.UserState{
		Status:   store.UserStatusState{Level: 5},
		Missions: map[int32]store.UserMissionState{1: {MissionId: 1, MissionProgressStatusType: inProgress}},
	}

	catalog.Evaluate(before, after, now)

	if got := after.Missions[2].MissionProgressStatusType; got != clear {
		t.Fatalf("challenge count mission status = %d, want %d", got, clear)
	}
}

func TestObservePvpRank(t *testing.T) {
	mission := &servedMission{required: 500}

	tests := []struct {
		name         string
		before       store.PvpStatusState
		after        store.PvpStatusState
		want         int32
		wantObserved bool
	}{
		{
			name:         "a rank better than required completes",
			after:        store.PvpStatusState{WinStreakCountUpdateDatetime: 10, LatestMatchRank: 120},
			want:         500,
			wantObserved: true,
		},
		{
			name:         "the required rank itself completes",
			after:        store.PvpStatusState{WinStreakCountUpdateDatetime: 10, LatestMatchRank: 500},
			want:         500,
			wantObserved: true,
		},
		{
			name:  "a worse rank leaves progress unchanged",
			after: store.PvpStatusState{WinStreakCountUpdateDatetime: 10, LatestMatchRank: 501},
		},
		{
			name:  "no rank never completes",
			after: store.PvpStatusState{WinStreakCountUpdateDatetime: 10},
		},
		{
			name:   "no match in this update leaves progress unchanged",
			before: store.PvpStatusState{WinStreakCountUpdateDatetime: 10, LatestMatchRank: 3},
			after:  store.PvpStatusState{WinStreakCountUpdateDatetime: 10, LatestMatchRank: 3},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			view := newUpdateView(&store.UserState{PvpStatus: tt.before}, &store.UserState{PvpStatus: tt.after}, &Catalog{}, 0)

			got, observed := observePvpRank(view, mission)
			if got != tt.want || observed != tt.wantObserved {
				t.Fatalf("observePvpRank = %d, %v; want %d, %v", got, observed, tt.want, tt.wantObserved)
			}
		})
	}
}

func TestObserveRhythmTaps(t *testing.T) {
	mission := &target{Ids: []int32{325, 425}}

	tests := []struct {
		name         string
		before       store.RhythmReport
		after        store.RhythmReport
		want         int32
		wantObserved bool
	}{
		{
			name:         "a report in a target quest yields its taps",
			after:        store.RhythmReport{QuestId: 325, TapCount: 40, ReportDatetime: 10},
			want:         40,
			wantObserved: true,
		},
		{
			name:  "a report in another quest is not observed",
			after: store.RhythmReport{QuestId: 334, TapCount: 40, ReportDatetime: 10},
		},
		{
			name:  "a report outside any quest is not observed",
			after: store.RhythmReport{TapCount: 40, ReportDatetime: 10},
		},
		{
			name:   "no report in this update",
			before: store.RhythmReport{QuestId: 325, TapCount: 40, ReportDatetime: 10},
			after:  store.RhythmReport{QuestId: 325, TapCount: 40, ReportDatetime: 10},
		},
		{
			name:         "an identical report later is a new report",
			before:       store.RhythmReport{QuestId: 325, TapCount: 40, ReportDatetime: 5},
			after:        store.RhythmReport{QuestId: 325, TapCount: 40, ReportDatetime: 10},
			want:         40,
			wantObserved: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			view := newUpdateView(&store.UserState{LatestRhythmReport: tt.before}, &store.UserState{LatestRhythmReport: tt.after}, &Catalog{}, 0)

			got, observed := observeRhythmTaps(view, mission)
			if got != tt.want || observed != tt.wantObserved {
				t.Fatalf("observeRhythmTaps = %d, %v; want %d, %v", got, observed, tt.want, tt.wantObserved)
			}
		})
	}
}

func TestEvaluateRhythmKeepsTheHighestReport(t *testing.T) {
	now := time.UnixMilli(1000)
	inProgress := int32(model.MissionProgressStatusTypeInProgress)

	catalog := &Catalog{
		missions: []servedMission{{
			id:            1,
			conditionType: model.MissionClearConditionTypeRhythmInteractionTapCount,
			required:      43,
			endMillis:     1 << 60,
			target:        &target{Ids: []int32{325}},
			source:        conditionSources[model.MissionClearConditionTypeRhythmInteractionTapCount],
		}},
	}

	row := store.UserMissionState{MissionId: 1, MissionProgressStatusType: inProgress, ProgressValue: 30, LatestVersion: 5}
	before := &store.UserState{Missions: map[int32]store.UserMissionState{1: row}}
	after := &store.UserState{
		LatestRhythmReport: store.RhythmReport{QuestId: 325, TapCount: 12, ReportDatetime: 10},
		Missions:           map[int32]store.UserMissionState{1: row},
	}

	catalog.Evaluate(before, after, now)

	if got := after.Missions[1].ProgressValue; got != 30 {
		t.Fatalf("progress = %d, want 30", got)
	}

	after.LatestRhythmReport = store.RhythmReport{QuestId: 325, TapCount: 36, ReportDatetime: 20}
	catalog.Evaluate(before, after, now)

	if got := after.Missions[1].ProgressValue; got != 36 {
		t.Fatalf("progress = %d, want 36", got)
	}
}

func TestObserveMessageWord(t *testing.T) {
	greeting := &target{Words: []string{"A Happy New Year"}}

	tests := []struct {
		name         string
		target       *target
		message      string
		wantObserved bool
	}{
		{"the word is the message", greeting, "A Happy New Year", true},
		{"the word inside the message", greeting, "wishing you a happy new year everyone", true},
		{"another message", greeting, "hello", false},
		{"an empty message", greeting, "", false},
		{"a target without words", &target{}, "A Happy New Year", false},
		{"any of several words", &target{Words: []string{"alpha", "beta"}}, "so beta it is", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user := &store.UserState{Profile: store.UserProfileState{Message: tt.message}}
			view := newUpdateView(&store.UserState{}, user, &Catalog{}, 0)

			got, observed := observeMessageWord(view, tt.target)
			if observed != tt.wantObserved || (observed && got != 1) {
				t.Fatalf("observeMessageWord = %d, %v; want observed=%v", got, observed, tt.wantObserved)
			}
		})
	}
}

func TestObserveExploreRunScoreWithoutTarget(t *testing.T) {
	catalog := &Catalog{exploreGroups: map[int32]model.ExploreGroup{1: model.ExploreGroupShooting}}

	view := newUpdateView(
		exploreRunState(store.ExploreRun{}),
		exploreRunState(store.ExploreRun{ExploreId: 2, Score: 4100, FinishDatetime: 10}),
		catalog,
		0,
	)

	got, observed := observeExploreRunScore(view, nil)
	if got != 4100 || !observed {
		t.Fatalf("observeExploreRunScore = %d, %v; want 4100, true", got, observed)
	}

	idle := newUpdateView(exploreRunState(store.ExploreRun{FinishDatetime: 10}), exploreRunState(store.ExploreRun{FinishDatetime: 10}), catalog, 0)
	if _, observed := observeExploreRunScore(idle, nil); observed {
		t.Fatal("a repeated run was observed")
	}
}
