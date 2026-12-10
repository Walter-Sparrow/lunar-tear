package campaign

import (
	"time"

	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
)

const millisPerDay = int64(24 * time.Hour / time.Millisecond)

func (c *Catalog) FilterFor(user *store.UserState, nowMillis int64) Filter {
	since := map[TargetUserStatusType]int64{}

	if beginner := user.BeginnerCampaign; beginner.BeginnerCampaignId != 0 {
		for _, row := range c.beginner {
			if row.BeginnerCampaignId == beginner.BeginnerCampaignId && termActive(beginner.CampaignRegisterDatetime, row.GrantCampaignTermDayCount, nowMillis) {
				since[TargetUserStatusBeginner] = beginner.CampaignRegisterDatetime
			}
		}
	}

	if comeback := user.ComebackCampaign; comeback.ComebackCampaignId != 0 {
		for _, row := range c.comeback {
			if row.ComebackCampaignId == comeback.ComebackCampaignId && termActive(comeback.ComebackDatetime, row.GrantCampaignTermDayCount, nowMillis) {
				since[TargetUserStatusComeback] = comeback.ComebackDatetime
			}
		}
	}

	return Filter{NowMillis: nowMillis, StatusSince: since}
}

func (c *Catalog) RegisterBeginner(user *store.UserState, clearedQuestId int32, nowMillis int64) {
	if user.BeginnerCampaign.BeginnerCampaignId != 0 {
		return
	}

	campaignId, ok := beginnerCampaignFor(c.beginner, clearedQuestId, user.RegisterDatetime)
	if !ok {
		return
	}

	user.BeginnerCampaign = store.BeginnerCampaignState{
		BeginnerCampaignId:       campaignId,
		CampaignRegisterDatetime: nowMillis,
		LatestVersion:            nowMillis,
	}
}

// Call it at login before LastLoginDatetime is overwritten: the gap is measured from the previous login.
func (c *Catalog) RegisterComeback(user *store.UserState, nowMillis int64) {
	cleared := func(questId int32) bool {
		return user.Quests[questId].QuestStateType == model.UserQuestStateTypeCleared
	}

	campaignId, ok := comebackCampaignFor(c.comeback, user.Login.LastLoginDatetime, nowMillis, cleared)
	if !ok {
		return
	}

	user.ComebackCampaign = store.ComebackCampaignState{
		ComebackCampaignId: campaignId,
		ComebackDatetime:   nowMillis,
		LatestVersion:      nowMillis,
	}
}

func beginnerCampaignFor(rows []masterdata.EntityMBeginnerCampaign, clearedQuestId int32, registerMillis int64) (int32, bool) {
	for _, row := range rows {
		inJudgeWindow := registerMillis >= row.BeginnerJudgeStartDatetime && registerMillis <= row.BeginnerJudgeEndDatetime
		if inJudgeWindow && row.CampaignUnlockQuestId == clearedQuestId {
			return row.BeginnerCampaignId, true
		}
	}

	return 0, false
}

// Rows with a grade group are the COMEBACK_GRADE campaigns, whose grade rule is not known.
func comebackCampaignFor(rows []masterdata.EntityMComebackCampaign, lastLoginMillis, nowMillis int64, cleared func(questId int32) bool) (int32, bool) {
	for _, row := range rows {
		inJudgeWindow := nowMillis >= row.ComebackJudgeStartDatetime && nowMillis <= row.ComebackJudgeEndDatetime
		away := nowMillis-lastLoginMillis > int64(row.ComebackJudgeDayCount)*millisPerDay
		if row.ComebackCampaignGradeGroupId == 0 && inJudgeWindow && away && cleared(row.CampaignUnlockQuestId) {
			return row.ComebackCampaignId, true
		}
	}

	return 0, false
}

// The client holds the status from the moment it began for GrantCampaignTermDayCount days, both ends exclusive.
func termActive(sinceMillis int64, termDays int32, nowMillis int64) bool {
	return nowMillis > sinceMillis && nowMillis < sinceMillis+int64(termDays)*millisPerDay
}
