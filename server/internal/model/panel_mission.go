package model

type PanelCellState string

const (
	PanelCellStateLocked   PanelCellState = "locked"
	PanelCellStateProgress PanelCellState = "progress"
	PanelCellStateClear    PanelCellState = "clear"
	PanelCellStateReceived PanelCellState = "received"
)

type PanelRewardState string

const (
	PanelRewardStateNone      PanelRewardState = "none"
	PanelRewardStateClaimable PanelRewardState = "claimable"
	PanelRewardStateReceived  PanelRewardState = "received"
)

type PanelMissionError string

const (
	PanelMissionErrorSession      PanelMissionError = "session"
	PanelMissionErrorNotFound     PanelMissionError = "not_found"
	PanelMissionErrorNotClaimable PanelMissionError = "not_claimable"
	PanelMissionErrorClosed       PanelMissionError = "closed"
	PanelMissionErrorInternal     PanelMissionError = "internal"
)

func (e PanelMissionError) Error() string {
	return string(e)
}
