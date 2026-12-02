package service

import (
	"math/rand"

	"lunar-tear/server/internal/campaign"
)

const (
	// Not in master data; the campaigns adding 200 and 400 permil were announced as doubling and tripling the chance.
	greatSuccessBaseRatePermil = int32(200)
	greatSuccessExpMultiplier  = int32(2)
)

func rollGreatSuccess(bonus campaign.RateBonus) bool {
	return rand.Intn(1000) < int(bonus.Apply(greatSuccessBaseRatePermil))
}
