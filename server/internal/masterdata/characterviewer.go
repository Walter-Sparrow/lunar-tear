package masterdata

import (
	"fmt"
	"log"
	"sort"

	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
	"lunar-tear/server/internal/utils"
)

type characterViewerFieldEntry struct {
	FieldId         int32
	RequiredQuestId int32
}

type CharacterViewerCatalog struct {
	fields []characterViewerFieldEntry
}

func (c *CharacterViewerCatalog) ReleasedFieldIds(user store.UserState) []int32 {
	var released []int32
	for _, f := range c.fields {
		if f.RequiredQuestId == 0 {
			released = append(released, f.FieldId)
			continue
		}
		q, ok := user.Quests[f.RequiredQuestId]
		if ok && q.QuestStateType == model.UserQuestStateTypeCleared {
			released = append(released, f.FieldId)
		}
	}
	return released
}

func LoadCharacterViewerCatalog(resolver *ConditionResolver) (*CharacterViewerCatalog, error) {
	fields, err := utils.ReadTable[EntityMCharacterViewerField]("m_character_viewer_field")
	if err != nil {
		return nil, fmt.Errorf("load character viewer field table: %w", err)
	}

	cat := &CharacterViewerCatalog{}
	for _, f := range fields {
		entry := characterViewerFieldEntry{FieldId: f.CharacterViewerFieldId}
		if qid, ok := resolver.RequiredQuestId(f.ReleaseEvaluateConditionId); ok {
			entry.RequiredQuestId = qid
		}
		cat.fields = append(cat.fields, entry)
	}

	sort.Slice(cat.fields, func(i, j int) bool {
		return cat.fields[i].FieldId < cat.fields[j].FieldId
	})

	log.Printf("character viewer catalog loaded: %d fields", len(cat.fields))
	return cat, nil
}
