package gametime

import "time"

const clientDayStartUTC = 8 * time.Hour

func Now() time.Time {
	return time.Now().UTC()
}

func NowMillis() int64 {
	return Now().UnixMilli()
}

func StartOfDayMillis() int64 {
	return StartOfDayMillisAt(NowMillis())
}

func StartOfDayMillisAt(millis int64) int64 {
	t := time.UnixMilli(millis).UTC().Add(-clientDayStartUTC)
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC).Add(clientDayStartUTC).UnixMilli()
}

// The client's base time zone is 8h behind UTC; the day boundary sits at its midnight.
func BaseTime(millis int64) time.Time {
	return time.UnixMilli(millis).UTC().Add(-clientDayStartUTC)
}

func StartOfMonthMillisAt(millis int64) int64 {
	t := time.UnixMilli(millis).UTC().Add(-clientDayStartUTC)
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC).Add(clientDayStartUTC).UnixMilli()
}

func PreviousWeeklyVersion(weeklyVersion int64) int64 {
	return weeklyVersion - (7 * 24 * time.Hour).Milliseconds()
}

func WeeklyVersion(millis int64) int64 {
	t := time.UnixMilli(millis).UTC().Add(-clientDayStartUTC)
	weekday := int(t.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	monday := time.Date(t.Year(), t.Month(), t.Day()-(weekday-1), 0, 0, 0, 0, time.UTC)
	return monday.Add(clientDayStartUTC).UnixMilli()
}
