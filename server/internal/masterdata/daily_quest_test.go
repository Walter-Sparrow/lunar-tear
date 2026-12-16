package masterdata

import (
	"testing"
	"time"

	"lunar-tear/server/internal/gametime"
	"lunar-tear/server/internal/model"
)

func millis(year int, month time.Month, day, hour, minute, second int) int64 {
	return time.Date(year, month, day, hour, minute, second, 0, time.UTC).UnixMilli()
}

func mustCron(t *testing.T, expression string) questCron {
	t.Helper()

	cron, err := parseQuestCron(expression)
	if err != nil {
		t.Fatalf("parse %q: %v", expression, err)
	}

	return cron
}

func TestQuestCronWeekdayFollowsGameDay(t *testing.T) {
	wed := mustCron(t, "* * * * * WED")

	// 2026-12-16 is a Wednesday; the game day runs 08:00 UTC to 07:59:59 UTC the next day.
	cases := []struct {
		name string
		at   int64
		want bool
	}{
		{"game day start", millis(2026, 12, 16, 8, 0, 0), true},
		{"last second of game day", millis(2026, 12, 17, 7, 59, 59), true},
		{"next game day", millis(2026, 12, 17, 8, 0, 0), false},
		{"second before game day", millis(2026, 12, 16, 7, 59, 59), false},
	}
	for _, c := range cases {
		if got := wed.matches(gametime.BaseTime(c.at)); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestQuestCronRangesAndLists(t *testing.T) {
	cron := mustCron(t, "* 0-59 6,19 1-31 * SUN")
	sundayBase := time.Date(2026, 12, 20, 19, 30, 0, 0, time.UTC)
	if !cron.matches(sundayBase) {
		t.Errorf("expected a match at hour 19 on Sunday")
	}
	if cron.matches(sundayBase.Add(time.Hour)) {
		t.Errorf("hour 20 must not match")
	}
}

func TestQuestCronRejectsMalformed(t *testing.T) {
	if _, err := parseQuestCron("* * * * *"); err == nil {
		t.Errorf("five fields must be rejected")
	}
	if _, err := parseQuestCron("* * * * * FUNDAY"); err == nil {
		t.Errorf("unknown weekday must be rejected")
	}
}

func weekdayQuests(t *testing.T, firstQuestId int32) (questIds []int32, schedules map[int32][]questSchedule) {
	t.Helper()

	schedules = make(map[int32][]questSchedule)
	for i, name := range []string{"MON", "TUE", "WED", "THU", "FRI", "SAT", "SUN"} {
		questId := firstQuestId + int32(i)
		questIds = append(questIds, questId)
		schedules[questId] = []questSchedule{{startMillis: 0, endMillis: millis(2030, 12, 31, 23, 59, 59), cron: mustCron(t, "* * * * * "+name)}}
	}

	return questIds, schedules
}

func TestDailyQuestIdsAtListsCageQuestThenChapterQuests(t *testing.T) {
	hubA, schedA := weekdayQuests(t, 310001)
	hubB, schedB := weekdayQuests(t, 320001)
	cage, schedCage := weekdayQuests(t, 300042)
	schedules := map[int32][]questSchedule{}
	for _, m := range []map[int32][]questSchedule{schedA, schedB, schedCage} {
		for k, v := range m {
			schedules[k] = v
		}
	}

	forever := int64(1) << 60
	catalog := &DailyQuestCatalog{
		targetChapterIds: map[int32][]int32{1: {310001, 320001}},
		chapterById: map[int32]EntityMEventQuestChapter{
			310001: {EventQuestChapterId: 310001, EndDatetime: forever},
			320001: {EventQuestChapterId: 320001, EndDatetime: forever},
			300012: {EventQuestChapterId: 300012, EndDatetime: forever},
		},
		questIdsByChapterId: map[int32][]int32{310001: hubA, 320001: hubB, 300012: cage},
		schedulesByQuestId:  schedules,
		cage: cageDailyQuest{
			schedules: []EntityMPortalCageAccessPointFunctionGroupSchedule{
				{AccessPointType: int32(model.PortalCageAccessPointTypeDailyQuest), AccessPointFunctionGroupId: 1043, EndDatetime: forever},
			},
			chapterIdByGroupId: map[int32]int32{1043: 300012},
		},
	}
	group := EntityMEventQuestDailyGroup{EventQuestDailyGroupTargetChapterId: 1}

	got := catalog.QuestIdsAt(group, millis(2026, 12, 16, 15, 0, 0))
	want := []int32{300044, 310003, 320003}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}

	if sunday := catalog.QuestIdsAt(group, millis(2026, 12, 20, 15, 0, 0)); sunday[0] != 300048 || sunday[1] != 310007 || sunday[2] != 320007 {
		t.Errorf("sunday: got %v", sunday)
	}
}

func TestDailyGroupAtNeedsExactlyOne(t *testing.T) {
	day := int64(24 * time.Hour / time.Millisecond)
	start := millis(2026, 12, 16, 8, 0, 0)
	groups := []EntityMEventQuestDailyGroup{
		{EventQuestDailyGroupId: 1, StartDatetime: start, EndDatetime: start + day - 1000},
		{EventQuestDailyGroupId: 2, StartDatetime: start + day, EndDatetime: start + 2*day - 1000},
	}
	catalog := &DailyQuestCatalog{groups: groups}

	if g, ok := catalog.GroupAt(start + 5000); !ok || g.EventQuestDailyGroupId != 1 {
		t.Errorf("expected group 1, got %v %v", g, ok)
	}
	if _, ok := catalog.GroupAt(start + day - 500); ok {
		t.Errorf("a gap between groups has no group")
	}

	catalog.groups = append(catalog.groups, EntityMEventQuestDailyGroup{EventQuestDailyGroupId: 3, StartDatetime: start, EndDatetime: start + 2*day})
	if _, ok := catalog.GroupAt(start + 5000); ok {
		t.Errorf("overlapping groups must yield none")
	}
}
