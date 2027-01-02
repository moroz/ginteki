package actions

import "fmt"

//sumtype:decl
type Action interface {
	isAction()
	ActingSide() ActionSide
}

type ActionSide int

const (
	ActionSideCorp ActionSide = iota + 1
	ActionSideRunner
)

func (s ActionSide) String() string {
	switch s {
	case ActionSideCorp:
		return "corp"
	case ActionSideRunner:
		return "runner"
	default:
		panic(fmt.Sprintf("invalid value for enum ActionSide: %d", s))
	}
}

type BaseAction struct {
	Side ActionSide
}

func (a BaseAction) ActingSide() ActionSide {
	return a.Side
}

type DrawCard struct{ BaseAction }
type GetCredit struct{ BaseAction }

func (a DrawCard) isAction()  {}
func (a GetCredit) isAction() {}

var (
	_ Action = DrawCard{}
	_ Action = GetCredit{}
)
