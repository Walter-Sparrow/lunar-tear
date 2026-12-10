package userdata

import (
	"lunar-tear/server/internal/store"
	"lunar-tear/server/internal/utils"
)

func init() {
	register("IUserWebviewPanelMission", func(user store.UserState) string {
		pageIds := masterRefs().webviewPanelMission.PageIds
		records := make([]map[string]any, 0, len(pageIds))
		for _, pageId := range pageIds {
			records = append(records, map[string]any{
				"userId":                    user.UserId,
				"webviewPanelMissionPageId": pageId,
				"rewardReceiveDatetime":     user.GameStartDatetime,
				"latestVersion":             user.GameStartDatetime,
			})
		}
		s, _ := utils.EncodeJSONMaps(records...)
		return s
	})
}
