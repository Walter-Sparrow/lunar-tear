package playhistory

import (
	"lunar-tear/server/internal/gametime"
	"lunar-tear/server/internal/model"
)

const (
	dayMillis    = int64(24 * 60 * 60 * 1000)
	windowDays   = 7
	graphLevels  = 5
	levelPermil  = 200
	firstGraphId = model.PlayHistoryCategoryGreed
	lastGraphId  = model.PlayHistoryCategoryWisdom
)

type ActivityKey struct {
	Category model.PlayHistoryCategory
	Day      int64
}

type GraphPoint struct {
	Category model.PlayHistoryCategory
	Permil   int32
}

var categoryOf = func() map[model.PlayHistoryType]model.PlayHistoryCategory {
	out := map[model.PlayHistoryType]model.PlayHistoryCategory{}
	for _, group := range layout {
		for _, member := range group.members {
			out[member] = group.category
		}
	}

	return out
}()

func CategoryOf(historyType model.PlayHistoryType) (model.PlayHistoryCategory, bool) {
	category, ok := categoryOf[historyType]

	return category, ok
}

func WindowStart(nowMillis int64) int64 {
	return gametime.StartOfDayMillisAt(nowMillis) - (windowDays-1)*dayMillis
}

// The original graph formula is unknown; this is the server's own approximation of "what the player did lately".
func Graph(activity map[ActivityKey]int64, nowMillis int64) []GraphPoint {
	windowStart := WindowStart(nowMillis)

	sums := map[model.PlayHistoryCategory]int64{}
	var maxSum int64
	for key, events := range activity {
		if key.Day < windowStart {
			continue
		}

		sums[key.Category] += events
		maxSum = max(maxSum, sums[key.Category])
	}

	var points []GraphPoint
	for category := firstGraphId; category <= lastGraphId; category++ {
		var permil int32
		if maxSum > 0 {
			level := min(max((graphLevels*sums[category]+maxSum-1)/maxSum, 1), graphLevels)
			permil = int32(level-1) * levelPermil
		}

		points = append(points, GraphPoint{Category: category, Permil: permil})
	}

	return points
}
