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
	Identity      cards.CardID
	Hand          deck.Deck[cards.CardID]
	Discarded     deck.Deck[cards.CardID]
	Deck          deck.Deck[cards.CardID]
}

type NewSideStateParams struct {
	Deck     deck.Deck[cards.DefinitionID]
	Identity cards.DefinitionID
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
	Phase     GamePhase
	Cards     []cards.Card
}

// Clone returns a new copy of the `State`, which can be safely modified.
// TODO: Rewrite with a pointer receiver
func (s State) Clone() State {
	s.Runner.Deck = s.Runner.Deck.Clone()
	s.Runner.Discarded = s.Runner.Discarded.Clone()
	s.Runner.Hand = s.Runner.Hand.Clone()

	s.Corp.Deck = s.Corp.Deck.Clone()
	s.Corp.Discarded = s.Corp.Discarded.Clone()
	s.Corp.Hand = s.Corp.Hand.Clone()

	s.Cards = slices.Clone(s.Cards)

	return s
}

func (s *State) newCorp(opts NewCorpStateParams) (CorpState, error) {
	corpID, err := s.registerCard(opts.Identity)
	if err != nil {
		return CorpState{}, err
	}

	corpDeck, err := s.registerDeck(opts.Deck)
	if err != nil {
		return CorpState{}, err
	}

	return CorpState{
		Identity:      corpID,
		Deck:          corpDeck,
		Clicks:        3,
		ClicksPerTurn: 3,
		Credits:       5,
		HandSize:      5,
	}, nil
}

func (s *State) newRunner(opts NewRunnerStateParams) (RunnerState, error) {
	runnerID, err := s.registerCard(opts.Identity)
	if err != nil {
		return RunnerState{}, err
	}

	runnerDeck, err := s.registerDeck(opts.Deck)
	if err != nil {
		return RunnerState{}, err
	}

	return RunnerState{
		Identity:      runnerID,
		Deck:          runnerDeck,
		Clicks:        4,
		ClicksPerTurn: 4,
		Credits:       5,
		HandSize:      5,
	}, nil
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

func NewGame(opts NewGameOptions) (*GameState, error) {
	cardsSlice := make([]cards.Card, 1, len(opts.CorpOptions.Deck)+len(opts.RunnerOptions.Deck)+3)

	state := &State{
		RNG:   opts.ResolveRNG(),
		Phase: PhaseCorpMulligan,
		Cards: cardsSlice,
	}

	corp, err := state.newCorp(opts.CorpOptions)
	if err != nil {
		return nil, err
	}
	state.Corp = corp

	runner, err := state.newRunner(opts.RunnerOptions)
	if err != nil {
		return nil, err
	}
	state.Runner = runner

	return &GameState{
		currentState: state,
	}, nil
}

func (s *State) registerCard(definitionID cards.DefinitionID) (cards.CardID, error) {
	if definitionID == 0 {
		return 0, ErrIllegalCardDefinitionID
	}

	s.Cards = append(s.Cards, cards.Card{
		DefinitionID: definitionID,
	})
	return cards.CardID(len(s.Cards) - 1), nil
}

func (s *State) registerDeck(d deck.Deck[cards.DefinitionID]) (deck.Deck[cards.CardID], error) {
	result := make(deck.Deck[cards.CardID], len(d))

	for i, definitionID := range d {
		cardID, err := s.registerCard(definitionID)
		if err != nil {
			return nil, err
		}
		result[i] = cardID
	}

	return result, nil
}

func buildCardMappings(corpDeck, runnerDeck deck.Deck[cards.DefinitionID]) (cardsMapping []cards.Card, corpDeckAsIDs []cards.CardID, runnerDeckAsIDs []cards.CardID) {
	result := make([]cards.Card, len(corpDeck)+len(runnerDeck)+1)
	corpDeckAsIDs = make([]cards.CardID, len(corpDeck))
	runnerDeckAsIDs = make([]cards.CardID, len(runnerDeck))

	for i, card := range corpDeck {
		result[i+1] = cards.Card{DefinitionID: card}
		corpDeckAsIDs[i] = cards.CardID(i + 1)
	}

	runnerOffset := len(corpDeck) + 1
	for i, card := range runnerDeck {
		result[i+runnerOffset] = cards.Card{DefinitionID: card}
		runnerDeckAsIDs[i] = cards.CardID(i + runnerOffset)
	}

	return result, corpDeckAsIDs, runnerDeckAsIDs
}

func (s *GameState) CloneGame() *GameState {
	return &GameState{
		currentState: new(s.currentState.Clone()),
		history:      slices.Clone(s.history),
	}
}
