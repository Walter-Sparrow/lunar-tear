package pvp

import (
	"testing"
	"time"

	"lunar-tear/server/internal/masterdata"
)

func ms(year int, month time.Month, day, hour int) int64 {
	return time.Date(year, month, day, hour, 0, 0, 0, time.UTC).UnixMilli()
}

func season(id int32, start, end int64) masterdata.EntityMPvpSeason {
	return masterdata.EntityMPvpSeason{PvpSeasonId: id, SeasonStartDatetime: start, SeasonEndDatetime: end}
}

func TestSeasonAt(t *testing.T) {
	invalid := season(3, 300, 1000)
	invalid.IsInvalid = true

	tests := []struct {
		name    string
		seasons []masterdata.EntityMPvpSeason
		at      int64
		want    int32
	}{
		{"latest start wins among overlapping rows", []masterdata.EntityMPvpSeason{season(2, 200, 1000), season(1, 100, 1000), season(4, 400, 1000)}, 500, 4},
		{"earlier row stays active before a later start", []masterdata.EntityMPvpSeason{season(1, 100, 1000), season(2, 200, 1000)}, 150, 1},
		{"invalid rows are skipped", []masterdata.EntityMPvpSeason{season(1, 100, 1000), invalid}, 500, 1},
		{"start is inclusive", []masterdata.EntityMPvpSeason{season(1, 100, 1000)}, 100, 1},
		{"end is inclusive", []masterdata.EntityMPvpSeason{season(1, 100, 1000)}, 1000, 1},
		{"before the first row", []masterdata.EntityMPvpSeason{season(1, 100, 1000)}, 99, 0},
		{"gap between seasons", []masterdata.EntityMPvpSeason{season(1, 100, 200), season(2, 300, 400)}, 250, 0},
		{"after the last row", []masterdata.EntityMPvpSeason{season(1, 100, 200), season(2, 300, 400)}, 401, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := SeasonAt(tt.seasons, tt.at)
			if ok != (tt.want != 0) || got.PvpSeasonId != tt.want {
				t.Errorf("SeasonAt = %d, %v, want %d", got.PvpSeasonId, ok, tt.want)
			}
		})
	}
}

func TestSeasonAtOrBefore(t *testing.T) {
	invalid := season(3, 300, 1000)
	invalid.IsInvalid = true

	tests := []struct {
		name    string
		seasons []masterdata.EntityMPvpSeason
		at      int64
		want    int32
	}{
		{"active season wins", []masterdata.EntityMPvpSeason{season(1, 100, 200), season(2, 150, 1000)}, 180, 2},
		{"gap falls back to the season that ended last", []masterdata.EntityMPvpSeason{season(1, 100, 200), season(2, 300, 400)}, 250, 1},
		{"after the last row", []masterdata.EntityMPvpSeason{season(1, 100, 200), season(2, 300, 400)}, 500, 2},
		{"invalid rows are skipped", []masterdata.EntityMPvpSeason{season(1, 100, 200), invalid}, 500, 1},
		{"before the first row", []masterdata.EntityMPvpSeason{season(1, 100, 200)}, 50, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := SeasonAtOrBefore(tt.seasons, tt.at)
			if ok != (tt.want != 0) || got.PvpSeasonId != tt.want {
				t.Errorf("SeasonAtOrBefore = %d, %v, want %d", got.PvpSeasonId, ok, tt.want)
			}
		})
	}
}

func TestSeasonOfWeek(t *testing.T) {
	monday := ms(2026, time.June, 1, 8)
	wednesday := ms(2026, time.June, 3, 8)
	thursday := ms(2026, time.June, 4, 8)
	nextMonday := ms(2026, time.June, 8, 8)
	farFuture := ms(2030, time.January, 1, 0)

	tests := []struct {
		name    string
		seasons []masterdata.EntityMPvpSeason
		at      int64
		want    int32
	}{
		{"season active at week end wins", []masterdata.EntityMPvpSeason{season(1, 0, wednesday), season(2, thursday, farFuture)}, monday, 2},
		{"query time inside the week is normalized", []masterdata.EntityMPvpSeason{season(1, 0, wednesday), season(2, thursday, farFuture)}, thursday, 2},
		{"falls back to the season at week start", []masterdata.EntityMPvpSeason{season(1, 0, wednesday), season(2, nextMonday+1, farFuture)}, monday, 1},
		{"week entirely inside a gap", []masterdata.EntityMPvpSeason{season(1, 0, monday-1), season(2, nextMonday, farFuture)}, monday, 0},
		{"week after the last season", []masterdata.EntityMPvpSeason{season(1, 0, monday-1)}, monday, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := SeasonOfWeek(tt.seasons, tt.at)
			if ok != (tt.want != 0) || got.PvpSeasonId != tt.want {
				t.Errorf("SeasonOfWeek = %d, %v, want %d", got.PvpSeasonId, ok, tt.want)
			}
		})
	}
}

func TestSeasonGroupId(t *testing.T) {
	catalog := &masterdata.PvpCatalog{GroupIdsByGrouping: map[int32][]int32{
		1: {7},
		2: {3, 4, 5},
	}}

	tests := []struct {
		name     string
		grouping int32
		want     int32
	}{
		{"single group", 1, 7},
		{"several groups use group 1", 2, 1},
		{"unknown grouping", 9, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SeasonGroupId(catalog, masterdata.EntityMPvpSeason{PvpSeasonGroupingId: tt.grouping})
			if got != tt.want {
				t.Errorf("SeasonGroupId = %d, want %d", got, tt.want)
			}
		})
	}
}
