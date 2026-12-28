package actions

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
