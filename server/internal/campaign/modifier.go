package campaign

import "math/rand"

type rateEffect struct {
	replacesBase bool
	permil       int32
}

type RateBonus struct {
	effects []rateEffect
}

func (b RateBonus) Apply(basePermil int32) int32 {
	if len(b.effects) == 0 {
		return basePermil
	}

	best := b.effects[0].resolve(basePermil)
	for _, e := range b.effects[1:] {
		best = max(best, e.resolve(basePermil))
	}

	return clampPermil(best)
}

func (e rateEffect) resolve(basePermil int32) int32 {
	if e.replacesBase {
		return e.permil
	}

	return basePermil + e.permil
}

type StaminaMul struct {
	permil int32
}

func (m StaminaMul) Apply(base int32) int32 {
	if m.permil == 1000 {
		return base
	}
	return int32(int64(base) * int64(m.permil) / 1000)
}

type DropRateMul struct {
	ratePermil  int32
	countPermil int32
}

func (m DropRateMul) Apply(base int32) int32 {
	whole, remainderPermil := m.split(base)
	if rand.Int31n(1000) < remainderPermil {
		whole++
	}

	return whole
}

func (m DropRateMul) split(base int32) (whole, remainderPermil int32) {
	scaled := int64(base) * int64(1000+m.ratePermil) * int64(1000+m.countPermil)

	return int32(scaled / 1_000_000), int32(scaled % 1_000_000 / 1000)
}

type ClearGoldMul struct {
	bonusPermil int32
}

func (m ClearGoldMul) Apply(base int32) int32 {
	return int32(int64(base) * int64(1000+m.bonusPermil) / 1000)
}

type BonusDrop struct {
	PossessionType int32
	PossessionId   int32
	Count          int32
}

func clampPermil(v int32) int32 {
	if v < 0 {
		return 0
	}
	if v > 1000 {
		return 1000
	}
	return v
}
