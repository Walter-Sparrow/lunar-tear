package campaign

import (
	"testing"

	"lunar-tear/server/internal/model"
)

func TestDropBonusForDrop(t *testing.T) {
	material := itemKey{model.PossessionTypeMaterial, 330001}
	other := itemKey{model.PossessionTypeMaterial, 100001}

	rate := func(permil int32, items map[itemKey]bool) itemDropEffect {
		return itemDropEffect{effectType: model.ImportantItemEffectTypeDropRate, permil: permil, items: items}
	}
	count := func(permil int32, items map[itemKey]bool) itemDropEffect {
		return itemDropEffect{effectType: model.ImportantItemEffectTypeDropCount, permil: permil, items: items}
	}
	onlyMaterial := map[itemKey]bool{material: true}

	tests := []struct {
		name  string
		bonus DropBonus
		drop  itemKey
		want  DropRateMul
	}{
		{"nothing applies", DropBonus{}, material, DropRateMul{}},
		{"an item group limits the drop", DropBonus{owned: []itemDropEffect{rate(500, onlyMaterial)}}, other, DropRateMul{}},
		{"group zero covers every drop", DropBonus{owned: []itemDropEffect{count(1000, nil)}}, other, DropRateMul{countPermil: 1000}},
		{"the stronger owned effect wins", DropBonus{owned: []itemDropEffect{rate(500, nil), rate(800, nil)}}, material, DropRateMul{ratePermil: 800}},
		{"a stronger campaign beats the item", DropBonus{campaignRate: 1000, owned: []itemDropEffect{rate(500, nil)}}, material, DropRateMul{ratePermil: 1000}},
		{"a stronger item beats the campaign", DropBonus{campaignCount: 500, owned: []itemDropEffect{count(1000, onlyMaterial)}}, material, DropRateMul{countPermil: 1000}},
		{"rate and count are chosen separately", DropBonus{campaignRate: 300, owned: []itemDropEffect{count(500, nil)}}, material, DropRateMul{ratePermil: 300, countPermil: 500}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.bonus.ForDrop(tt.drop.possessionType, tt.drop.possessionId); got != tt.want {
				t.Errorf("ForDrop = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestMatchesItemQuest(t *testing.T) {
	hard := QuestTarget{QuestId: 10001, QuestType: QuestTypeMainQuest, ChapterId: 2, DifficultyType: 2}
	daily := QuestTarget{QuestId: 100009, QuestType: QuestTypeEventQuest, EventQuestType: 4, ChapterId: 7}

	tests := []struct {
		name   string
		target itemQuestMatch
		quest  QuestTarget
		want   bool
	}{
		{"main chapter", itemQuestMatch{model.ImportantItemEffectTargetQuestGroupTypeMainQuestChapterId, 2}, hard, true},
		{"difficulty matches a main quest", itemQuestMatch{model.ImportantItemEffectTargetQuestGroupTypeMainQuestDifficulty, 2}, hard, true},
		{"another difficulty", itemQuestMatch{model.ImportantItemEffectTargetQuestGroupTypeMainQuestDifficulty, 3}, hard, false},
		{"difficulty ignores event quests", itemQuestMatch{model.ImportantItemEffectTargetQuestGroupTypeMainQuestDifficulty, 0}, daily, false},
		{"event quest type", itemQuestMatch{model.ImportantItemEffectTargetQuestGroupTypeEventQuestType, 4}, daily, true},
		{"sub quest id", itemQuestMatch{model.ImportantItemEffectTargetQuestGroupTypeSubQuestQuestId, 100009}, daily, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := matchesItemQuest([]itemQuestMatch{tt.target}, tt.quest); got != tt.want {
				t.Errorf("matchesItemQuest = %v, want %v", got, tt.want)
			}
		})
	}
}
