package masterdata

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"lunar-tear/server/internal/gametime"
)

type cronField struct {
	any     bool
	allowed map[int]bool
}

func (f cronField) matches(value int) bool {
	return f.any || f.allowed[value]
}

type questCron struct {
	second, minute, hour, dayOfMonth, month, dayOfWeek cronField
}

var cronWeekdays = map[string]int{
	"SUN": int(time.Sunday), "MON": int(time.Monday), "TUE": int(time.Tuesday), "WED": int(time.Wednesday),
	"THU": int(time.Thursday), "FRI": int(time.Friday), "SAT": int(time.Saturday),
}

func parseCronField(text string, names map[string]int) (cronField, error) {
	if text == "*" {
		return cronField{any: true}, nil
	}

	value := func(token string) (int, error) {
		if n, ok := names[token]; ok {
			return n, nil
		}

		return strconv.Atoi(token)
	}

	field := cronField{allowed: make(map[int]bool)}
	for _, part := range strings.Split(text, ",") {
		lo, hi, isRange := strings.Cut(part, "-")
		from, err := value(lo)
		if err != nil {
			return cronField{}, fmt.Errorf("cron field %q: %w", text, err)
		}

		to := from
		if isRange {
			if to, err = value(hi); err != nil {
				return cronField{}, fmt.Errorf("cron field %q: %w", text, err)
			}
		}

		for v := from; v <= to; v++ {
			field.allowed[v] = true
		}
	}

	return field, nil
}

func parseQuestCron(expression string) (questCron, error) {
	tokens := strings.Fields(expression)
	if len(tokens) != 6 {
		return questCron{}, fmt.Errorf("cron %q: want 6 fields, got %d", expression, len(tokens))
	}

	var out questCron
	targets := []*cronField{&out.second, &out.minute, &out.hour, &out.dayOfMonth, &out.month, &out.dayOfWeek}
	for i, target := range targets {
		var names map[string]int
		if i == len(targets)-1 {
			names = cronWeekdays
		}

		field, err := parseCronField(tokens[i], names)
		if err != nil {
			return questCron{}, err
		}

		*target = field
	}

	return out, nil
}

func (c questCron) matches(base time.Time) bool {
	return c.second.matches(base.Second()) && c.minute.matches(base.Minute()) && c.hour.matches(base.Hour()) &&
		c.dayOfMonth.matches(base.Day()) && c.month.matches(int(base.Month())) && c.dayOfWeek.matches(int(base.Weekday()))
}

type questSchedule struct {
	startMillis int64
	endMillis   int64
	cron        questCron
}

func (s questSchedule) openAt(millis int64) bool {
	return s.startMillis <= millis && millis <= s.endMillis && s.cron.matches(gametime.BaseTime(millis))
}

// A quest without any schedule row is always open.
func questOpenAt(schedules []questSchedule, millis int64) bool {
	if len(schedules) == 0 {
		return true
	}

	for _, schedule := range schedules {
		if schedule.openAt(millis) {
			return true
		}
	}

	return false
}
