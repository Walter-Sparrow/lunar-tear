package missionflow

import (
	"testing"
	"time"

	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
)

func exploreRunState(run store.ExploreRun) *store.UserState {
	return &store.UserState{
		LatestExploreRun: run,
		ExploreScores:    map[int32]store.ExploreScoreState{1: {ExploreId: 1, MaxScore: 141074}},
	}
}

func TestObserveExploreRunScore(t *testing.T) {
	catalog := &Catalog{exploreGroups: map[int32]model.ExploreGroup{
		1:  model.ExploreGroupShooting,
		11: model.ExploreGroupShooting,
		2:  model.ExploreGroupExplorationTwo,
	}}
	shooting := &target{Ids: []int32{1}}

	tests := []struct {
		name         string
		target       *target
		before       store.ExploreRun
		after        store.ExploreRun
		want         int32
		wantObserved bool
	}{
		{
			name:         "a run of the target explore yields its score",
			target:       shooting,
			after:        store.ExploreRun{ExploreId: 1, Score: 107200, FinishDatetime: 10},
			want:         107200,
			wantObserved: true,
		},
		{
			name:         "a run of another explore in the group yields its score",
			target:       shooting,
			after:        store.ExploreRun{ExploreId: 11, Score: 208982, FinishDatetime: 10},
			want:         208982,
			wantObserved: true,
		},
		{
			name:   "a run of another group is not observed",
			target: shooting,
			after:  store.ExploreRun{ExploreId: 2, Score: 5000, FinishDatetime: 10},
		},
		{
			name:         "a run below the stored best still yields its score",
			target:       shooting,
			before:       store.ExploreRun{ExploreId: 1, Score: 141074, FinishDatetime: 5},
			after:        store.ExploreRun{ExploreId: 1, Score: 90, FinishDatetime: 10},
			want:         90,
			wantObserved: true,
		},
		{
			name:         "an identical run later is a new run",
			target:       shooting,
			before:       store.ExploreRun{ExploreId: 1, Score: 700, FinishDatetime: 5},
			after:        store.ExploreRun{ExploreId: 1, Score: 700, FinishDatetime: 10},
			want:         700,
			wantObserved: true,
		},
		{
			name:   "no run in this update is not observed",
			target: shooting,
			before: store.ExploreRun{ExploreId: 1, Score: 700, FinishDatetime: 5},
			after:  store.ExploreRun{ExploreId: 1, Score: 700, FinishDatetime: 5},
		},
		{
			name:   "an explore outside the master data is not observed",
			target: shooting,
			after:  store.ExploreRun{ExploreId: 99, Score: 700, FinishDatetime: 10},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			view := newUpdateView(exploreRunState(tt.before), exploreRunState(tt.after), catalog, 0)

			got, observed := observeExploreRunScore(view, tt.target)
			if got != tt.want || observed != tt.wantObserved {
				t.Fatalf("observeExploreRunScore = %d, %v; want %d, %v", got, observed, tt.want, tt.wantObserved)
			}
		})
	}
}

func TestObserveBigHuntRun(t *testing.T) {
	tests := []struct {
		name          string
		target        *target
		before        store.BigHuntRun
		after         store.BigHuntRun
		wantScore     int32
		wantScoreSeen bool
		wantDowns     int32
	}{
		{
			name:          "any boss without a target",
			after:         store.BigHuntRun{BigHuntBossId: 4, Score: 10226792, KnockDownCount: 2, FinishDatetime: 10},
			wantScore:     10226792,
			wantScoreSeen: true,
			wantDowns:     2,
		},
		{
			name:          "a listed boss",
			target:        &target{Ids: []int32{3, 4}},
			after:         store.BigHuntRun{BigHuntBossId: 4, Score: 900, KnockDownCount: 1, FinishDatetime: 10},
			wantScore:     900,
			wantScoreSeen: true,
			wantDowns:     1,
		},
		{
			name:      "another boss yields no score but its knockdowns count",
			target:    &target{Ids: []int32{3}},
			after:     store.BigHuntRun{BigHuntBossId: 4, Score: 900, KnockDownCount: 1, FinishDatetime: 10},
			wantDowns: 1,
		},
		{
			name:          "an identical run later is a new run",
			before:        store.BigHuntRun{BigHuntBossId: 4, Score: 900, KnockDownCount: 1, FinishDatetime: 5},
			after:         store.BigHuntRun{BigHuntBossId: 4, Score: 900, KnockDownCount: 1, FinishDatetime: 10},
			wantScore:     900,
			wantScoreSeen: true,
			wantDowns:     1,
		},
		{
			name:   "no run in this update",
			before: store.BigHuntRun{BigHuntBossId: 4, Score: 900, KnockDownCount: 3, FinishDatetime: 5},
			after:  store.BigHuntRun{BigHuntBossId: 4, Score: 900, KnockDownCount: 3, FinishDatetime: 5},
		},
		{
			name:          "a score above the mission range is capped",
			after:         store.BigHuntRun{BigHuntBossId: 4, Score: 1 << 40, FinishDatetime: 10},
			wantScore:     1<<31 - 1,
			wantScoreSeen: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			view := newUpdateView(&store.UserState{LatestBigHuntRun: tt.before}, &store.UserState{LatestBigHuntRun: tt.after}, &Catalog{}, 0)

			score, seen := observeBigHuntRunScore(view, tt.target)
			if score != tt.wantScore || seen != tt.wantScoreSeen {
				t.Fatalf("observeBigHuntRunScore = %d, %v; want %d, %v", score, seen, tt.wantScore, tt.wantScoreSeen)
			}

			if got := countBigHuntKnockDowns(view, nil); got != tt.wantDowns {
				t.Fatalf("countBigHuntKnockDowns = %d, want %d", got, tt.wantDowns)
			}
		})
	}
}

func TestEvaluateRunScoresNeverLowerProgress(t *testing.T) {
	now := time.UnixMilli(1000)
	inProgress := int32(model.MissionProgressStatusTypeInProgress)
	catalog := &Catalog{
		exploreGroups: map[int32]model.ExploreGroup{1: model.ExploreGroupShooting},
		missions: []servedMission{{
			id:            1,
			conditionType: model.MissionClearConditionTypeExploreHighScore,
			required:      200000,
			endMillis:     1 << 60,
			target:        &target{Ids: []int32{1}},
			source:        conditionSources[model.MissionClearConditionTypeExploreHighScore],
		}},
	}

	row := store.UserMissionState{MissionId: 1, MissionProgressStatusType: inProgress, ProgressValue: 107200, LatestVersion: 5}
	before := &store.UserState{Missions: map[int32]store.UserMissionState{1: row}}
	after := &store.UserState{
		LatestExploreRun: store.ExploreRun{ExploreId: 1, Score: 500, FinishDatetime: 10},
		Missions:         map[int32]store.UserMissionState{1: row},
	}

	catalog.Evaluate(before, after, now)

	if got := after.Missions[1].ProgressValue; got != 107200 {
		t.Fatalf("progress = %d, want 107200", got)
	}
}
