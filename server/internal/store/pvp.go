package store

import "lunar-tear/server/internal/model"

const PvpBotIdBase int64 = 900_000_000_000

func IsPvpBotId(id int64) bool {
	return id > PvpBotIdBase
}

type PvpSettleFunc func(attackerPoint, opponentPoint int32, attackerWon bool) (attackerAfter, opponentAfter int32)

type PvpSeasonEntry struct {
	SeasonId            int32
	UserId              int64
	PvpPoint            int32
	PointUpdatedAt      int64
	AttackWinCount      int32
	AttackLoseCount     int32
	DefenseWinCount     int32
	DefenseLoseCount    int32
	DefensePvpPoint     int32
	FinalRank           int32
	SeasonRewardClaimed bool
	Rank                int32
}

type PvpSeasonResult struct {
	SeasonId  int32
	FinalRank int32
}

type PvpMatchCandidate struct {
	UserId   int64
	HasEntry bool
	PvpPoint int32
	Rank     int32
}

type PvpBotCandidate struct {
	BotId    int64
	PvpPoint int32
	Rank     int32
}

type PvpPointRange struct {
	Lower int32
	Upper int32
}

type PvpRankingRow struct {
	Rank                  int32
	PvpPoint              int32
	UserId                int64
	BotId                 int64
	Name                  string
	DeckPower             int32
	MostPowerfulCostumeId int32
}

type PvpMatchingSlot struct {
	Slot           int32
	OpponentUserId int64
	BotId          int64
}

type PvpBot struct {
	BotId                    int64
	SeasonId                 int32
	Name                     string
	Level                    int32
	PvpPoint                 int32
	DeckPower                int32
	MostPowerfulCostumeId    int32
	CostumeIds               []int32
	MainWeaponAttributeTypes []int32
	Deck                     []byte
}

type PvpBattleStart struct {
	SeasonId           int32
	AttackerUserId     int64
	DefenderUserId     int64
	DefenderBotId      int64
	StartedAt          int64
	AttackerDeckPower  int32
	AttackerCostumeIds []int32
	DefenderDeckPower  int32
	DefenderCostumeIds []int32
}

type PvpBattle struct {
	BattleId            int64
	SeasonId            int32
	WeeklyVersion       int64
	AttackerUserId      int64
	DefenderUserId      int64
	DefenderBotId       int64
	State               model.PvpBattleState
	StartedAt           int64
	FinishedAt          int64
	IsAttackerVictory   bool
	AttackerBeforePoint int32
	AttackerAfterPoint  int32
	AttackerBeforeRank  int32
	AttackerAfterRank   int32
	DefenderBeforePoint int32
	DefenderAfterPoint  int32
	DefenderAfterRank   int32
	AttackerDeckPower   int32
	AttackerCostumeIds  []int32
	DefenderDeckPower   int32
	DefenderCostumeIds  []int32
}

type PvpBattleResult struct {
	SeasonId            int32
	AttackerBeforePoint int32
	AttackerAfterPoint  int32
	AttackerBeforeRank  int32
	AttackerAfterRank   int32
	DefenderBeforePoint int32
	DefenderAfterPoint  int32
	DefenderAfterRank   int32
	IsAttackerVictory   bool
	Void                bool
}

type PvpWeeklyStanding struct {
	WeeklyVersion int64
	SeasonId      int32
	FinalPoint    int32
	FinalRank     int32
}

type PvpRepository interface {
	OpenPvpSeason(seasonId int32, carryOver bool, nowMillis int64) error
	PvpOpenSeasonIds() ([]int32, error)
	ClosePvpSeason(seasonId int32, nowMillis int64) error
	PvpUnclaimedSeasonResults(userId int64) ([]PvpSeasonResult, error)
	PvpBestFinalRank(userId int64) (int32, error)
	ClaimPvpRewards(userId int64, seasons []PvpSeasonResult, mutate func(*UserState, []PvpSeasonResult)) (UserState, error)

	EnsurePvpEntry(seasonId int32, userId int64, initialPoint int32, nowMillis int64) (PvpSeasonEntry, error)
	PvpEntry(seasonId int32, userId int64) (PvpSeasonEntry, bool, error)
	PvpEntryCount(seasonId int32) (int, error)
	PvpRankingPage(seasonId int32, rankFrom int32, limit int) ([]PvpRankingRow, error)
	PvpRankForPoint(seasonId int32, point int32) (int32, error)
	PvpMatchCandidates(seasonId int32, userId int64) ([]PvpMatchCandidate, error)
	PvpBotCandidates(seasonId int32, sameGrade PvpPointRange, excludedBotIds []int64, limit int) ([]PvpBotCandidate, error)

	PvpMatching(userId int64) ([]PvpMatchingSlot, error)
	ReplacePvpMatching(userId int64, slots []PvpMatchingSlot) error
	PvpBotLadderExists(seasonId int32) (bool, error)
	CreatePvpBotLadder(seasonId int32, bots []PvpBot) error
	PvpBot(botId int64) (PvpBot, bool, error)
	PvpBotDeck(botId int64) ([]byte, bool, error)

	StartPvpBattle(start PvpBattleStart) (int64, error)
	PvpInProgressBattle(attackerUserId int64) (PvpBattle, bool, error)
	FinishPvpBattle(battleId int64, attackerWon bool, currentSeasonId int32, weeklyVersion, nowMillis int64, settle PvpSettleFunc) (PvpBattleResult, error)
	PvpMatchesPlayed(userId int64) (int64, error)
	PvpAttackLog(userId int64, seasonId int32, limit int) ([]PvpBattle, error)
	PvpDefenseLog(userId int64, seasonId int32, limit int) ([]PvpBattle, error)

	SettlePvpWeeks(currentWeeklyVersion, nowMillis int64) error
	PvpPendingWeeklyStandings(userId int64) ([]PvpWeeklyStanding, error)
}
