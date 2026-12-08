package partslottery

import (
	"math/rand"
	"slices"

	"lunar-tear/server/internal/model"
)

type Stat struct {
	Kind        model.StatusKindType
	Calculation model.StatusCalculationType
}

type SubStatus struct {
	LotteryId int32
	Stat      Stat
	Value     int32
}

const (
	statsPerBand = 9
	rarityTiers  = 4
)

type valueRange struct {
	min, max, step int32
}

func (r valueRange) roll() int32 {
	return r.min + rand.Int31n((r.max-r.min)/r.step+1)*r.step
}

type statRow struct {
	stat         Stat
	mainPosition int32
	subPosition  int32
	mainWeights  [6]int32
	values       [rarityTiers]valueRange
	raises       [rarityTiers]valueRange
}

var statRows = []statRow{
	{
		stat:         Stat{model.StatusKindTypeAttack, model.StatusCalculationTypeAdd},
		mainPosition: 1, subPosition: 1,
		mainWeights: [6]int32{1, 1, 1, 3, 1, 1},
		values:      [rarityTiers]valueRange{{3, 18, 1}, {12, 27, 1}, {21, 36, 1}, {30, 45, 1}},
		raises:      [rarityTiers]valueRange{{3, 18, 1}, {12, 27, 1}, {21, 36, 1}, {28, 45, 1}},
	},
	{
		stat:         Stat{model.StatusKindTypeVitality, model.StatusCalculationTypeAdd},
		mainPosition: 2, subPosition: 2,
		mainWeights: [6]int32{1, 1, 1, 1, 3, 1},
		values:      [rarityTiers]valueRange{{3, 18, 1}, {12, 27, 1}, {21, 36, 1}, {30, 45, 1}},
		raises:      [rarityTiers]valueRange{{3, 18, 1}, {12, 27, 1}, {21, 36, 1}, {28, 45, 1}},
	},
	{
		stat:         Stat{model.StatusKindTypeHp, model.StatusCalculationTypeAdd},
		mainPosition: 6, subPosition: 3,
		mainWeights: [6]int32{1, 1, 1, 1, 1, 3},
		values:      [rarityTiers]valueRange{{200, 275, 5}, {350, 425, 5}, {500, 575, 5}, {650, 725, 5}},
		raises:      [rarityTiers]valueRange{{200, 300, 5}, {350, 450, 5}, {500, 600, 5}, {650, 750, 5}},
	},
	{
		stat:         Stat{model.StatusKindTypeAttack, model.StatusCalculationTypeMultiply},
		mainPosition: 3, subPosition: 4,
		mainWeights: [6]int32{1, 1, 1, 3, 1, 1},
		values:      [rarityTiers]valueRange{{5, 5, 5}, {5, 10, 5}, {10, 20, 5}, {15, 25, 5}},
		raises:      [rarityTiers]valueRange{{5, 5, 5}, {5, 10, 5}, {5, 15, 5}, {10, 20, 5}},
	},
	{
		stat:         Stat{model.StatusKindTypeVitality, model.StatusCalculationTypeMultiply},
		mainPosition: 4, subPosition: 5,
		mainWeights: [6]int32{1, 1, 1, 1, 3, 1},
		values:      [rarityTiers]valueRange{{5, 5, 5}, {5, 10, 5}, {10, 20, 5}, {15, 25, 5}},
		raises:      [rarityTiers]valueRange{{5, 5, 5}, {5, 10, 5}, {5, 15, 5}, {10, 20, 5}},
	},
	{
		stat:         Stat{model.StatusKindTypeHp, model.StatusCalculationTypeMultiply},
		mainPosition: 5, subPosition: 6,
		mainWeights: [6]int32{1, 1, 1, 1, 1, 3},
		values:      [rarityTiers]valueRange{{5, 5, 5}, {5, 10, 5}, {10, 20, 5}, {15, 25, 5}},
		raises:      [rarityTiers]valueRange{{5, 5, 5}, {5, 10, 5}, {5, 15, 5}, {10, 20, 5}},
	},
	{
		stat:         Stat{model.StatusKindTypeCriticalRatio, model.StatusCalculationTypeAdd},
		mainPosition: 7, subPosition: 7,
		mainWeights: [6]int32{0, 1, 0, 0, 0, 0},
		values:      [rarityTiers]valueRange{{10, 20, 5}, {10, 30, 5}, {20, 40, 5}, {30, 50, 5}},
		raises:      [rarityTiers]valueRange{{10, 20, 5}, {10, 20, 5}, {10, 20, 5}, {20, 30, 5}},
	},
	{
		stat:         Stat{model.StatusKindTypeCriticalAttack, model.StatusCalculationTypeAdd},
		mainPosition: 8, subPosition: 8,
		mainWeights: [6]int32{0, 1, 0, 0, 0, 0},
		values:      [rarityTiers]valueRange{{10, 30, 5}, {20, 40, 5}, {30, 50, 5}, {40, 60, 5}},
		raises:      [rarityTiers]valueRange{{10, 30, 5}, {20, 40, 5}, {20, 40, 5}, {40, 60, 5}},
	},
	{
		stat:         Stat{model.StatusKindTypeAgility, model.StatusCalculationTypeAdd},
		mainPosition: 9, subPosition: 9,
		mainWeights: [6]int32{0, 0, 1, 0, 0, 0},
		values:      [rarityTiers]valueRange{{3, 5, 1}, {5, 7, 1}, {7, 9, 1}, {9, 12, 1}},
		raises:      [rarityTiers]valueRange{{3, 5, 1}, {5, 7, 1}, {7, 9, 1}, {9, 12, 1}},
	},
}

type weightedCount struct {
	count, weight int32
}

var initialCounts = map[int32][]weightedCount{
	1: {{1, 1}},
	3: {{1, 4}, {2, 3}, {3, 1}, {4, 1}},
	4: {{3, 2}, {4, 1}},
	5: {{4, 1}},
}

type subGroup struct {
	band       int32
	valuesTier int
}

var subGroups = map[int32]subGroup{
	1:  {band: 0, valuesTier: 0},
	2:  {band: 1, valuesTier: 1},
	3:  {band: 2, valuesTier: 2},
	4:  {band: 3, valuesTier: 3},
	11: {band: 4, valuesTier: 0},
	12: {band: 5, valuesTier: 1},
}

const (
	subSlotLevelStep = 3
	subSlotCount     = 4

	subStatusRaiseLevel = 15
)

func RollMainStatusId(mainLotteryGroupId int32) int32 {
	tier, slot := mainLotteryGroupId/10, mainLotteryGroupId%10
	row := statRows[pickWeighted(len(statRows), func(i int) int32 { return statRows[i].mainWeights[slot-1] })]

	return rarityTiers*(row.mainPosition-1) + tier
}

func RollInitialSubStatusCount(initialLotteryId int32) int32 {
	counts := initialCounts[initialLotteryId]
	if len(counts) == 0 {
		return 0
	}

	return counts[pickWeighted(len(counts), func(i int) int32 { return counts[i].weight })].count
}

func RollSubStatus(subLotteryGroupId int32, taken []Stat) (SubStatus, bool) {
	group, ok := subGroups[subLotteryGroupId]
	if !ok {
		return SubStatus{}, false
	}

	var candidates []statRow
	for _, row := range statRows {
		if !slices.Contains(taken, row.stat) {
			candidates = append(candidates, row)
		}
	}
	if len(candidates) == 0 {
		return SubStatus{}, false
	}

	row := candidates[rand.Intn(len(candidates))]

	return SubStatus{
		LotteryId: statsPerBand*group.band + row.subPosition,
		Stat:      row.stat,
		Value:     row.values[group.valuesTier].roll(),
	}, true
}

func RollSubStatusRaise(subLotteryGroupId int32, stat Stat) (int32, bool) {
	group, ok := subGroups[subLotteryGroupId]
	if !ok {
		return 0, false
	}

	for _, row := range statRows {
		if row.stat == stat {
			return row.raises[group.valuesTier].roll(), true
		}
	}

	return 0, false
}

func SubStatusActionOf(level int32, slotFilled func(slot int32) bool) (openSlot int32, raise bool) {
	if level == subStatusRaiseLevel {
		return 0, true
	}

	slot := level / subSlotLevelStep
	if level%subSlotLevelStep != 0 || slot < 1 || slot > subSlotCount {
		return 0, false
	}
	if slotFilled(slot) {
		return 0, true
	}

	return slot, false
}

func pickWeighted(n int, weight func(i int) int32) int {
	var total int32
	for i := range n {
		total += weight(i)
	}

	roll := rand.Int31n(total)
	for i := 0; ; i++ {
		roll -= weight(i)
		if roll < 0 {
			return i
		}
	}
}
