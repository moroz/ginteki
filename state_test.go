package ginteki_test

import (
	"math/rand/v2"
	"testing"

	"github.com/moroz/ginteki"
	"github.com/moroz/ginteki/actions"
	"github.com/moroz/ginteki/cards"
	"github.com/moroz/ginteki/internal/deck"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func GameFixture(overrides ...func(options *ginteki.NewGameOptions) error) (*ginteki.GameState, error) {
	params := ginteki.NewGameOptions{
		CorpOptions: ginteki.NewCorpStateParams{
			Identity: cards.DefinitionID(1),
		},
		RunnerOptions: ginteki.NewRunnerStateParams{
			Identity: cards.DefinitionID(2),
		},
		RNG: *rand.NewPCG(42, 43),
	}

	for _, action := range overrides {
		if err := action(&params); err != nil {
			return nil, err
		}
	}

	return ginteki.NewGame(params)
}

func TestNewGame(t *testing.T) {
	game, err := GameFixture()
	require.NoError(t, err)
	require.NotNil(t, game)

	state := game.CurrentState()
	assert.NotNil(t, state)
	assert.NotEqual(t, rand.PCG{}, state.RNG)

	assert.EqualValues(t, 5, state.Corp.Credits)
	assert.EqualValues(t, 5, state.Runner.Credits)

	assert.EqualValues(t, 4, state.Runner.Clicks)
	assert.EqualValues(t, 4, state.Runner.ClicksPerTurn)
	assert.EqualValues(t, 3, state.Corp.Clicks)
	assert.EqualValues(t, 3, state.Corp.ClicksPerTurn)

	assert.Equal(t, 5, state.Corp.HandSize)
	assert.Equal(t, 5, state.Runner.HandSize)
}

func TestGetCredit(t *testing.T) {
	game, err := GameFixture()
	require.NoError(t, err)
	require.NotNil(t, game)

	state, err := game.ProcessAction(actions.GetCredit{
		Side: actions.ActionSideCorp,
	})

	require.NoError(t, err)
	require.NotNil(t, state)

	assert.EqualValues(t, 6, state.Corp.Credits)
	assert.EqualValues(t, 5, state.Runner.Credits)

	assert.EqualValues(t, 2, state.Corp.Clicks)
	assert.EqualValues(t, 3, state.Corp.ClicksPerTurn)

	assert.EqualValues(t, 4, state.Runner.Clicks)
	assert.EqualValues(t, 4, state.Runner.ClicksPerTurn)
}

func TestDrawCard(t *testing.T) {
	game, err := GameFixture(func(o *ginteki.NewGameOptions) error {
		o.CorpOptions.Deck = deck.Deck[cards.DefinitionID]{3, 4, 5, 6, 7, 8, 9, 10, 11, 12}
		o.RunnerOptions.Deck = deck.Deck[cards.DefinitionID]{13, 14, 15, 16, 17, 18, 19, 20, 21, 22}
		return nil
	})
	require.NoError(t, err)
	require.NotNil(t, game)

	before := game.CurrentState()
	assert.EqualValues(t, 3, before.Corp.Clicks)
	assert.EqualValues(t, 4, before.Runner.Clicks)

	t.Run("corp draws", func(t *testing.T) {
		require.NotEmpty(t, before.Corp.Deck)
		expectedCard := before.Corp.Deck[len(before.Corp.Deck)-1]

		s, err := game.CloneGame().ProcessAction(actions.DrawCard{Side: actions.ActionSideCorp})
		require.NoError(t, err)
		require.NotEqual(t, before, s)

		assert.EqualValues(t, 2, s.Corp.Clicks)
		assert.EqualValues(t, 4, s.Runner.Clicks)

		assert.EqualValues(t, []cards.CardID{expectedCard}, s.Corp.Hand.Slice())
		assert.Len(t, s.Corp.Deck.Slice(), 9)

		assert.Empty(t, s.Runner.Hand)
		assert.Len(t, s.Runner.Deck.Slice(), 10)
	})

	t.Run("runner draws", func(t *testing.T) {
		require.NotEmpty(t, before.Runner.Deck)
		expectedCard := before.Runner.Deck[len(before.Runner.Deck)-1]

		s, err := game.CloneGame().ProcessAction(actions.DrawCard{Side: actions.ActionSideRunner})
		require.NoError(t, err)
		require.NotEqual(t, before, s)

		assert.EqualValues(t, 3, s.Corp.Clicks)
		assert.EqualValues(t, 3, s.Runner.Clicks)

		assert.EqualValues(t, []cards.CardID{expectedCard}, s.Runner.Hand.Slice())
		assert.Len(t, s.Runner.Deck.Slice(), 9)

		assert.Empty(t, s.Corp.Hand)
		assert.Len(t, s.Corp.Deck.Slice(), 10)
	})

	t.Run("corp draws from an empty deck", func(t *testing.T) {
		before := game.CurrentState()

		// swap hand with deck so that the deck is empty and all cards are in hand
		before.Corp.Deck, before.Corp.Hand = before.Corp.Hand, before.Corp.Deck

		game := ginteki.NewTestGameState(before)
		_, err := game.ProcessAction(actions.DrawCard{Side: actions.ActionSideCorp})
		assert.ErrorIs(t, err, ginteki.ErrNoCardsInDeck)
		assert.Equal(t, before, game.CurrentState())
	})

	t.Run("runner draws from an empty deck", func(t *testing.T) {
		before := game.CurrentState()
		before.Runner.Deck, before.Runner.Hand = before.Runner.Hand, before.Runner.Deck

		game := ginteki.NewTestGameState(before)
		_, err := game.ProcessAction(actions.DrawCard{Side: actions.ActionSideRunner})
		assert.ErrorIs(t, err, ginteki.ErrNoCardsInDeck)
		assert.Equal(t, before, game.CurrentState())
	})
}
