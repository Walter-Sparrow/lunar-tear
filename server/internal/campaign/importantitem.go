package campaign

import (
	"fmt"

	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/utils"
)

type itemKey struct {
	possessionType model.PossessionType
	possessionId   int32
}

type itemQuestMatch struct {
	t model.ImportantItemEffectTargetQuestGroupType
	v int32
}

type itemDropEffect struct {
	importantItemId int32
	effectType      model.ImportantItemEffectType
	permil          int32
	quests          []itemQuestMatch
	items           map[itemKey]bool
	startMillis     int64
	endMillis       int64
}

type DropBonus struct {
	campaignRate  int32
	campaignCount int32
	owned         []itemDropEffect
}

func loadItemDropEffects() ([]itemDropEffect, error) {
	items, err := utils.ReadTable[masterdata.EntityMImportantItem]("m_important_item")
	if err != nil {
		return nil, err
	}
	effects, err := utils.ReadTable[masterdata.EntityMImportantItemEffect]("m_important_item_effect")
	if err != nil {
		return nil, err
	}
	rates, err := utils.ReadTable[masterdata.EntityMImportantItemEffectDropRate]("m_important_item_effect_drop_rate")
	if err != nil {
		return nil, err
	}
	counts, err := utils.ReadTable[masterdata.EntityMImportantItemEffectDropCount]("m_important_item_effect_drop_count")
	if err != nil {
		return nil, err
	}
	questGroups, err := utils.ReadTable[masterdata.EntityMImportantItemEffectTargetQuestGroup]("m_important_item_effect_target_quest_group")
	if err != nil {
		return nil, err
	}
	itemGroups, err := utils.ReadTable[masterdata.EntityMImportantItemEffectTargetItemGroup]("m_important_item_effect_target_item_group")
	if err != nil {
		return nil, err
	}

	questsByGroup := make(map[int32][]itemQuestMatch, len(questGroups))
	for _, g := range questGroups {
		questsByGroup[g.ImportantItemEffectTargetQuestGroupId] = append(questsByGroup[g.ImportantItemEffectTargetQuestGroupId], itemQuestMatch{
			t: model.ImportantItemEffectTargetQuestGroupType(g.ImportantItemEffectTargetQuestGroupType),
			v: g.TargetValue,
		})
	}

	itemsByGroup := make(map[int32]map[itemKey]bool, len(itemGroups))
	for _, g := range itemGroups {
		if itemsByGroup[g.ImportantItemEffectTargetItemGroupId] == nil {
			itemsByGroup[g.ImportantItemEffectTargetItemGroupId] = map[itemKey]bool{}
		}
		itemsByGroup[g.ImportantItemEffectTargetItemGroupId][itemKey{model.PossessionType(g.PossessionType), g.PossessionId}] = true
	}

	effectById := make(map[int32]masterdata.EntityMImportantItemEffect, len(effects))
	for _, e := range effects {
		effectById[e.ImportantItemEffectId] = e
	}
	rateById := make(map[int32]masterdata.EntityMImportantItemEffectDropRate, len(rates))
	for _, r := range rates {
		rateById[r.ImportantItemEffectDropRateId] = r
	}
	countById := make(map[int32]masterdata.EntityMImportantItemEffectDropCount, len(counts))
	for _, c := range counts {
		countById[c.ImportantItemEffectDropCountId] = c
	}

	var out []itemDropEffect
	for _, item := range items {
		effect, ok := effectById[item.ImportantItemEffectId]
		if !ok {
			continue
		}

		row := itemDropEffect{
			importantItemId: item.ImportantItemId,
			effectType:      model.ImportantItemEffectType(effect.ImportantItemEffectType),
			startMillis:     effect.StartDatetime,
			endMillis:       effect.EndDatetime,
		}

		var questGroupId, itemGroupId int32
		switch row.effectType {
		case model.ImportantItemEffectTypeDropRate:
			rate, ok := rateById[effect.ImportantItemEffectTargetId]
			if !ok {
				return nil, fmt.Errorf("important item effect %d: no drop rate row %d", effect.ImportantItemEffectId, effect.ImportantItemEffectTargetId)
			}
			row.permil, questGroupId, itemGroupId = rate.RatePermil, rate.ImportantItemEffectTargetQuestGroupId, rate.ImportantItemEffectTargetItemGroupId
		case model.ImportantItemEffectTypeDropCount:
			count, ok := countById[effect.ImportantItemEffectTargetId]
			if !ok {
				return nil, fmt.Errorf("important item effect %d: no drop count row %d", effect.ImportantItemEffectId, effect.ImportantItemEffectTargetId)
			}
			row.permil, questGroupId, itemGroupId = count.CountPermil, count.ImportantItemEffectTargetQuestGroupId, count.ImportantItemEffectTargetItemGroupId
		default:
			continue
		}

		row.quests = questsByGroup[questGroupId]
		if len(row.quests) == 0 {
			continue
		}
		if itemGroupId != 0 {
			row.items = itemsByGroup[itemGroupId]
		}

		out = append(out, row)
	}

	return out, nil
}

func (c *Catalog) QuestDropBonus(t QuestTarget, f Filter, ownedImportantItems map[int32]int32) DropBonus {
	bonus := c.CampaignDropBonus(t, f)
	bonus.owned = c.OwnedDropBonus(t, f, ownedImportantItems).owned

	return bonus
}

func (c *Catalog) CampaignDropBonus(t QuestTarget, f Filter) DropBonus {
	return DropBonus{
		campaignRate:  c.bestQuestEffectValue(QuestEffectDropRate, t, f),
		campaignCount: c.bestQuestEffectValue(QuestEffectDropCount, t, f),
	}
}

func (c *Catalog) OwnedDropBonus(t QuestTarget, f Filter, ownedImportantItems map[int32]int32) DropBonus {
	var bonus DropBonus
	for _, e := range c.itemDrops {
		if ownedImportantItems[e.importantItemId] > 0 && e.isActive(f) && matchesItemQuest(e.quests, t) {
			bonus.owned = append(bonus.owned, e)
		}
	}

	return bonus
}

// The rate and the count each take the single strongest of the campaign and the owned effects that hit this drop.
func (b DropBonus) ForDrop(possessionType model.PossessionType, possessionId int32) DropRateMul {
	drop := itemKey{possessionType, possessionId}

	return DropRateMul{
		ratePermil:  b.strongest(model.ImportantItemEffectTypeDropRate, b.campaignRate, drop),
		countPermil: b.strongest(model.ImportantItemEffectTypeDropCount, b.campaignCount, drop),
	}
}

func (b DropBonus) strongest(kind model.ImportantItemEffectType, campaignPermil int32, drop itemKey) int32 {
	best := campaignPermil
	for _, e := range b.owned {
		if e.effectType == kind && e.covers(drop) {
			best = max(best, e.permil)
		}
	}

	return best
}

func (e itemDropEffect) isActive(f Filter) bool {
	return f.NowMillis >= e.startMillis && f.NowMillis <= e.endMillis
}

func (e itemDropEffect) covers(drop itemKey) bool {
	return e.items == nil || e.items[drop]
}

func matchesItemQuest(targets []itemQuestMatch, t QuestTarget) bool {
	for _, m := range targets {
		if m.t == model.ImportantItemEffectTargetQuestGroupTypeMainQuestDifficulty {
			if t.QuestType == QuestTypeMainQuest && t.DifficultyType == m.v {
				return true
			}
			continue
		}

		// The first seven target types carry the same values as the campaign target types.
		if matchesQuest([]questMatch{{t: QuestCampaignTargetType(m.t), v: m.v}}, t) {
			return true
		}
	}

	return false
}
