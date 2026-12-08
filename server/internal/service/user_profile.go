package service

import (
	"fmt"

	pb "lunar-tear/server/gen/proto"
	"lunar-tear/server/internal/gametime"
	"lunar-tear/server/internal/pvp"
)

func (s *UserServiceServer) pvpInfoOf(userId int64) (*pb.ProfilePvpInfo, error) {
	cat := s.holder.Get()

	season, active := pvp.SeasonAt(cat.Pvp.Seasons, gametime.NowMillis())
	if !active {
		return &pb.ProfilePvpInfo{}, nil
	}

	entry, found, err := s.arena.PvpEntry(season.PvpSeasonId, userId)
	if err != nil {
		return nil, fmt.Errorf("load pvp entry: %w", err)
	}
	if !found {
		return &pb.ProfilePvpInfo{}, nil
	}

	bestFinalRank, err := s.arena.PvpBestFinalRank(userId)
	if err != nil {
		return nil, fmt.Errorf("load best final pvp rank: %w", err)
	}

	grade, _ := pvp.GradeFor(cat.Pvp, season.PvpGradeGroupId, entry.PvpPoint)

	return &pb.ProfilePvpInfo{CurrentRank: entry.Rank, CurrentGradeId: grade.PvpGradeId, MaxSeasonRank: bestFinalRank}, nil
}

func (s *UserServiceServer) botProfile(botId int64) (*pb.GetUserProfileResponse, bool, error) {
	bot, ok, err := s.arena.PvpBot(botId)
	if err != nil {
		return nil, false, fmt.Errorf("load pvp bot: %w", err)
	}
	if !ok {
		return nil, false, nil
	}

	encodedDeck, _, err := s.arena.PvpBotDeck(botId)
	if err != nil {
		return nil, false, fmt.Errorf("load pvp bot deck: %w", err)
	}

	deck, err := pvp.DecodeDeck(encodedDeck)
	if err != nil {
		return nil, false, err
	}

	characters := make([]*pb.ProfileDeckCharacter, len(deck))
	for i, character := range deck {
		characters[i] = &pb.ProfileDeckCharacter{
			CostumeId:       character.GetCostume().GetCostumeId(),
			MainWeaponId:    character.GetMainWeapon().GetWeaponId(),
			MainWeaponLevel: character.GetMainWeapon().GetLevel(),
		}
	}

	pvpInfo, err := s.botPvpInfo(bot.PvpPoint)
	if err != nil {
		return nil, false, err
	}

	return &pb.GetUserProfileResponse{
		Level:             bot.Level,
		Name:              bot.Name,
		FavoriteCostumeId: bot.MostPowerfulCostumeId,
		LatestUsedDeck:    &pb.ProfileDeck{Power: bot.DeckPower, DeckCharacter: characters},
		PvpInfo:           pvpInfo,
		GamePlayHistory: &pb.GamePlayHistory{
			HistoryItem:              []*pb.PlayHistoryItem{},
			HistoryCategoryGraphItem: []*pb.PlayHistoryCategoryGraphItem{},
		},
	}, true, nil
}

func (s *UserServiceServer) botPvpInfo(points int32) (*pb.ProfilePvpInfo, error) {
	cat := s.holder.Get()

	season, active := pvp.SeasonAt(cat.Pvp.Seasons, gametime.NowMillis())
	if !active {
		return &pb.ProfilePvpInfo{}, nil
	}

	rank, err := s.arena.PvpRankForPoint(season.PvpSeasonId, points)
	if err != nil {
		return nil, fmt.Errorf("load bot rank: %w", err)
	}

	grade, _ := pvp.GradeFor(cat.Pvp, season.PvpGradeGroupId, points)

	return &pb.ProfilePvpInfo{CurrentRank: rank, CurrentGradeId: grade.PvpGradeId}, nil
}
