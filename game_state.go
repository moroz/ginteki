package ginteki

import "github.com/moroz/ginteki/actions"

type GameState struct {
	currentState *State
	history      []State
}

func (s *GameState) ProcessAction(action actions.Action) (State, error) {
	state, err := reduce(s.currentState.Clone(), action)
	if err != nil {
		return State{}, err
	}

	s.currentState = &state
	s.history = append(s.history, state.Clone())

	return state.Clone(), nil
}

func (s *GameState) CurrentState() State {
	return s.currentState.Clone()
}
