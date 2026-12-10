package campaign

import (
	"testing"

	"lunar-tear/server/internal/masterdata"
)

func TestComebackCampaignFor(t *testing.T) {
	const day = millisPerDay
	always := func(int32) bool { return true }
	rows := []masterdata.EntityMComebackCampaign{
		{ComebackCampaignId: 1, ComebackJudgeStartDatetime: 0, ComebackJudgeEndDatetime: 100 * day, ComebackJudgeDayCount: 30, CampaignUnlockQuestId: 1},
		{ComebackCampaignId: 2, ComebackJudgeStartDatetime: 100*day + 1, ComebackJudgeEndDatetime: 1000 * day, ComebackJudgeDayCount: 28, CampaignUnlockQuestId: 1},
		{ComebackCampaignId: 3, ComebackJudgeStartDatetime: 100*day + 1, ComebackJudgeEndDatetime: 1000 * day, ComebackJudgeDayCount: 1, CampaignUnlockQuestId: 1, ComebackCampaignGradeGroupId: 1},
	}

	tests := []struct {
		name    string
		last    int64
		now     int64
		cleared func(int32) bool
		want    int32
	}{
		{"gap of exactly the day count is not away", 200 * day, 228 * day, always, 0},
		{"gap over the day count returns", 200 * day, 228*day + 1, always, 2},
		{"the row open at login is chosen", 10 * day, 50 * day, always, 1},
		{"the grade row is not chosen for a short gap", 300 * day, 302 * day, always, 0},
		{"the unlock quest must be cleared", 0, 500 * day, func(int32) bool { return false }, 0},
		{"outside every judge window", 0, 2000 * day, always, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, _ := comebackCampaignFor(rows, tt.last, tt.now, tt.cleared); got != tt.want {
				t.Errorf("campaign = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestStatusCampaignActive(t *testing.T) {
	const day = millisPerDay

	if termActive(10*day, 7, 10*day) || !termActive(10*day, 7, 10*day+1) || !termActive(10*day, 7, 17*day-1) || termActive(10*day, 7, 17*day) {
		t.Error("the term is not the open interval of GrantCampaignTermDayCount days")
	}

	f := Filter{NowMillis: 20 * day, StatusSince: map[TargetUserStatusType]int64{TargetUserStatusBeginner: 15 * day}}
	tests := []struct {
		name       string
		start, end int64
		status     TargetUserStatusType
		want       bool
	}{
		{"all campaigns ignore the status", 0, 30 * day, TargetUserStatusAll, true},
		{"held status began inside the campaign dates", 10 * day, 30 * day, TargetUserStatusBeginner, true},
		{"held status began before the campaign dates", 16 * day, 30 * day, TargetUserStatusBeginner, false},
		{"status not held", 0, 30 * day, TargetUserStatusComeback, false},
		{"campaign over", 0, 19 * day, TargetUserStatusAll, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isActiveFor(f, tt.start, tt.end, tt.status); got != tt.want {
				t.Errorf("isActiveFor = %v, want %v", got, tt.want)
			}
		})
	}
}
