package missionflow

import (
	"fmt"

	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/utils"
)

type npcCharacterKey struct {
	npcId int64
	uuid  string
}

type npcDeckKey struct {
	npcId      int64
	deckType   int32
	deckNumber int32
}

func loadBossCounts(quests *masterdata.QuestCatalog) (map[int32]int32, error) {
	sceneBattles, err := utils.ReadTable[masterdata.EntityMQuestSceneBattle]("m_quest_scene_battle")
	if err != nil {
		return nil, fmt.Errorf("load quest scene battle table: %w", err)
	}

	battleGroups, err := utils.ReadTable[masterdata.EntityMBattleGroup]("m_battle_group")
	if err != nil {
		return nil, fmt.Errorf("load battle group table: %w", err)
	}

	battles, err := utils.ReadTable[masterdata.EntityMBattle]("m_battle")
	if err != nil {
		return nil, fmt.Errorf("load battle table: %w", err)
	}

	decks, err := utils.ReadTable[masterdata.EntityMBattleNpcDeck]("m_battle_npc_deck")
	if err != nil {
		return nil, fmt.Errorf("load battle npc deck table: %w", err)
	}

	characterTypes, err := utils.ReadTable[masterdata.EntityMBattleNpcDeckCharacterType]("m_battle_npc_deck_character_type")
	if err != nil {
		return nil, fmt.Errorf("load battle npc deck character type table: %w", err)
	}

	return bossCountsByQuest(quests.SceneIdsByQuestId, sceneBattles, battleGroups, battles, decks, characterTypes), nil
}

func bossCountsByQuest(
	sceneIdsByQuestId map[int32][]int32,
	sceneBattles []masterdata.EntityMQuestSceneBattle,
	battleGroups []masterdata.EntityMBattleGroup,
	battles []masterdata.EntityMBattle,
	decks []masterdata.EntityMBattleNpcDeck,
	characterTypes []masterdata.EntityMBattleNpcDeckCharacterType,
) map[int32]int32 {
	bosses := make(map[npcCharacterKey]struct{})
	for _, row := range characterTypes {
		if model.BattleEnemyType(row.BattleEnemyType) == model.BattleEnemyTypeBoss {
			bosses[npcCharacterKey{row.BattleNpcId, row.BattleNpcDeckCharacterUuid}] = struct{}{}
		}
	}

	bossesByDeck := make(map[npcDeckKey]int32, len(decks))
	for _, deck := range decks {
		var count int32
		for _, uuid := range []string{deck.BattleNpcDeckCharacterUuid01, deck.BattleNpcDeckCharacterUuid02, deck.BattleNpcDeckCharacterUuid03} {
			if _, isBoss := bosses[npcCharacterKey{deck.BattleNpcId, uuid}]; uuid != "" && isBoss {
				count++
			}
		}

		bossesByDeck[npcDeckKey{deck.BattleNpcId, deck.DeckType, deck.BattleNpcDeckNumber}] = count
	}

	bossesByBattle := make(map[int32]int32, len(battles))
	for _, battle := range battles {
		bossesByBattle[battle.BattleId] = bossesByDeck[npcDeckKey{battle.BattleNpcId, battle.DeckType, battle.BattleNpcDeckNumber}]
	}

	bossesByGroup := make(map[int32]int32, len(battleGroups))
	for _, wave := range battleGroups {
		bossesByGroup[wave.BattleGroupId] += bossesByBattle[wave.BattleId]
	}

	groupIdsByScene := make(map[int32][]int32, len(sceneBattles))
	for _, row := range sceneBattles {
		groupIdsByScene[row.QuestSceneId] = append(groupIdsByScene[row.QuestSceneId], row.BattleGroupId)
	}

	counts := make(map[int32]int32)
	for questId, sceneIds := range sceneIdsByQuestId {
		var total int32
		for _, sceneId := range sceneIds {
			for _, groupId := range groupIdsByScene[sceneId] {
				total += bossesByGroup[groupId]
			}
		}

		if total > 0 {
			counts[questId] = total
		}
	}

	return counts
}
