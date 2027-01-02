package ginteki

import (
	"math/rand/v2"
	"slices"
	"time"

	"github.com/moroz/ginteki/actions"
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
func (s *State) Clone() State {
	cloned := *s

	cloned.Runner.Deck = s.Runner.Deck.Clone()
	cloned.Runner.Discarded = s.Runner.Discarded.Clone()
	cloned.Runner.Hand = s.Runner.Hand.Clone()

	cloned.Corp.Deck = s.Corp.Deck.Clone()
	cloned.Corp.Discarded = s.Corp.Discarded.Clone()
	cloned.Corp.Hand = s.Corp.Hand.Clone()

	cloned.Cards = slices.Clone(s.Cards)

	return cloned
}

// newCorp registers the Corporation's identity and deck cards, shuffles the deck, and initializes the corporations state with defaults.
func (s *State) newCorp(opts NewCorpStateParams) (CorpState, error) {
	corpID, err := s.registerCard(opts.Identity)
	if err != nil {
		return CorpState{}, err
	}

	corpDeck, err := s.registerDeck(opts.Deck)
	if err != nil {
		return CorpState{}, err
	}

	corpDeck.Shuffle(&s.RNG)

	return CorpState{
		Identity:      corpID,
		Deck:          corpDeck,
		Clicks:        0,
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

	runnerDeck.Shuffle(&s.RNG)

	return RunnerState{
		Identity:      runnerID,
		Deck:          runnerDeck,
		Clicks:        0,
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

	if err := state.dealHands(); err != nil {
		return nil, err
	}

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

func (s *State) dealHands() error {
	deckSizes := []struct {
		side   actions.ActionSide
		length int
	}{
		{actions.ActionSideCorp, len(s.Corp.Deck)},
		{actions.ActionSideRunner, len(s.Runner.Deck)},
	}

	for _, size := range deckSizes {
		if size.length < OpeningHandSize {
			return InsufficientCardsError{
				Needed: OpeningHandSize,
				Have:   uint(size.length),
				Side:   size.side,
			}
		}
	}

	corpHand, _ := s.Corp.Deck.PopN(OpeningHandSize)
	runnerHand, _ := s.Runner.Deck.PopN(OpeningHandSize)

	s.Corp.Hand = corpHand
	s.Runner.Hand = runnerHand
	return nil
}

func (s *GameState) CloneGame() *GameState {
	return &GameState{
		currentState: new(s.currentState.Clone()),
		history:      slices.Clone(s.history),
	}
}
