package store

type LibraryCounts struct {
	Characters int32
	Weapons    int32
	Companions int32
	Memoirs    int32
}

func (c LibraryCounts) Total() int32 {
	return c.Characters + c.Weapons + c.Companions + c.Memoirs
}

func CountLibrary(user *UserState) LibraryCounts {
	costumeIds := make(map[int32]struct{}, len(user.Costumes))
	for _, costume := range user.Costumes {
		costumeIds[costume.CostumeId] = struct{}{}
	}

	companionIds := make(map[int32]struct{}, len(user.Companions))
	for _, companion := range user.Companions {
		companionIds[companion.CompanionId] = struct{}{}
	}

	return LibraryCounts{
		Characters: int32(len(costumeIds)),
		Weapons:    int32(len(user.WeaponNotes)),
		Companions: int32(len(companionIds)),
		Memoirs:    int32(len(user.PartsGroupNotes)),
	}
}
