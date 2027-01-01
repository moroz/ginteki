package ginteki

import (
	"errors"
	"fmt"
)

type ClicksError struct {
	Needed, Have uint
}

func (e ClicksError) Error() string {
	return fmt.Sprintf("ginteki: need %d clicks, have %d", e.Needed, e.Have)
}

var (
	ErrInvalidAction           = errors.New("ginteki: invalid action")
	ErrInvalidSide             = errors.New("ginteki: unrecognized actor")
	ErrNoCardsInDeck           = errors.New("ginteki: no cards left in deck")
	ErrIllegalCardDefinitionID = errors.New("ginteki: illegal card definition ID (must not be 0)")
)
