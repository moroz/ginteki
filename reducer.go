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
	var actor *Side

	switch action.ActingSide() {
	case actions.ActionSideCorp:
		actor = &s.Corp.Side
	case actions.ActionSideRunner:
		actor = &s.Runner.Side
	default:
		return State{}, ErrInvalidAction
	}

	if actor.Clicks == 0 {
		return State{}, ClicksError{Needed: 1, Have: 0}
	}
	actor.Clicks--
	actor.Credits++

	return s, nil
}
