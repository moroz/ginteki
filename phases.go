package ginteki

type GamePhase int

const (
	PhaseCorpMulligan GamePhase = iota + 1
	PhaseRunnerMulligan
	PhaseCorpAction
	PhaseRunnerAction
)
