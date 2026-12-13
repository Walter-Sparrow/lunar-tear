package missionflow

import (
	"reflect"
	"testing"
	"time"

	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
)

const (
	passStart int64 = 1000
	passEnd   int64 = 2000
)

func testPass() *pass {
	reward := func(level int32, premium bool, sortOrder, possessionId int32) masterdata.EntityMMissionPassRewardGroup {
		return masterdata.EntityMMissionPassRewardGroup{Level: level, IsPremium: premium, SortOrder: sortOrder, PossessionType: 6, PossessionId: possessionId, Count: 1}
	}

	return &pass{
		id:            9,
		startMillis:   passStart,
		endMillis:     passEnd,
		premiumItemId: 90,
		levels: []masterdata.EntityMMissionPassLevelGroup{
			{Level: 1, NecessaryPoint: 100},
			{Level: 2, NecessaryPoint: 200},
			{Level: 3, NecessaryPoint: 300},
		},
		rewards: []masterdata.EntityMMissionPassRewardGroup{
			reward(2, false, 1, 21),
			reward(1, false, 1, 11),
			reward(1, true, 1, 111),
			reward(2, true, 1, 121),
			reward(3, false, 2, 32),
			reward(3, false, 1, 31),
		},
	}
}

func passCatalog() *Catalog {
	return &Catalog{passes: map[int32]*pass{9: testPass()}}
}

func passUser(rows ...store.UserMissionPassPointState) *store.UserState {
	user := &store.UserState{MissionPassPoints: map[int32]store.UserMissionPassPointState{}, PremiumItems: map[int32]int64{}}
	for _, row := range rows {
		user.MissionPassPoints[row.MissionPassId] = row
	}

	return user
}

func possessionIds(rewards []masterdata.EntityMMissionReward) []int32 {
	ids := make([]int32, 0, len(rewards))
	for _, reward := range rewards {
		ids = append(ids, reward.PossessionId)
	}

	return ids
}

func TestPassLevelAt(t *testing.T) {
	tests := []struct {
		point int32
		want  int32
	}{
		{0, 0},
		{99, 0},
		{100, 1},
		{250, 2},
		{300, 3},
		{99999, 3},
	}

	for _, tt := range tests {
		if got := testPass().levelAt(tt.point); got != tt.want {
			t.Fatalf("levelAt(%d) = %d, want %d", tt.point, got, tt.want)
		}
	}
}

func TestReceivePassRewards(t *testing.T) {
	tests := []struct {
		name        string
		row         store.UserMissionPassPointState
		premium     bool
		now         int64
		wantIds     []int32
		wantFree    int32
		wantPremium int32
	}{
		{
			name:     "free rewards up to the level reached in order",
			row:      store.UserMissionPassPointState{MissionPassId: 9, Point: 250, LatestVersion: passStart},
			now:      passStart + 1,
			wantIds:  []int32{11, 21},
			wantFree: 2,
		},
		{
			name:        "premium rewards too when the premium item is owned",
			row:         store.UserMissionPassPointState{MissionPassId: 9, Point: 250, LatestVersion: passStart},
			premium:     true,
			now:         passStart + 1,
			wantIds:     []int32{11, 21, 111, 121},
			wantFree:    2,
			wantPremium: 2,
		},
		{
			name:        "already received levels are skipped",
			row:         store.UserMissionPassPointState{MissionPassId: 9, Point: 300, NoPremiumRewardReceivedLevel: 2, PremiumRewardReceivedLevel: 1, LatestVersion: passStart},
			premium:     true,
			now:         passStart + 1,
			wantIds:     []int32{31, 32, 121},
			wantFree:    3,
			wantPremium: 3,
		},
		{
			name:        "premium bought later receives the earlier levels",
			row:         store.UserMissionPassPointState{MissionPassId: 9, Point: 200, NoPremiumRewardReceivedLevel: 2, LatestVersion: passStart},
			premium:     true,
			now:         passStart + 1,
			wantIds:     []int32{111, 121},
			wantFree:    2,
			wantPremium: 2,
		},
		{
			name:    "nothing new to receive",
			row:     store.UserMissionPassPointState{MissionPassId: 9, Point: 200, NoPremiumRewardReceivedLevel: 2, LatestVersion: passStart},
			now:     passStart + 1,
			wantIds: []int32{},
		},
		{
			name:    "a pass that is not live pays nothing",
			row:     store.UserMissionPassPointState{MissionPassId: 9, Point: 250, LatestVersion: passStart},
			now:     passEnd,
			wantIds: []int32{},
		},
		{
			name:    "a row from an earlier run of the pass is reset",
			row:     store.UserMissionPassPointState{MissionPassId: 9, Point: 300, NoPremiumRewardReceivedLevel: 3, LatestVersion: passStart - 1},
			now:     passStart + 1,
			wantIds: []int32{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user := passUser(tt.row)
			if tt.premium {
				user.PremiumItems[90] = 1
			}

			got := possessionIds(passCatalog().ReceivePassRewards(user, 9, tt.now))
			if !reflect.DeepEqual(got, tt.wantIds) {
				t.Fatalf("rewards = %v, want %v", got, tt.wantIds)
			}

			if len(tt.wantIds) == 0 {
				return
			}
			row := user.MissionPassPoints[9]
			if row.NoPremiumRewardReceivedLevel != tt.wantFree || row.PremiumRewardReceivedLevel != tt.wantPremium || row.Point != tt.row.Point || row.LatestVersion != tt.now {
				t.Fatalf("row = %+v", row)
			}
		})
	}
}

func TestReceivePassRewardsWithoutRowWritesNothing(t *testing.T) {
	user := passUser()

	if got := passCatalog().ReceivePassRewards(user, 9, passStart+1); len(got) != 0 || len(user.MissionPassPoints) != 0 {
		t.Fatalf("rewards = %v, rows = %v", got, user.MissionPassPoints)
	}
}

func TestReceiveEndedPassRewards(t *testing.T) {
	row := store.UserMissionPassPointState{MissionPassId: 9, Point: 200, LatestVersion: passStart}

	t.Run("an ended pass pays what is left once", func(t *testing.T) {
		user := passUser(row)
		catalog := passCatalog()

		rewards, passId := catalog.ReceiveEndedPassRewards(user, passEnd)
		if got := possessionIds(rewards); !reflect.DeepEqual(got, []int32{11, 21}) || passId != 9 {
			t.Fatalf("rewards = %v, pass = %d", got, passId)
		}

		rewards, passId = catalog.ReceiveEndedPassRewards(user, passEnd)
		if len(rewards) != 0 || passId != 0 {
			t.Fatalf("second call rewards = %v, pass = %d", rewards, passId)
		}
	})

	t.Run("a live pass is left alone", func(t *testing.T) {
		user := passUser(row)

		rewards, passId := passCatalog().ReceiveEndedPassRewards(user, passEnd-1)
		if len(rewards) != 0 || passId != 0 || user.MissionPassPoints[9] != row {
			t.Fatalf("rewards = %v, pass = %d, row = %+v", rewards, passId, user.MissionPassPoints[9])
		}
	})
}

func TestAddPassPoints(t *testing.T) {
	tests := []struct {
		name      string
		row       []store.UserMissionPassPointState
		pass      int32
		points    int32
		limit     int32
		now       int64
		wantAdded int32
		wantRow   store.UserMissionPassPointState
	}{
		{
			name:      "first points create the row",
			pass:      9,
			points:    10,
			now:       passStart + 5,
			wantAdded: 10,
			wantRow:   store.UserMissionPassPointState{MissionPassId: 9, Point: 10, LatestVersion: passStart + 5},
		},
		{
			name:      "points add to the live row",
			row:       []store.UserMissionPassPointState{{MissionPassId: 9, Point: 200, NoPremiumRewardReceivedLevel: 2, LatestVersion: passStart}},
			pass:      9,
			points:    10,
			now:       passStart + 5,
			wantAdded: 10,
			wantRow:   store.UserMissionPassPointState{MissionPassId: 9, Point: 210, NoPremiumRewardReceivedLevel: 2, LatestVersion: passStart + 5},
		},
		{
			name:      "points stop at the configured limit",
			row:       []store.UserMissionPassPointState{{MissionPassId: 9, Point: 95, LatestVersion: passStart}},
			pass:      9,
			points:    10,
			limit:     100,
			now:       passStart + 5,
			wantAdded: 5,
			wantRow:   store.UserMissionPassPointState{MissionPassId: 9, Point: 100, LatestVersion: passStart + 5},
		},
		{
			name:      "an ended pass takes no points",
			pass:      9,
			points:    10,
			now:       passEnd,
			wantAdded: 0,
		},
		{
			name:      "an unknown pass takes no points",
			pass:      8,
			points:    10,
			now:       passStart + 5,
			wantAdded: 0,
		},
		{
			name:      "a row from an earlier run restarts from zero",
			row:       []store.UserMissionPassPointState{{MissionPassId: 9, Point: 900, NoPremiumRewardReceivedLevel: 3, PremiumRewardReceivedLevel: 3, LatestVersion: passStart - 10}},
			pass:      9,
			points:    10,
			now:       passStart + 5,
			wantAdded: 10,
			wantRow:   store.UserMissionPassPointState{MissionPassId: 9, Point: 10, LatestVersion: passStart + 5},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user := passUser(tt.row...)

			if got := passCatalog().AddPassPoints(user, tt.pass, tt.points, tt.limit, tt.now); got != tt.wantAdded {
				t.Fatalf("added = %d, want %d", got, tt.wantAdded)
			}
			if tt.wantAdded > 0 && user.MissionPassPoints[tt.pass] != tt.wantRow {
				t.Fatalf("row = %+v, want %+v", user.MissionPassPoints[tt.pass], tt.wantRow)
			}
		})
	}
}

func TestPlanClaimsPassPointRewards(t *testing.T) {
	catalog := claimCatalog()
	catalog.rewards[12] = []masterdata.EntityMMissionReward{{MissionRewardId: 12, PossessionType: int32(model.PossessionTypeMissionPassPoint), PossessionId: 9, Count: 10}}
	catalog.passes = map[int32]*pass{9: testPass()}

	user := claimUser(map[int32]model.MissionProgressStatusType{4: model.MissionProgressStatusTypeClear})

	if claims := catalog.PlanClaims(user, []int32{4}, time.UnixMilli(passStart+1)); len(claims) != 1 {
		t.Fatalf("live pass claims = %+v", claims)
	}
	if claims := catalog.PlanClaims(user, []int32{4}, time.UnixMilli(passEnd)); len(claims) != 0 {
		t.Fatalf("ended pass claims = %+v", claims)
	}
}
