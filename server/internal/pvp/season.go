package pvp

import (
	"lunar-tear/server/internal/gametime"
	"lunar-tear/server/internal/masterdata"
)

const (
	WeekMillis       int64 = 7 * 24 * 60 * 60 * 1000
	defaultGroupId   int32 = 1
	lastMillisOfWeek int64 = WeekMillis - 1
)

func SeasonAt(seasons []masterdata.EntityMPvpSeason, atMillis int64) (masterdata.EntityMPvpSeason, bool) {
	var found masterdata.EntityMPvpSeason
	ok := false

	for _, season := range seasons {
		if season.IsInvalid || atMillis < season.SeasonStartDatetime || atMillis > season.SeasonEndDatetime {
			continue
		}
		if !ok || season.SeasonStartDatetime > found.SeasonStartDatetime {
			found = season
			ok = true
		}
	}

	return found, ok
}

func SeasonAtOrBefore(seasons []masterdata.EntityMPvpSeason, atMillis int64) (masterdata.EntityMPvpSeason, bool) {
	if season, ok := SeasonAt(seasons, atMillis); ok {
		return season, true
	}

	var found masterdata.EntityMPvpSeason
	ok := false

	for _, season := range seasons {
		if season.IsInvalid || season.SeasonStartDatetime > atMillis {
			continue
		}
		if !ok || season.SeasonStartDatetime > found.SeasonStartDatetime {
			found = season
			ok = true
		}
	}

	return found, ok
}

func SeasonById(seasons []masterdata.EntityMPvpSeason, seasonId int32) (masterdata.EntityMPvpSeason, bool) {
	for _, season := range seasons {
		if season.PvpSeasonId == seasonId {
			return season, true
		}
	}

	return masterdata.EntityMPvpSeason{}, false
}

func SeasonOfWeek(seasons []masterdata.EntityMPvpSeason, atMillis int64) (masterdata.EntityMPvpSeason, bool) {
	weekStart := gametime.WeeklyVersion(atMillis)

	if season, ok := SeasonAt(seasons, weekStart+lastMillisOfWeek); ok {
		return season, true
	}

	return SeasonAt(seasons, weekStart)
}

func SeasonGroupId(catalog *masterdata.PvpCatalog, season masterdata.EntityMPvpSeason) int32 {
	groupIds := catalog.GroupIdsByGrouping[season.PvpSeasonGroupingId]

	switch len(groupIds) {
	case 0:
		return 0
	case 1:
		return groupIds[0]
	default:
		return defaultGroupId
	}
}
