package ginteki

func NewTestGameState(state State) *GameState {
	return &GameState{
		currentState: &state,
	}
}
