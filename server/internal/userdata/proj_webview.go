package userdata

import (
	"sort"

	"lunar-tear/server/internal/store"
	"lunar-tear/server/internal/utils"
)

func init() {
	register("IUserWebviewPanelMission", func(user store.UserState) string {
		pageIds := make([]int, 0, len(user.WebviewPanelMissions))
		for pageId := range user.WebviewPanelMissions {
			pageIds = append(pageIds, int(pageId))
		}
		sort.Ints(pageIds)

		records := make([]map[string]any, 0, len(pageIds))
		for _, pageId := range pageIds {
			row := user.WebviewPanelMissions[int32(pageId)]
			records = append(records, map[string]any{
				"userId":                    user.UserId,
				"webviewPanelMissionPageId": row.WebviewPanelMissionPageId,
				"rewardReceiveDatetime":     row.RewardReceiveDatetime,
				"latestVersion":             row.LatestVersion,
			})
		}
		s, _ := utils.EncodeJSONMaps(records...)

		return s
	})
}
