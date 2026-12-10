package userdata

import (
	"lunar-tear/server/internal/store"
	"lunar-tear/server/internal/utils"
)

func init() {
	register("IUserBeginnerCampaign", func(user store.UserState) string {
		if user.BeginnerCampaign.BeginnerCampaignId == 0 {
			return "[]"
		}

		s, _ := utils.EncodeJSONMaps(map[string]any{
			"userId":                   user.UserId,
			"beginnerCampaignId":       user.BeginnerCampaign.BeginnerCampaignId,
			"campaignRegisterDatetime": user.BeginnerCampaign.CampaignRegisterDatetime,
			"latestVersion":            user.BeginnerCampaign.LatestVersion,
		})

		return s
	})
	register("IUserComebackCampaign", func(user store.UserState) string {
		if user.ComebackCampaign.ComebackCampaignId == 0 {
			return "[]"
		}

		s, _ := utils.EncodeJSONMaps(map[string]any{
			"userId":             user.UserId,
			"comebackCampaignId": user.ComebackCampaign.ComebackCampaignId,
			"comebackDatetime":   user.ComebackCampaign.ComebackDatetime,
			"latestVersion":      user.ComebackCampaign.LatestVersion,
		})

		return s
	})
}
