package ginteki

import "github.com/moroz/ginteki/actions"

func reduce(s State, action actions.Action) (State, error) {
	switch action.(type) {
	case actions.GetCredit:
		return processGetCreditAction(s, action)
	case actions.DrawCard:
		return processDrawCardAction(s, action)

	default:
		return State{}, ErrInvalidAction
	}
}

func getActor(s *State, side actions.ActionSide) (*Side, error) {
	switch side {
	case actions.ActionSideCorp:
		return &s.Corp.Side, nil
	case actions.ActionSideRunner:
		return &s.Runner.Side, nil
	default:
		return nil, ErrInvalidSide
	}
}

func processGetCreditAction(s State, action actions.Action) (State, error) {
	actor, err := getActor(&s, action.ActingSide())
	if err != nil {
		return State{}, err
	}

	if actor.Clicks == 0 {
		return State{}, ClicksError{Needed: 1, Have: 0}
	}
	actor.Clicks--
	actor.Credits++

	return s, nil
}

func processDrawCardAction(s State, action actions.Action) (State, error) {
	actor, err := getActor(&s, action.ActingSide())
	if err != nil {
		return State{}, err
	}

	if actor.Clicks == 0 {
		return State{}, ClicksError{Needed: 1, Have: 0}
	}
	actor.Clicks--

	card, ok := actor.Deck.Pop()
	if !ok {
		return State{}, ErrNoCardsInDeck
	}

	actor.Hand.Push(card)
	return s, nil
}
