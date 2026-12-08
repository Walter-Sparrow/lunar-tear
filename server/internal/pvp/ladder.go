package pvp

import "math/rand"

const (
	ladderCurveStep  int32 = 12
	ladderJitterMax        = 3
	ladderCurveLimit int32 = 950
)

type ladderAnchor struct {
	position int32
	points   int32
}

// Fitted to ranking footage of the original game: rank 1 about 55,000, rank 10 about 53,500,
// rank 100 about 49,100 and rank 1,000 about 36,200. Only the first block below is hinted at
// by the footage (rank 1,000 sat just above 36,000); the other block edges are fitted guesses.
var ladderAnchors = []ladderAnchor{
	{1, 55008},
	{10, 53496},
	{100, 49104},
	{950, 36192},
}

const (
	ladderClimbMinForce int32 = 240000
	ladderClimbMaxForce int32 = 450000
	ladderWeakestForce  int32 = 10000
)

type ladderBlock struct {
	lastPosition int32
	points       int32
	minForce     int32
	maxForce     int32
}

var ladderBlocks = []ladderBlock{
	{2000, 36000, 320000, 450000},
	{2800, 29000, 220000, 320000},
	{3500, 22000, 120000, 220000},
	{4000, 18000, ladderWeakestForce, 120000},
}

func curvePoints(position int32) int32 {
	for i := 1; i < len(ladderAnchors); i++ {
		from, to := ladderAnchors[i-1], ladderAnchors[i]
		if position > to.position {
			continue
		}

		points := int64(from.points) + int64(to.points-from.points)*int64(position-from.position)/int64(to.position-from.position)

		return int32(points) / ladderCurveStep * ladderCurveStep
	}

	return ladderAnchors[len(ladderAnchors)-1].points
}

func ladderPoints(count int, rng *rand.Rand) []int32 {
	points := make([]int32, count)
	for i := range points {
		position := int32(i + 1)
		if position > ladderCurveLimit {
			points[i] = blockPoints(position)
			continue
		}

		points[i] = curvePoints(position) - ladderCurveStep*int32(rng.Intn(ladderJitterMax+1))
		if i > 0 {
			points[i] = min(points[i], points[i-1])
		}
	}

	return points
}

func blockPoints(position int32) int32 {
	for _, block := range ladderBlocks {
		if position <= block.lastPosition {
			return block.points
		}
	}

	return ladderBlocks[len(ladderBlocks)-1].points
}

func ladderForceRange(position int32) (low, high int32) {
	if position <= ladderCurveLimit {
		return ladderClimbMinForce, ladderClimbMaxForce
	}

	for _, block := range ladderBlocks {
		if position <= block.lastPosition {
			return block.minForce, block.maxForce
		}
	}

	last := ladderBlocks[len(ladderBlocks)-1]

	return last.minForce, last.maxForce
}
