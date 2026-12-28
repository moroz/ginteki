package ginteki

type ActionType int

const (
	ActionTypeDrawCard ActionType = iota
	ActionTypeGetCredit
)

type ActionSide int

const (
	ActionSideCorp ActionSide = iota
	ActionSideRunner
)

type Action struct {
	Type ActionType
	Side ActionSide
}
