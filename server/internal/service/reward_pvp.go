package service

import (
	"context"
	"fmt"
	"log"
	"slices"

	pb "lunar-tear/server/gen/proto"
	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/pvp"
	"lunar-tear/server/internal/store"

	emptypb "google.golang.org/protobuf/types/known/emptypb"
)

type arenaGift struct {
	reward     masterdata.EntityMPvpReward
	giftTextId model.GiftTextId
}

type arenaClaim struct {
	gifts          []arenaGift
	weeklyGrade    *pb.WeeklyGradeResult
	weeklyRank     *pb.WeeklyRankResult
	seasonRank     *pb.SeasonRankResult
	claimedSeasons []int32
}

func (s *RewardServiceServer) ReceivePvpReward(ctx context.Context, _ *emptypb.Empty) (*pb.ReceivePvpRewardResponse, error) {
	log.Printf("[RewardService] ReceivePvpReward")

	userId := CurrentUserId(ctx, s.users, s.sessions)
	state, err := s.clock.refreshWeeklyRows(userId)
	if err != nil {
		return nil, err
	}

	user, err := s.users.LoadUser(userId)
	if err != nil {
		return nil, fmt.Errorf("load user: %w", err)
	}

	seasonResults, err := s.arena.PvpUnclaimedSeasonResults(userId)
	if err != nil {
		return nil, fmt.Errorf("load unclaimed pvp seasons: %w", err)
	}

	markers := pvp.ClaimMarkers{
		WeeklyVersion: user.PvpStatus.LatestRewardReceivePvpWeeklyVersion,
		SeasonId:      user.PvpStatus.LatestRewardReceivePvpSeasonId,
	}
	plan := pvp.PlanClaim(weeklyResultsOf(user), markers, state.cat.Pvp.Seasons, state.nowMillis)
	if len(plan.Grant) == 0 && len(seasonResults) == 0 && plan.Markers == markers {
		return &pb.ReceivePvpRewardResponse{}, nil
	}

	claim := collectArenaClaim(user, plan, seasonResults, state)
	_, err = s.users.UpdateUser(userId, func(user *store.UserState) {
		for _, gift := range claim.gifts {
			addGift(user, gift.reward.PossessionType, gift.reward.PossessionId, gift.reward.Count, gift.giftTextId, state.nowMillis)
		}

		user.PvpStatus.LatestRewardReceivePvpWeeklyVersion = plan.Markers.WeeklyVersion
		user.PvpStatus.LatestRewardReceivePvpSeasonId = plan.Markers.SeasonId
		user.PvpStatus.LatestVersion = state.nowMillis
	})
	if err != nil {
		return nil, fmt.Errorf("store pvp rewards: %w", err)
	}

	for _, seasonId := range claim.claimedSeasons {
		if err := s.arena.ClaimPvpSeasonResult(userId, seasonId); err != nil {
			return nil, fmt.Errorf("claim pvp season %d: %w", seasonId, err)
		}
	}

	log.Printf("[RewardService] ReceivePvpReward: userId=%d weeks=%d seasons=%d gifts=%d", userId, len(plan.Grant), len(claim.claimedSeasons), len(claim.gifts))

	return &pb.ReceivePvpRewardResponse{
		WeeklyGradeResult: claim.weeklyGrade,
		WeeklyRankResult:  claim.weeklyRank,
		SeasonRankResult:  claim.seasonRank,
	}, nil
}

func weeklyResultsOf(user store.UserState) []pvp.WeeklyResult {
	results := make([]pvp.WeeklyResult, 0, len(user.PvpWeeklyResults))
	for version, row := range user.PvpWeeklyResults {
		results = append(results, pvp.WeeklyResult{WeeklyVersion: version, SeasonId: row.PvpSeasonId})
	}

	return results
}

func collectArenaClaim(user store.UserState, plan pvp.ClaimPlan, seasonResults []store.PvpSeasonResult, state arenaState) arenaClaim {
	var claim arenaClaim

	for _, week := range plan.Grant {
		season, ok := pvp.SeasonById(state.cat.Pvp.Seasons, week.SeasonId)
		if !ok {
			continue
		}

		claim.addWeek(state.cat.Pvp, season, user.PvpWeeklyResults[week.WeeklyVersion])
	}

	slices.SortFunc(seasonResults, func(a, b store.PvpSeasonResult) int { return int(a.SeasonId - b.SeasonId) })
	for _, result := range seasonResults {
		claim.claimedSeasons = append(claim.claimedSeasons, result.SeasonId)

		season, ok := pvp.SeasonById(state.cat.Pvp.Seasons, result.SeasonId)
		if !ok {
			continue
		}

		claim.addSeason(state.cat.Pvp, season, result.FinalRank)
	}

	return claim
}

func (c *arenaClaim) addWeek(catalog *masterdata.PvpCatalog, season masterdata.EntityMPvpSeason, row store.PvpWeeklyResultState) {
	c.weeklyGrade, c.weeklyRank = nil, nil

	if grade, ok := pvp.WeeklyGradeRewards(catalog, season.PvpGradeGroupId, row.FinalPoint); ok {
		for _, reward := range grade.Rewards {
			c.gifts = append(c.gifts, arenaGift{reward, model.GiftTextIdArenaWeekly})
		}
		c.weeklyGrade = &pb.WeeklyGradeResult{
			TargetSeasonId:              season.PvpSeasonId,
			PvpPoint:                    row.FinalPoint,
			PvpGradeWeeklyRewardGroupId: grade.RewardGroupId,
		}
	}

	if rank, ok := pvp.WeeklyRankReward(catalog, season, row.FinalRank); ok {
		for _, reward := range rank.Rewards {
			c.gifts = append(c.gifts, arenaGift{reward, rank.GiftTextId})
		}
		c.weeklyRank = &pb.WeeklyRankResult{
			TargetSeasonId:             season.PvpSeasonId,
			Rank:                       row.FinalRank,
			PvpWeeklyRankRewardGroupId: rank.RewardGroupId,
		}
	}
}

func (c *arenaClaim) addSeason(catalog *masterdata.PvpCatalog, season masterdata.EntityMPvpSeason, finalRank int32) {
	c.seasonRank = nil

	rank, ok := pvp.SeasonRankReward(catalog, season, finalRank)
	if !ok {
		return
	}

	for _, reward := range rank.Rewards {
		c.gifts = append(c.gifts, arenaGift{reward, rank.GiftTextId})
	}
	c.seasonRank = &pb.SeasonRankResult{
		TargetSeasonId:             season.PvpSeasonId,
		Rank:                       finalRank,
		PvpSeasonRankRewardGroupId: rank.RewardGroupId,
	}
}
