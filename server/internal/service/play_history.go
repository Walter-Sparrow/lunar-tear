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
		costumeIds := make(map[int32]struct{}, len(user.Costumes))
		for _, costume := range user.Costumes {
			costumeIds[costume.CostumeId] = struct{}{}
		}

		return int64(len(costumeIds)), nil
	case model.PlayHistoryTypeWeaponTypes:
		return int64(len(user.WeaponNotes)), nil
	case model.PlayHistoryTypeCompanionTypes:
		companionIds := make(map[int32]struct{}, len(user.Companions))
		for _, companion := range user.Companions {
			companionIds[companion.CompanionId] = struct{}{}
		}

		return int64(len(companionIds)), nil
	case model.PlayHistoryTypeMemoirTypes:
		return int64(len(user.PartsGroupNotes)), nil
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

func addWalkedDistance(user *store.UserState, cage *pb.CageMeasurableValues, nowMillis int64) {
	if meters := cage.GetRunningDistanceMeters(); meters > 0 {
		store.AddPlayHistory(user, model.PlayHistoryTypeDistanceWalked, int64(meters), nowMillis)
	}
}

func recordWalkedDistance(users store.UserRepository, userId int64, cage *pb.CageMeasurableValues) error {
	if cage.GetRunningDistanceMeters() <= 0 {
		return nil
	}

	if _, err := users.UpdateUser(userId, func(user *store.UserState) {
		addWalkedDistance(user, cage, gametime.NowMillis())
	}); err != nil {
		return fmt.Errorf("record walked distance: %w", err)
	}

	return nil
}
