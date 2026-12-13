package missionflow

func observeRaisedCostumeLevel(v *updateView, t *target) (int32, bool) {
	return highestObserved(v.raisedCostumeLevels(), t)
}

func observeRaisedWeaponLevel(v *updateView, t *target) (int32, bool) {
	return highestObserved(v.raisedWeaponLevels(), t)
}

func observePvpStreakStep(v *updateView, _ *target) (int32, bool) {
	if !pvpConcluded(v) {
		return 0, false
	}
	if pvpWon(v) {
		return 1, true
	}

	return 0, true
}

func highestObserved(levelById map[int32]int32, t *target) (int32, bool) {
	var best int32
	if t == nil {
		for _, level := range levelById {
			best = max(best, level)
		}

		return best, best > 0
	}

	for _, id := range t.Ids {
		best = max(best, levelById[id])
	}

	return best, best > 0
}

func (v *updateView) raisedCostumeLevels() map[int32]int32 {
	if v.raisedCostumes == nil {
		v.raisedCostumes = make(map[int32]int32)
		for uuid, costume := range v.user.Costumes {
			if previous, existed := v.before.Costumes[uuid]; existed && costume.Level > previous.Level {
				v.raisedCostumes[costume.CostumeId] = max(v.raisedCostumes[costume.CostumeId], costume.Level)
			}
		}
	}

	return v.raisedCostumes
}

func (v *updateView) raisedWeaponLevels() map[int32]int32 {
	if v.raisedWeapons == nil {
		v.raisedWeapons = make(map[int32]int32)
		for uuid, weapon := range v.user.Weapons {
			if previous, existed := v.before.Weapons[uuid]; existed && weapon.Level > previous.Level {
				v.raisedWeapons[weapon.WeaponId] = max(v.raisedWeapons[weapon.WeaponId], weapon.Level)
			}
		}
	}

	return v.raisedWeapons
}
