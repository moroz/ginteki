package ginteki

import (
	"time"
)

type Card string

type Side struct {
	Clicks        uint
	ClicksPerTurn uint
	Credits       uint
	HandSize      int
	Identity      Card
	Hand          []Card
}

type CorpState struct {
	Side
	BadPublicity uint
}

type RunnerState struct {
	Side
	BrainDamage uint
}

type State struct {
	Corp      CorpState
	Runner    RunnerState
	Turn      uint
	StartDate time.Time
}

type GameState struct {
	currentState *State
	history      []State
}

func (s *GameState) ProcessAction(action Action) (*State, error) {
	return nil, nil
}

func NewCorp() CorpState {
	return CorpState{
		Clicks:        3,
		ClicksPerTurn: 3,
		Credits:       5,
		HandSize:      5,
	}
}

func NewRunner() RunnerState {
	return RunnerState{
		Clicks:        4,
		ClicksPerTurn: 4,
		Credits:       5,
		HandSize:      5,
	}
}

func NewState() *State {
	return &State{
		Corp:   NewCorp(),
		Runner: NewRunner(),
	}
}
