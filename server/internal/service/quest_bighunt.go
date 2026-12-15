package service

import (
	"context"
	"fmt"
	"log"
	"maps"
	"slices"
	"strings"

	pb "lunar-tear/server/gen/proto"
	"lunar-tear/server/internal/bighunt"
	"lunar-tear/server/internal/gametime"
	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/runtime"
	"lunar-tear/server/internal/store"

	emptypb "google.golang.org/protobuf/types/known/emptypb"
)

type BigHuntServiceServer struct {
	pb.UnimplementedBigHuntServiceServer
	users    store.UserRepository
	sessions store.SessionRepository
	holder   *runtime.Holder
}

func NewBigHuntServiceServer(
	users store.UserRepository,
	sessions store.SessionRepository,
	holder *runtime.Holder,
) *BigHuntServiceServer {
	return &BigHuntServiceServer{users: users, sessions: sessions, holder: holder}
}

func (s *BigHuntServiceServer) StartBigHuntQuest(ctx context.Context, req *pb.StartBigHuntQuestRequest) (*pb.StartBigHuntQuestResponse, error) {
	log.Printf("[BigHuntService] StartBigHuntQuest: bossQuestId=%d questId=%d deckNumber=%d isDryRun=%v",
		req.BigHuntBossQuestId, req.BigHuntQuestId, req.UserDeckNumber, req.IsDryRun)

	cat := s.holder.Get()
	catalog := cat.BigHunt
	engine := cat.QuestHandler
	userId := CurrentUserId(ctx, s.users, s.sessions)
	nowMillis := gametime.NowMillis()

	bhQuest, ok := catalog.QuestById[req.BigHuntQuestId]
	if !ok {
		log.Printf("[BigHuntService] StartBigHuntQuest: unknown bigHuntQuestId=%d", req.BigHuntQuestId)
	}

	_, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		if ok {
			engine.HandleBigHuntQuestStart(user, bhQuest.QuestId, req.UserDeckNumber, nowMillis)
		}

		user.BigHuntProgress = store.BigHuntProgress{
			CurrentBigHuntBossQuestId: req.BigHuntBossQuestId,
			CurrentBigHuntQuestId:     req.BigHuntQuestId,
			CurrentQuestSceneId:       0,
			IsDryRun:                  req.IsDryRun,
			LatestVersion:             nowMillis,
		}

		user.BigHuntDeckNumber = req.UserDeckNumber

		if !req.IsDryRun {
			recordBigHuntAttempts(user, req.BigHuntBossQuestId, 1, nowMillis)
		}
	})
	if err != nil {
		return nil, fmt.Errorf("big hunt start big hunt quest: %w", err)
	}

	return &pb.StartBigHuntQuestResponse{}, nil
}

func (s *BigHuntServiceServer) UpdateBigHuntQuestSceneProgress(ctx context.Context, req *pb.UpdateBigHuntQuestSceneProgressRequest) (*pb.UpdateBigHuntQuestSceneProgressResponse, error) {
	log.Printf("[BigHuntService] UpdateBigHuntQuestSceneProgress: questSceneId=%d", req.QuestSceneId)

	userId := CurrentUserId(ctx, s.users, s.sessions)
	nowMillis := gametime.NowMillis()
	_, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		user.BigHuntProgress.CurrentQuestSceneId = req.QuestSceneId
		user.BigHuntProgress.LatestVersion = nowMillis
	})
	if err != nil {
		return nil, fmt.Errorf("big hunt update big hunt quest scene progress: %w", err)
	}

	return &pb.UpdateBigHuntQuestSceneProgressResponse{}, nil
}

func (s *BigHuntServiceServer) FinishBigHuntQuest(ctx context.Context, req *pb.FinishBigHuntQuestRequest) (*pb.FinishBigHuntQuestResponse, error) {
	log.Printf("[BigHuntService] FinishBigHuntQuest: bossQuestId=%d questId=%d isRetired=%v",
		req.BigHuntBossQuestId, req.BigHuntQuestId, req.IsRetired)

	cat := s.holder.Get()
	catalog := cat.BigHunt
	engine := cat.QuestHandler
	userId := CurrentUserId(ctx, s.users, s.sessions)
	nowMillis := gametime.NowMillis()

	bhQuest := catalog.QuestById[req.BigHuntQuestId]
	bossQuest := catalog.BossQuestById[req.BigHuntBossQuestId]
	boss := catalog.BossByBossId[bossQuest.BigHuntBossId]

	var scoreInfo *pb.BigHuntScoreInfo
	var scoreRewards []*pb.BigHuntReward
	var battleReportWaves []*pb.BigHuntBattleReportWave

	_, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		isDryRun := user.BigHuntProgress.IsDryRun
		engine.HandleBigHuntQuestFinish(user, bhQuest.QuestId, req.IsRetired || isDryRun, false, nowMillis)
		if req.IsRetired {
			store.AddPlayHistory(user, model.PlayHistoryTypeQuestBattlesRetired, 1, nowMillis)
		}

		if req.IsRetired || isDryRun {
			user.BigHuntProgress = store.BigHuntProgress{LatestVersion: nowMillis}
			user.BigHuntBattleBinary = nil
			user.BigHuntBattleDetail = store.BigHuntBattleDetail{}
			return
		}

		st := user.BigHuntStatuses[req.BigHuntBossQuestId]
		attemptsBefore := max(attemptsToday(st.DailyChallengeCount, st.LatestChallengeDatetime, nowMillis)-1, 0)

		detail := user.BigHuntBattleDetail
		totalDamage := detail.TotalDamage
		baseScore := bighunt.BaseScore(totalDamage)

		difficultyBonusPermil := int32(0)
		if coeff, ok := catalog.ScoreCoefficients[bhQuest.BigHuntQuestScoreCoefficientId]; ok {
			difficultyBonusPermil = coeff
		}

		faintedCount := 0
		for _, ci := range detail.CostumeBattleInfo {
			if !ci.IsAlive {
				faintedCount++
			}
		}
		aliveBonusPermil := bighunt.SurvivalBonusPermil(faintedCount)
		maxComboBonusPermil := bighunt.MaxComboBonusPermil(detail.MaxComboCount)

		userScore := bighunt.UserScore(baseScore, difficultyBonusPermil, aliveBonusPermil, maxComboBonusPermil)

		if userScore > user.BigHuntMaxScores[bossQuest.BigHuntBossId].MaxScore {
			user.BigHuntMaxScores[bossQuest.BigHuntBossId] = store.BigHuntMaxScore{
				MaxScore:               userScore,
				MaxScoreUpdateDatetime: nowMillis,
				LatestVersion:          nowMillis,
			}
		}

		schedKey := store.BigHuntScheduleScoreKey{
			BigHuntScheduleId: catalog.ActiveScheduleId,
			BigHuntBossId:     bossQuest.BigHuntBossId,
		}
		oldSchedMax := user.BigHuntScheduleMaxScores[schedKey].MaxScore
		isHighScore := userScore > oldSchedMax
		if isHighScore {
			user.BigHuntScheduleMaxScores[schedKey] = store.BigHuntScheduleMaxScore{
				MaxScore:               userScore,
				MaxScoreUpdateDatetime: nowMillis,
				LatestVersion:          nowMillis,
			}
		}

		recordBigHuntWeekly(user, boss.AttributeType, max(oldSchedMax, userScore), nowMillis)

		user.LatestBigHuntRun = store.BigHuntRun{
			BigHuntBossId:  bossQuest.BigHuntBossId,
			Score:          userScore,
			KnockDownCount: detail.BossKnockDownCount,
			FinishDatetime: nowMillis,
		}

		assetGradeIconId := catalog.ResolveGradeIconId(bossQuest.BigHuntBossId, userScore)

		scoreInfo = &pb.BigHuntScoreInfo{
			UserScore:             userScore,
			IsHighScore:           isHighScore,
			TotalDamage:           totalDamage,
			BaseScore:             baseScore,
			DifficultyBonusPermil: difficultyBonusPermil,
			AliveBonusPermil:      aliveBonusPermil,
			MaxComboBonusPermil:   maxComboBonusPermil,
			AssetGradeIconId:      assetGradeIconId,
		}

		if finishPaysDailyReward(attemptsBefore, req.IsRetired, isDryRun) {
			rewardGroupId := catalog.ResolveActiveScoreRewardGroupId(
				bossQuest.BigHuntScoreRewardGroupScheduleId, nowMillis)
			for _, item := range catalog.CollectReachedTierRewards(rewardGroupId, userScore) {
				possessionType := model.PossessionType(item.PossessionType)
				count := engine.ScaleBigHuntReward(user, possessionType, item.PossessionId, item.Count, nowMillis)
				engine.Granter.GrantFull(user, possessionType, item.PossessionId, count, nowMillis)
				scoreRewards = append(scoreRewards, &pb.BigHuntReward{
					PossessionType: item.PossessionType,
					PossessionId:   item.PossessionId,
					Count:          count,
				})
			}
		}

		if len(detail.CostumeBattleInfo) > 0 {
			wavesByIndex := map[int32]*pb.BigHuntBattleReportWave{}
			var waveOrder []int32
			for _, ci := range detail.CostumeBattleInfo {
				wave, ok := wavesByIndex[ci.WaveIndex]
				if !ok {
					wave = &pb.BigHuntBattleReportWave{}
					wavesByIndex[ci.WaveIndex] = wave
					waveOrder = append(waveOrder, ci.WaveIndex)
				}
				wave.BattleReportCostume = append(wave.BattleReportCostume, &pb.BigHuntBattleReportCostume{
					CostumeId:   ci.CostumeId,
					TotalDamage: ci.TotalDamage,
					HitCount:    ci.HitCount,
					BattleReportRandomDisplay: &pb.BattleReportRandomDisplay{
						RandomDisplayValueType: ci.RandomDisplayValueType,
						RandomDisplayValue:     ci.RandomDisplayValue,
					},
				})
			}
			for _, idx := range waveOrder {
				battleReportWaves = append(battleReportWaves, wavesByIndex[idx])
			}
		}

		user.BigHuntProgress = store.BigHuntProgress{LatestVersion: nowMillis}
		user.BigHuntBattleBinary = nil
		user.BigHuntBattleDetail = store.BigHuntBattleDetail{}
	})
	if err != nil {
		return nil, fmt.Errorf("big hunt finish big hunt quest: %w", err)
	}

	if scoreInfo == nil {
		scoreInfo = &pb.BigHuntScoreInfo{}
	}
	if scoreRewards == nil {
		scoreRewards = []*pb.BigHuntReward{}
	}

	if battleReportWaves == nil {
		battleReportWaves = []*pb.BigHuntBattleReportWave{}
	}
	battleReport := &pb.BigHuntBattleReport{
		BattleReportWave: battleReportWaves,
	}

	return &pb.FinishBigHuntQuestResponse{
		ScoreInfo:    scoreInfo,
		ScoreReward:  scoreRewards,
		BattleReport: battleReport,
	}, nil
}

func (s *BigHuntServiceServer) RestartBigHuntQuest(ctx context.Context, req *pb.RestartBigHuntQuestRequest) (*pb.RestartBigHuntQuestResponse, error) {
	log.Printf("[BigHuntService] RestartBigHuntQuest: bossQuestId=%d questId=%d", req.BigHuntBossQuestId, req.BigHuntQuestId)

	cat := s.holder.Get()
	catalog := cat.BigHunt
	engine := cat.QuestHandler
	userId := CurrentUserId(ctx, s.users, s.sessions)
	nowMillis := gametime.NowMillis()

	bhQuest := catalog.QuestById[req.BigHuntQuestId]

	var battleBinary []byte
	var deckNumber int32

	_, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		engine.HandleBigHuntQuestStart(user, bhQuest.QuestId, user.BigHuntDeckNumber, nowMillis)

		user.BigHuntProgress.CurrentQuestSceneId = 0
		user.BigHuntProgress.LatestVersion = nowMillis

		battleBinary = user.BigHuntBattleBinary
		deckNumber = user.BigHuntDeckNumber
	})
	if err != nil {
		return nil, fmt.Errorf("big hunt restart big hunt quest: %w", err)
	}

	return &pb.RestartBigHuntQuestResponse{
		BattleBinary: battleBinary,
		DeckNumber:   deckNumber,
	}, nil
}

func (s *BigHuntServiceServer) SkipBigHuntQuest(ctx context.Context, req *pb.SkipBigHuntQuestRequest) (*pb.SkipBigHuntQuestResponse, error) {
	log.Printf("[BigHuntService] SkipBigHuntQuest: bossQuestId=%d skipCount=%d", req.BigHuntBossQuestId, req.SkipCount)

	cat := s.holder.Get()
	catalog := cat.BigHunt
	engine := cat.QuestHandler
	granter := engine.Granter
	userId := CurrentUserId(ctx, s.users, s.sessions)
	nowMillis := gametime.NowMillis()

	bossQuest, hasBossQuest := catalog.BossQuestById[req.BigHuntBossQuestId]
	var scoreRewards []*pb.BigHuntReward

	rejected := false
	_, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		st := user.BigHuntStatuses[req.BigHuntBossQuestId]
		var maxScore int64
		if hasBossQuest {
			maxScore = user.BigHuntScheduleMaxScores[store.BigHuntScheduleScoreKey{
				BigHuntScheduleId: catalog.ActiveScheduleId,
				BigHuntBossId:     bossQuest.BigHuntBossId,
			}].MaxScore
		}

		attempts := attemptsToday(st.DailyChallengeCount, st.LatestChallengeDatetime, nowMillis)
		if !hasBossQuest || maxScore <= 0 || req.SkipCount < 1 || exceedsDailyChallenges(attempts, req.SkipCount, bossQuest.DailyChallengeCount) {
			rejected = true
			return
		}

		recordBigHuntAttempts(user, req.BigHuntBossQuestId, req.SkipCount, nowMillis)
		recordBigHuntWeekly(user, catalog.BossByBossId[bossQuest.BigHuntBossId].AttributeType, maxScore, nowMillis)

		rewardGroupId := catalog.ResolveActiveScoreRewardGroupId(bossQuest.BigHuntScoreRewardGroupScheduleId, nowMillis)
		items := catalog.CollectReachedTierRewards(rewardGroupId, maxScore)
		for n := int32(0); n < req.SkipCount; n++ {
			for _, item := range items {
				possessionType := model.PossessionType(item.PossessionType)
				count := engine.ScaleBigHuntReward(user, possessionType, item.PossessionId, item.Count, nowMillis)
				granter.GrantFull(user, possessionType, item.PossessionId, count, nowMillis)
				scoreRewards = append(scoreRewards, &pb.BigHuntReward{
					PossessionType: item.PossessionType,
					PossessionId:   item.PossessionId,
					Count:          count,
				})
			}
		}
	})
	if err != nil {
		return nil, fmt.Errorf("big hunt skip big hunt quest: %w", err)
	}
	if rejected {
		return nil, APBError(ctx, model.ScreenTransitionTypeStay, model.NetworkMessageCodeProcessFailed)
	}

	if scoreRewards == nil {
		scoreRewards = []*pb.BigHuntReward{}
	}
	return &pb.SkipBigHuntQuestResponse{
		ScoreReward: scoreRewards,
	}, nil
}

func (s *BigHuntServiceServer) SaveBigHuntBattleInfo(ctx context.Context, req *pb.SaveBigHuntBattleInfoRequest) (*pb.SaveBigHuntBattleInfoResponse, error) {
	battleDetail := req.BigHuntBattleDetail
	if battleDetail == nil {
		battleDetail = &pb.BigHuntBattleDetail{}
	}
	costumeLogs := make([]string, 0, len(battleDetail.CostumeBattleInfo))
	for _, ci := range battleDetail.CostumeBattleInfo {
		costumeLogs = append(costumeLogs, fmt.Sprintf("%d/%d:damage=%d,hits=%d,alive=%v",
			ci.UserDeckNumber, ci.DeckCharacterNumber, ci.TotalDamage, ci.HitCount, ci.IsAlive))
	}
	log.Printf("[BigHuntService] SaveBigHuntBattleInfo: elapsedFrames=%d knockDowns=%d maxCombo=%d costumes=%s",
		req.ElapsedFrameCount, battleDetail.BossKnockDownCount, battleDetail.MaxComboCount, strings.Join(costumeLogs, " "))

	userId := CurrentUserId(ctx, s.users, s.sessions)
	nowMillis := gametime.NowMillis()

	var totalDamage int64
	if req.BigHuntBattleDetail != nil {
		for _, ci := range req.BigHuntBattleDetail.CostumeBattleInfo {
			if ci != nil {
				totalDamage += ci.TotalDamage
			}
		}
	}

	_, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		user.BigHuntBattleBinary = req.BattleBinary

		if req.BigHuntBattleDetail != nil {
			existingCostumes := user.BigHuntBattleDetail.CostumeBattleInfo
			nextWaveIndex := int32(bigHuntWaveCount(existingCostumes))
			newCostumes := make([]store.BigHuntCostumeBattleInfo, 0, len(req.BigHuntBattleDetail.CostumeBattleInfo))
			for _, ci := range req.BigHuntBattleDetail.CostumeBattleInfo {
				if ci == nil {
					continue
				}
				var rdType int32
				var rdValue int64
				if rd := ci.BattleReportRandomDisplay; rd != nil {
					rdType = rd.RandomDisplayValueType
					rdValue = rd.RandomDisplayValue
				}
				newCostumes = append(newCostumes, store.BigHuntCostumeBattleInfo{
					WaveIndex:              nextWaveIndex,
					CostumeId:              resolveBigHuntCostumeId(user, ci.UserDeckNumber, ci.DeckCharacterNumber),
					TotalDamage:            ci.TotalDamage,
					HitCount:               ci.HitCount,
					IsAlive:                ci.IsAlive,
					RandomDisplayValueType: rdType,
					RandomDisplayValue:     rdValue,
				})
			}
			user.BigHuntBattleDetail = store.BigHuntBattleDetail{
				DeckType:             req.BigHuntBattleDetail.DeckType,
				UserTripleDeckNumber: req.BigHuntBattleDetail.UserTripleDeckNumber,
				BossKnockDownCount:   req.BigHuntBattleDetail.BossKnockDownCount,
				MaxComboCount:        max(user.BigHuntBattleDetail.MaxComboCount, req.BigHuntBattleDetail.MaxComboCount),
				TotalDamage:          user.BigHuntBattleDetail.TotalDamage + totalDamage,
				CostumeBattleInfo:    append(existingCostumes, newCostumes...),
			}
		}

		user.BigHuntProgress.LatestVersion = nowMillis
	})
	if err != nil {
		return nil, fmt.Errorf("big hunt save big hunt battle info: %w", err)
	}

	return &pb.SaveBigHuntBattleInfoResponse{}, nil
}

func (s *BigHuntServiceServer) GetBigHuntTopData(ctx context.Context, _ *emptypb.Empty) (*pb.GetBigHuntTopDataResponse, error) {
	log.Printf("[BigHuntService] GetBigHuntTopData")

	catalog := s.holder.Get().BigHunt
	userId := CurrentUserId(ctx, s.users, s.sessions)
	user, _ := s.users.LoadUser(userId)

	nowMillis := gametime.NowMillis()
	weeklyVersion := gametime.WeeklyVersion(nowMillis)

	var weeklyScoreResults []*pb.WeeklyScoreResult
	for _, boss := range catalog.BossByBossId {
		key := store.BigHuntWeeklyScoreKey{
			BigHuntWeeklyVersion: weeklyVersion,
			AttributeType:        boss.AttributeType,
		}
		ws := user.BigHuntWeeklyMaxScores[key]
		gradeIconId := catalog.ResolveGradeIconId(boss.BigHuntBossId, ws.MaxScore)

		weeklyScoreResults = append(weeklyScoreResults, &pb.WeeklyScoreResult{
			AttributeType:           boss.AttributeType,
			BeforeMaxScore:          ws.MaxScore,
			CurrentMaxScore:         ws.MaxScore,
			BeforeAssetGradeIconId:  gradeIconId,
			CurrentAssetGradeIconId: gradeIconId,
			AfterMaxScore:           ws.MaxScore,
			AfterAssetGradeIconId:   gradeIconId,
		})
	}

	ws := user.BigHuntWeeklyStatuses[weeklyVersion]

	weeklyRewards := resolveBigHuntWeeklyRewards(catalog, user, weeklyVersion)

	lastWeekVersion := gametime.PreviousWeeklyVersion(weeklyVersion)
	lastWeekRewards := resolveBigHuntWeeklyRewards(catalog, user, lastWeekVersion)

	return &pb.GetBigHuntTopDataResponse{
		WeeklyScoreResult:           weeklyScoreResults,
		WeeklyScoreReward:           weeklyRewards,
		IsReceivedWeeklyScoreReward: ws.IsReceivedWeeklyReward,
		LastWeekWeeklyScoreReward:   lastWeekRewards,
	}, nil
}

func bigHuntWaveCount(infos []store.BigHuntCostumeBattleInfo) int {
	if len(infos) == 0 {
		return 0
	}
	return int(infos[len(infos)-1].WaveIndex) + 1
}

func resolveBigHuntCostumeId(user *store.UserState, userDeckNumber, deckCharacterNumber int32) int32 {
	if userDeckNumber == 0 {
		userDeckNumber = user.BigHuntDeckNumber
	}
	for _, dt := range []model.DeckType{model.DeckTypeBigHunt, model.DeckTypeQuest} {
		deck, ok := user.Decks[store.DeckKey{DeckType: dt, UserDeckNumber: userDeckNumber}]
		if !ok {
			continue
		}
		var dcUuid string
		switch deckCharacterNumber {
		case 1:
			dcUuid = deck.UserDeckCharacterUuid01
		case 2:
			dcUuid = deck.UserDeckCharacterUuid02
		case 3:
			dcUuid = deck.UserDeckCharacterUuid03
		}
		if dcUuid == "" {
			continue
		}
		dc, ok := user.DeckCharacters[dcUuid]
		if !ok || dc.UserCostumeUuid == "" {
			continue
		}
		if costume, ok := user.Costumes[dc.UserCostumeUuid]; ok {
			return costume.CostumeId
		}
	}
	return 0
}

func resolveBigHuntWeeklyRewards(catalog *masterdata.BigHuntCatalog, user store.UserState, weeklyVersion int64) []*pb.BigHuntReward {
	var items []masterdata.RewardItem
	for _, bossId := range slices.Sorted(maps.Keys(catalog.BossByBossId)) {
		attributeType := catalog.BossByBossId[bossId].AttributeType
		row, ok := user.BigHuntWeeklyMaxScores[store.BigHuntWeeklyScoreKey{
			BigHuntWeeklyVersion: weeklyVersion,
			AttributeType:        attributeType,
		}]
		if !ok {
			continue
		}

		items = append(items, catalog.WeeklyAttributeRewards(attributeType, weeklyVersion, row.MaxScore)...)
	}

	rewards := []*pb.BigHuntReward{}
	for _, item := range masterdata.SumRewardItems(items) {
		rewards = append(rewards, &pb.BigHuntReward{
			PossessionType: item.PossessionType,
			PossessionId:   item.PossessionId,
			Count:          item.Count,
		})
	}

	return rewards
}

func exceedsDailyChallenges(challenged, requested, dailyLimit int32) bool {
	return dailyLimit > 0 && int64(challenged)+int64(requested) > int64(dailyLimit)
}

func attemptsToday(count int32, latestChallengeDatetime, nowMillis int64) int32 {
	if latestChallengeDatetime < gametime.StartOfDayMillisAt(nowMillis) {
		return 0
	}

	return count
}

func finishPaysDailyReward(attemptsBefore int32, isRetired, isDryRun bool) bool {
	return attemptsBefore == 0 && !isRetired && !isDryRun
}

func bigHuntWeeklyScore(weeklyScore, seasonBest int64) int64 {
	return max(weeklyScore, seasonBest)
}

func recordBigHuntAttempts(user *store.UserState, bossQuestId, count int32, nowMillis int64) {
	st := user.BigHuntStatuses[bossQuestId]
	st.DailyChallengeCount = attemptsToday(st.DailyChallengeCount, st.LatestChallengeDatetime, nowMillis) + count
	st.LatestChallengeDatetime = nowMillis
	st.LatestVersion = nowMillis
	user.BigHuntStatuses[bossQuestId] = st
}

func recordBigHuntWeekly(user *store.UserState, attributeType int32, seasonBest, nowMillis int64) {
	if seasonBest <= 0 {
		return
	}

	weeklyVersion := gametime.WeeklyVersion(nowMillis)
	weekKey := store.BigHuntWeeklyScoreKey{
		BigHuntWeeklyVersion: weeklyVersion,
		AttributeType:        attributeType,
	}
	user.BigHuntWeeklyMaxScores[weekKey] = store.BigHuntWeeklyMaxScore{
		MaxScore:      bigHuntWeeklyScore(user.BigHuntWeeklyMaxScores[weekKey].MaxScore, seasonBest),
		LatestVersion: nowMillis,
	}
	if _, ok := user.BigHuntWeeklyStatuses[weeklyVersion]; !ok {
		user.BigHuntWeeklyStatuses[weeklyVersion] = store.BigHuntWeeklyStatus{LatestVersion: nowMillis}
	}
}
