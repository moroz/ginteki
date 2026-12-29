package ginteki_test

import (
	"testing"

	"github.com/moroz/ginteki"
	"github.com/moroz/ginteki/actions"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewGame(t *testing.T) {
	state := ginteki.NewState()
	assert.NotNil(t, state)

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
	state := ginteki.NewGame()
	assert.NotNil(t, state)

	newState, err := state.ProcessAction(actions.GetCredit{
		Side: actions.ActionSideCorp,
	})

	require.NoError(t, err)
	require.NotNil(t, newState)

	assert.EqualValues(t, 6, newState.Corp.Credits)
	assert.EqualValues(t, 5, newState.Runner.Credits)

	assert.EqualValues(t, 2, newState.Corp.Clicks)
	assert.EqualValues(t, 3, newState.Corp.ClicksPerTurn)

	assert.EqualValues(t, 4, newState.Runner.Clicks)
	assert.EqualValues(t, 4, newState.Runner.ClicksPerTurn)
}
