package service

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"lunar-tear/server/internal/gametime"
	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/pvp"
	"lunar-tear/server/internal/runtime"
	"lunar-tear/server/internal/store"
)

type arenaClock struct {
	users    store.UserRepository
	holder   *runtime.Holder
	arena    store.PvpRepository
	ladderMu *sync.Mutex
}

func newArenaClock(users store.UserRepository, holder *runtime.Holder, arena store.PvpRepository) arenaClock {
	return arenaClock{users: users, holder: holder, arena: arena, ladderMu: &sync.Mutex{}}
}

type arenaState struct {
	cat           *runtime.Catalogs
	season        masterdata.EntityMPvpSeason
	active        bool
	nowMillis     int64
	weeklyVersion int64
}

func (a arenaState) seasonId() int32 {
	if !a.active {
		return 0
	}

	return a.season.PvpSeasonId
}

func (a arenaState) gradeGroupId() int32 {
	if a.active {
		return a.season.PvpGradeGroupId
	}

	season, _ := pvp.SeasonAtOrBefore(a.cat.Pvp.Seasons, a.nowMillis)

	return season.PvpGradeGroupId
}

func (c arenaClock) openArena() (arenaState, error) {
	state := arenaState{cat: c.holder.Get(), nowMillis: gametime.NowMillis()}
	state.weeklyVersion = gametime.WeeklyVersion(state.nowMillis)

	if err := c.arena.SettlePvpWeeks(state.weeklyVersion, state.nowMillis); err != nil {
		return state, fmt.Errorf("settle pvp weeks: %w", err)
	}
	if err := c.closeEndedSeasons(state); err != nil {
		return state, err
	}

	state.season, state.active = pvp.SeasonAt(state.cat.Pvp.Seasons, state.nowMillis)
	if state.active {
		if err := c.arena.OpenPvpSeason(state.season.PvpSeasonId, state.season.PvpInitialPointAdditionGroupId == 0, state.nowMillis); err != nil {
			return state, fmt.Errorf("open pvp season: %w", err)
		}
	}

	return state, nil
}

const ladderCheckInterval = time.Minute

func KeepArenaLadder(ctx context.Context, users store.UserRepository, holder *runtime.Holder, arena store.PvpRepository) {
	clock := newArenaClock(users, holder, arena)

	prepare := func() {
		if err := clock.prepareBotLadder(); err != nil {
			log.Printf("[Arena] prepare bot ladder: %v", err)
		}
	}

	prepare()

	go func() {
		ticker := time.NewTicker(ladderCheckInterval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				prepare()
			}
		}
	}()
}

func (c arenaClock) prepareBotLadder() error {
	state, err := c.openArena()
	if err != nil {
		return err
	}
	if !state.active {
		return nil
	}

	return c.ensureBotLadder(state)
}

func (c arenaClock) ensureBotLadder(state arenaState) error {
	c.ladderMu.Lock()
	defer c.ladderMu.Unlock()

	seasonId := state.season.PvpSeasonId
	created, err := c.arena.PvpBotLadderExists(seasonId)
	if err != nil {
		return fmt.Errorf("check pvp bot ladder: %w", err)
	}
	if created {
		return nil
	}

	ladder := pvp.GenerateLadder(opponentCatalogs(state.cat), masterdata.CostumeWeaponPairings(), int(state.cat.GameConfig.UserNameMaxLength), newArenaRng())

	bots := make([]store.PvpBot, len(ladder))
	for i, bot := range ladder {
		deck, err := pvp.EncodeDeck(bot.Deck)
		if err != nil {
			return fmt.Errorf("encode bot deck: %w", err)
		}

		bots[i] = store.PvpBot{
			Name:                     bot.Name,
			Level:                    bot.Level,
			PvpPoint:                 bot.PvpPoint,
			DeckPower:                bot.Card.DeckPower,
			MostPowerfulCostumeId:    bot.Card.MostPowerfulCostumeId,
			CostumeIds:               bot.Card.CostumeIds,
			MainWeaponAttributeTypes: bot.Card.MainWeaponAttributeTypes,
			Deck:                     deck,
		}
	}

	if err := c.arena.CreatePvpBotLadder(seasonId, bots); err != nil {
		return fmt.Errorf("create pvp bot ladder: %w", err)
	}

	return nil
}

func (c arenaClock) closeEndedSeasons(state arenaState) error {
	openIds, err := c.arena.PvpOpenSeasonIds()
	if err != nil {
		return fmt.Errorf("load open pvp seasons: %w", err)
	}

	for _, seasonId := range openIds {
		season, known := pvp.SeasonById(state.cat.Pvp.Seasons, seasonId)
		if !known || state.nowMillis <= season.SeasonEndDatetime {
			continue
		}
		if err := c.arena.ClosePvpSeason(seasonId, state.nowMillis); err != nil {
			return fmt.Errorf("close pvp season %d: %w", seasonId, err)
		}
	}

	return nil
}

func ArenaLoginStep(users store.UserRepository, holder *runtime.Holder, arena store.PvpRepository) LoginStep {
	clock := newArenaClock(users, holder, arena)

	return func(userId int64) error {
		_, err := clock.refreshWeeklyRows(userId)

		return err
	}
}

func (c arenaClock) refreshWeeklyRows(userId int64) (arenaState, error) {
	state, err := c.openArena()
	if err != nil {
		return state, err
	}

	return state, c.copyWeeklyResults(userId, state)
}

func (c arenaClock) copyWeeklyResults(userId int64, state arenaState) error {
	standings, err := c.arena.PvpPendingWeeklyStandings(userId)
	if err != nil {
		return fmt.Errorf("load pvp weekly standings: %w", err)
	}
	if len(standings) == 0 {
		return nil
	}

	_, err = c.users.UpdateUser(userId, func(user *store.UserState) {
		for _, standing := range standings {
			if _, ok := user.PvpWeeklyResults[standing.WeeklyVersion]; ok {
				continue
			}

			season, _ := pvp.SeasonById(state.cat.Pvp.Seasons, standing.SeasonId)

			user.PvpWeeklyResults[standing.WeeklyVersion] = store.PvpWeeklyResultState{
				PvpSeasonId:   standing.SeasonId,
				GroupId:       pvp.SeasonGroupId(state.cat.Pvp, season),
				FinalPoint:    standing.FinalPoint,
				FinalRank:     standing.FinalRank,
				LatestVersion: state.nowMillis,
			}
		}
	})
	if err != nil {
		return fmt.Errorf("store pvp weekly results: %w", err)
	}

	return nil
}
