package ginteki_test

import (
	"testing"

	"github.com/moroz/ginteki"
	"github.com/stretchr/testify/assert"
)

func TestTurnMechanics(t *testing.T) {
	state := ginteki.NewState()
	assert.NotNil(t, state)
}
