package domain

const (
	NodeMethodStartPoint      = "START_POINT"
	NodeMethodInternalMsg     = "INTERNAL_MSG"
	NodeMethodPlayerReplica   = "PLAYER_REPLICA"
	NodeMethodNPCReplica      = "NPC_REPLICA"
	NodeMethodAssessmentPoint = "ASSESSMENT_POINT"
	NodeMethodExitPoint       = "EXIT_POINT"
)

type Node struct {
	ID               int64
	Method           string
	SymptomComplexID string
	Cont             *Content
	Next             []*Node
}

func NewNode(id int64, method string, cont *Content) *Node {
	return &Node{
		ID:     id,
		Method: method,
		Cont:   cont,
	}
}
