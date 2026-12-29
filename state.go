package ginteki

import (
	"slices"
	"time"

	"github.com/moroz/ginteki/cards"
)

type Side struct {
	Clicks        uint
	ClicksPerTurn uint
	Credits       uint
	HandSize      int
	Identity      cards.Card
	Hand          []cards.Card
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

type Actor interface {
	Clicks() uint
	Credits() uint
}

func (s State) Clone() State {
	s.Runner.Hand = slices.Clone(s.Runner.Hand)
	s.Corp.Hand = slices.Clone(s.Corp.Hand)
	return s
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

func NewGame() *GameState {
	return &GameState{
		currentState: NewState(),
	}
}
