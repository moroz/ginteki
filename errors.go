package ginteki

import (
	"errors"
	"fmt"

	"github.com/moroz/ginteki/actions"
)

type ClicksError struct {
	Needed, Have uint
}

func (e ClicksError) Error() string {
	return fmt.Sprintf("ginteki: need %d clicks, have %d", e.Needed, e.Have)
}

type InsufficientCardsError struct {
	Needed, Have uint
	Side         actions.ActionSide
}

func (e InsufficientCardsError) Error() string {
	return fmt.Sprintf("ginteki: %s need %d cards, have %d", e.Side, e.Needed, e.Have)
}

var (
	ErrInvalidAction           = errors.New("ginteki: invalid action")
	ErrInvalidSide             = errors.New("ginteki: unrecognized actor")
	ErrNoCardsInDeck           = errors.New("ginteki: no cards left in deck")
	ErrIllegalCardDefinitionID = errors.New("ginteki: illegal card definition ID (must not be 0)")
)
