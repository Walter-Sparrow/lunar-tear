package campaign

func (c *Catalog) PartsRateBonus(t PartsTarget, f Filter) RateBonus {
	return c.rateBonus(f, func(targets []enhanceMatch) bool { return matchesParts(targets, t) })
}

func (c *Catalog) CostumeRateBonus(t CostumeTarget, f Filter) RateBonus {
	return c.rateBonus(f, func(targets []enhanceMatch) bool { return matchesCostume(targets, t) })
}

func (c *Catalog) WeaponRateBonus(t WeaponTarget, f Filter) RateBonus {
	return c.rateBonus(f, func(targets []enhanceMatch) bool { return matchesWeapon(targets, t) })
}

func (c *Catalog) rateBonus(f Filter, matches func([]enhanceMatch) bool) RateBonus {
	var out RateBonus
	for _, r := range c.enhance {
		if r.isActive(f) && matches(r.targets) {
			out = applyEnhanceEffect(out, r)
		}
	}

	return out
}

func applyEnhanceEffect(b RateBonus, r enhanceRow) RateBonus {
	switch r.effectType {
	case EnhanceEffectProbability:
		b.effects = append(b.effects, rateEffect{replacesBase: true, permil: r.effectValue})
	case EnhanceEffectAdditionalPerm:
		b.effects = append(b.effects, rateEffect{permil: r.effectValue})
	}
	return b
}

func matchesParts(targets []enhanceMatch, t PartsTarget) bool {
	for _, m := range targets {
		switch m.t {
		case EnhanceTargetPartsAll:
			return true
		case EnhanceTargetPartsSeriesId:
			if m.v == t.PartsGroupId {
				return true
			}
		case EnhanceTargetPartsId:
			if m.v == t.PartsId {
				return true
			}
		}
	}
	return false
}

func matchesCostume(targets []enhanceMatch, t CostumeTarget) bool {
	for _, m := range targets {
		switch m.t {
		case EnhanceTargetCostumeAll:
			return true
		case EnhanceTargetCostumeCharacterId:
			if m.v == t.CharacterId {
				return true
			}
		case EnhanceTargetCostumeSkillfulWeapon:
			if m.v == t.SkillfulWeaponType {
				return true
			}
		case EnhanceTargetCostumeId:
			if m.v == t.CostumeId {
				return true
			}
		}
	}
	return false
}

func matchesWeapon(targets []enhanceMatch, t WeaponTarget) bool {
	for _, m := range targets {
		switch m.t {
		case EnhanceTargetWeaponAll:
			return true
		case EnhanceTargetWeaponTypeId:
			if m.v == t.WeaponType {
				return true
			}
		case EnhanceTargetWeaponAttributeTypeId:
			if m.v == t.AttributeType {
				return true
			}
		case EnhanceTargetWeaponId:
			if m.v == t.WeaponId {
				return true
			}
		}
	}
	return false
}
