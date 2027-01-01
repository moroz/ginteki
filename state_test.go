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

func TestNewGame(t *testing.T) {
	game := ginteki.NewGame(ginteki.NewGameOptions{
		CorpOptions:   ginteki.NewCorpStateParams{},
		RunnerOptions: ginteki.NewRunnerStateParams{},
	})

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
	game := ginteki.NewGame(ginteki.NewGameOptions{})
	assert.NotNil(t, game)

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
	game := ginteki.NewGame(ginteki.NewGameOptions{
		CorpOptions: ginteki.NewCorpStateParams{
			Deck: deck.Deck[cards.Card]{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J"},
		},
		RunnerOptions: ginteki.NewRunnerStateParams{
			Deck: deck.Deck[cards.Card]{"K", "L", "M", "N", "O", "P", "Q", "R", "S", "T"},
		},
		RNG: *rand.NewPCG(42, 43),
	})

	before := game.CurrentState()
	assert.EqualValues(t, 3, before.Corp.Clicks)
	assert.EqualValues(t, 4, before.Runner.Clicks)

	t.Run("corp draws", func(t *testing.T) {
		s, err := game.CloneGame().ProcessAction(actions.DrawCard{Side: actions.ActionSideCorp})
		require.NoError(t, err)
		require.NotEqual(t, before, s)

		assert.EqualValues(t, 2, s.Corp.Clicks)
		assert.EqualValues(t, 4, s.Runner.Clicks)

		assert.EqualValues(t, []cards.Card{"J"}, s.Corp.Hand.Slice())
		assert.Len(t, s.Corp.Deck.Slice(), 9)

		assert.Empty(t, s.Runner.Hand)
		assert.Len(t, s.Runner.Deck.Slice(), 10)
	})

	t.Run("runner draws", func(t *testing.T) {
		before := game.CurrentState()

		s, err := game.CloneGame().ProcessAction(actions.DrawCard{Side: actions.ActionSideRunner})
		require.NoError(t, err)
		require.NotEqual(t, before, s)

		assert.EqualValues(t, 3, s.Corp.Clicks)
		assert.EqualValues(t, 3, s.Runner.Clicks)

		assert.EqualValues(t, []cards.Card{"T"}, s.Runner.Hand.Slice())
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
