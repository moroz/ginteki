package ginteki

import "github.com/moroz/ginteki/actions"

func reduce(s State, action actions.Action) (State, error) {
	switch action.(type) {
	case actions.GetCredit:
		return processGetCreditAction(s, action)

	default:
		return State{}, ErrInvalidAction
	}
}

func processGetCreditAction(s State, action actions.Action) (State, error) {
	return s, nil
}
