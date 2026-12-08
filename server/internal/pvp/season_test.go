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

func TestSeasonLookups(t *testing.T) {
	invalid := season(3, 300, 1000)
	invalid.IsInvalid = true
	overlapping := []masterdata.EntityMPvpSeason{season(1, 100, 1000), season(2, 200, 1000), invalid}
	gap := []masterdata.EntityMPvpSeason{season(1, 100, 200), season(2, 300, 400)}

	tests := []struct {
		name         string
		seasons      []masterdata.EntityMPvpSeason
		at           int64
		wantAt       int32
		wantOrBefore int32
	}{
		{"the latest start wins among overlapping rows and invalid rows are skipped", overlapping, 500, 2, 2},
		{"start and end are inclusive", overlapping, 100, 1, 1},
		{"before the first row", gap, 99, 0, 0},
		{"inside a gap", gap, 250, 0, 1},
		{"after the last row", gap, 401, 0, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, ok := SeasonAt(tt.seasons, tt.at); ok != (tt.wantAt != 0) || got.PvpSeasonId != tt.wantAt {
				t.Errorf("SeasonAt = %d, %v, want %d", got.PvpSeasonId, ok, tt.wantAt)
			}
			if got, ok := SeasonAtOrBefore(tt.seasons, tt.at); ok != (tt.wantOrBefore != 0) || got.PvpSeasonId != tt.wantOrBefore {
				t.Errorf("SeasonAtOrBefore = %d, %v, want %d", got.PvpSeasonId, ok, tt.wantOrBefore)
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
		{"the season active at the week end wins", []masterdata.EntityMPvpSeason{season(1, 0, wednesday), season(2, thursday, farFuture)}, monday, 2},
		{"falls back to the season at the week start", []masterdata.EntityMPvpSeason{season(1, 0, wednesday), season(2, nextMonday+1, farFuture)}, monday, 1},
		{"a week inside a gap", []masterdata.EntityMPvpSeason{season(1, 0, monday-1), season(2, nextMonday, farFuture)}, monday, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, ok := SeasonOfWeek(tt.seasons, tt.at); ok != (tt.want != 0) || got.PvpSeasonId != tt.want {
				t.Errorf("SeasonOfWeek = %d, %v, want %d", got.PvpSeasonId, ok, tt.want)
			}
		})
	}
}

func TestSeasonGroupId(t *testing.T) {
	catalog := &masterdata.PvpCatalog{GroupIdsByGrouping: map[int32][]int32{1: {7}, 2: {3, 4, 5}}}

	for grouping, want := range map[int32]int32{1: 7, 2: 1, 9: 0} {
		if got := SeasonGroupId(catalog, masterdata.EntityMPvpSeason{PvpSeasonGroupingId: grouping}); got != want {
			t.Errorf("SeasonGroupId(%d) = %d, want %d", grouping, got, want)
		}
	}
}
