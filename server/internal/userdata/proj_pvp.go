package userdata

import (
	"sort"

	"lunar-tear/server/internal/store"
	"lunar-tear/server/internal/utils"
)

func init() {
	register("IUserPvpStatus", func(user store.UserState) string {
		s, _ := utils.EncodeJSONMaps(map[string]any{
			"userId":                              user.UserId,
			"staminaMilliValue":                   user.PvpStatus.StaminaMilliValue,
			"staminaUpdateDatetime":               user.PvpStatus.StaminaUpdateDatetime,
			"latestRewardReceivePvpSeasonId":      user.PvpStatus.LatestRewardReceivePvpSeasonId,
			"latestRewardReceivePvpWeeklyVersion": user.PvpStatus.LatestRewardReceivePvpWeeklyVersion,
			"winStreakCount":                      user.PvpStatus.WinStreakCount,
			"winStreakCountUpdateDatetime":        user.PvpStatus.WinStreakCountUpdateDatetime,
			"latestVersion":                       user.PvpStatus.LatestVersion,
		})
		return s
	})

	register("IUserPvpDefenseDeck", func(user store.UserState) string {
		if user.PvpDefenseDeck.UserDeckNumber == 0 {
			return "[]"
		}

		s, _ := utils.EncodeJSONMaps(map[string]any{
			"userId":         user.UserId,
			"userDeckNumber": user.PvpDefenseDeck.UserDeckNumber,
			"latestVersion":  user.PvpDefenseDeck.LatestVersion,
		})
		return s
	})

	register("IUserPvpWeeklyResult", func(user store.UserState) string {
		if len(user.PvpWeeklyResults) == 0 {
			return "[]"
		}

		versions := make([]int64, 0, len(user.PvpWeeklyResults))
		for v := range user.PvpWeeklyResults {
			versions = append(versions, v)
		}
		sort.Slice(versions, func(i, j int) bool { return versions[i] < versions[j] })

		records := make([]map[string]any, 0, len(versions))
		for _, v := range versions {
			r := user.PvpWeeklyResults[v]
			records = append(records, map[string]any{
				"userId":           user.UserId,
				"pvpWeeklyVersion": v,
				"pvpSeasonId":      r.PvpSeasonId,
				"groupId":          r.GroupId,
				"finalPoint":       r.FinalPoint,
				"finalRank":        r.FinalRank,
				"latestVersion":    r.LatestVersion,
			})
		}

		s, _ := utils.EncodeJSONMaps(records...)
		return s
	})
}
