package ginteki

import (
	"math/rand/v2"
	"slices"
	"time"

	"github.com/moroz/ginteki/cards"
	"github.com/moroz/ginteki/internal/deck"
)

type Side struct {
	Clicks        uint
	ClicksPerTurn uint
	Credits       uint
	HandSize      int
	Identity      cards.Card
	Hand          deck.Deck[cards.Card]
	Discarded     deck.Deck[cards.Card]
	Deck          deck.Deck[cards.Card]
}

type NewSideStateParams struct {
	Deck     deck.Deck[cards.Card]
	Identity cards.Card
}

type NewCorpStateParams struct {
	NewSideStateParams
}

type NewRunnerStateParams struct {
	NewSideStateParams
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
	RNG       rand.PCG
}

func (s State) Clone() State {
	s.Runner.Deck = s.Runner.Deck.Clone()
	s.Runner.Discarded = s.Runner.Discarded.Clone()
	s.Runner.Hand = s.Runner.Hand.Clone()

	s.Corp.Deck = s.Corp.Deck.Clone()
	s.Corp.Discarded = s.Corp.Discarded.Clone()
	s.Corp.Hand = s.Corp.Hand.Clone()

	return s
}

func NewCorp(opts NewCorpStateParams) CorpState {
	return CorpState{
		Deck:          opts.Deck,
		Clicks:        3,
		ClicksPerTurn: 3,
		Credits:       5,
		HandSize:      5,
	}
}

func NewRunner(opts NewRunnerStateParams) RunnerState {
	return RunnerState{
		Deck:          opts.Deck,
		Clicks:        4,
		ClicksPerTurn: 4,
		Credits:       5,
		HandSize:      5,
	}
}

type NewGameOptions struct {
	CorpOptions   NewCorpStateParams
	RunnerOptions NewRunnerStateParams

	// RNG is the random number generator state used to generate randomness. This struct uses `rand.PCG` because its state is only 16 bytes long and can therefore be cheaply copied and persisted.
	RNG rand.PCG
}

// ResolveRNG returns the PCG struct passed in `NewGameOptions` or seeds a new generator if none was given.
func (o NewGameOptions) ResolveRNG() rand.PCG {
	var emptyPcg rand.PCG
	if o.RNG != emptyPcg {
		return o.RNG
	}
	return *rand.NewPCG(rand.Uint64(), rand.Uint64())
}

func NewGame(opts NewGameOptions) *GameState {
	return &GameState{
		currentState: &State{
			Corp:   NewCorp(opts.CorpOptions),
			Runner: NewRunner(opts.RunnerOptions),
			RNG:    opts.ResolveRNG(),
		},
	}
}

func (g *GameState) CloneGame() *GameState {
	return &GameState{
		currentState: new(g.currentState.Clone()),
		history:      slices.Clone(g.history),
	}
}
