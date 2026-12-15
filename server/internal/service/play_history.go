package service

import (
	"fmt"

	pb "lunar-tear/server/gen/proto"
	"lunar-tear/server/internal/gametime"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/playhistory"
	"lunar-tear/server/internal/runtime"
	"lunar-tear/server/internal/store"
)

func (s *UserServiceServer) gamePlayHistory(userId int64, user store.UserState, cat *runtime.Catalogs) (*pb.GamePlayHistory, error) {
	picked := playhistory.Select(gametime.WeeklyVersion(gametime.NowMillis()))

	items := make([]*pb.PlayHistoryItem, 0, len(picked))
	for _, historyType := range picked {
		count, err := s.playHistoryCount(userId, user, cat, historyType)
		if err != nil {
			return nil, err
		}

		items = append(items, &pb.PlayHistoryItem{HistoryItemId: int32(historyType), Count: count})
	}

	points := playhistory.Graph(user.PlayActivity, gametime.NowMillis())
	graph := make([]*pb.PlayHistoryCategoryGraphItem, len(points))
	for i, point := range points {
		graph[i] = &pb.PlayHistoryCategoryGraphItem{CategoryTypeId: int32(point.Category), ProgressPermil: point.Permil}
	}

	return &pb.GamePlayHistory{
		HistoryItem:              items,
		HistoryCategoryGraphItem: graph,
	}, nil
}

func (s *UserServiceServer) playHistoryCount(userId int64, user store.UserState, cat *runtime.Catalogs, historyType model.PlayHistoryType) (int64, error) {
	switch historyType {
	case model.PlayHistoryTypeChapterSummons:
		return summonsDrawn(user, cat.GachaEntries, model.GachaLabelChapter), nil
	case model.PlayHistoryTypeEventSummons:
		return summonsDrawn(user, cat.GachaEntries, model.GachaLabelEvent), nil
	case model.PlayHistoryTypeBestArenaWinStreak:
		return int64(user.PvpStatus.BestWinStreakCount), nil
	case model.PlayHistoryTypeCharacterTypes:
		return int64(store.CountLibrary(&user).Characters), nil
	case model.PlayHistoryTypeWeaponTypes:
		return int64(store.CountLibrary(&user).Weapons), nil
	case model.PlayHistoryTypeCompanionTypes:
		return int64(store.CountLibrary(&user).Companions), nil
	case model.PlayHistoryTypeMemoirTypes:
		return int64(store.CountLibrary(&user).Memoirs), nil
	case model.PlayHistoryTypeDaysLoggedIn:
		return int64(user.Login.TotalLoginCount), nil
	case model.PlayHistoryTypeArenaMatches:
		matches, err := s.arena.PvpMatchesPlayed(userId)
		if err != nil {
			return 0, fmt.Errorf("count pvp matches: %w", err)
		}

		return matches, nil
	}

	return user.PlayHistory[historyType], nil
}

func summonsDrawn(user store.UserState, entries []store.GachaCatalogEntry, labelType int32) int64 {
	var drawn int64
	for _, entry := range entries {
		if entry.GachaLabelType == labelType {
			drawn += int64(user.Gacha.BannerStates[entry.GachaId].DrawCount)
		}
	}

	return drawn
}

func addCageValues(user *store.UserState, cage *pb.CageMeasurableValues, nowMillis int64) {
	if meters := cage.GetRunningDistanceMeters(); meters > 0 {
		store.AddPlayHistory(user, model.PlayHistoryTypeDistanceWalked, int64(meters), nowMillis)
	}
	if taps := cage.GetMamaTappedCount(); taps > 0 {
		store.AddPlayHistory(user, model.PlayHistoryTypeMamaTaps, int64(taps), nowMillis)
	}
}

func recordCageValues(users store.UserRepository, userId int64, cage *pb.CageMeasurableValues) error {
	if cage.GetRunningDistanceMeters() <= 0 && cage.GetMamaTappedCount() <= 0 {
		return nil
	}

	if _, err := users.UpdateUser(userId, func(user *store.UserState) {
		addCageValues(user, cage, gametime.NowMillis())
	}); err != nil {
		return fmt.Errorf("record cage values: %w", err)
	}

	return nil
}

func addPictureBookValues(user *store.UserState, book *pb.PictureBookMeasurableValues, nowMillis int64) {
	if defeated := book.GetDefeatWizardCount(); defeated > 0 {
		store.AddPlayHistory(user, model.PlayHistoryTypeWizardsDefeated, int64(defeated), nowMillis)
	}

	rhythm := book.GetRhythmInteractionMeasurableValues()
	if questId, started := lastStartedQuestId(user); started && rhythm.GetTapCount() > 0 && rhythm.GetLiveTypeId() > 0 {
		user.LatestRhythmReport = store.RhythmReport{QuestId: questId, TapCount: rhythm.GetTapCount(), ReportDatetime: nowMillis}
	}
}

func lastStartedQuestId(user *store.UserState) (int32, bool) {
	var latest int64
	var questId int32
	for id, quest := range user.Quests {
		if quest.LatestStartDatetime > latest {
			latest, questId = quest.LatestStartDatetime, id
		}
	}

	return questId, latest > 0
}

func recordPictureBookValues(users store.UserRepository, userId int64, book *pb.PictureBookMeasurableValues) error {
	if book.GetDefeatWizardCount() <= 0 && book.GetRhythmInteractionMeasurableValues().GetTapCount() <= 0 {
		return nil
	}

	if _, err := users.UpdateUser(userId, func(user *store.UserState) {
		addPictureBookValues(user, book, gametime.NowMillis())
	}); err != nil {
		return fmt.Errorf("record picture book values: %w", err)
	}

	return nil
}
