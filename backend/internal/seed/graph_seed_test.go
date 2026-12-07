package seed

import (
	"testing"

	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/domain"
)

func TestBuildGraphConnectsScenarioEndsToExitPoint(t *testing.T) {
	nodes, err := buildGraph([][]dialogBlock{{
		{SymptomComplexID: "schizophrenic", InternalMessage: "intro"},
		{PlayerMessages: []string{"hello"}, NPCMessages: []string{"reply one", "reply two"}},
		{AfterTests: true, PlayerMessages: []string{"How was it?"}, NPCMessages: []string{"Fine."}},
	}})
	if err != nil {
		t.Fatal(err)
	}

	var exits []*domain.Node
	for _, node := range nodes {
		if node.Method == domain.NodeMethodExitPoint {
			exits = append(exits, node)
		}
	}

	if len(exits) != 1 {
		t.Fatalf("exit nodes = %d, want one", len(exits))
	}
	if len(exits[0].Next) != 0 {
		t.Fatalf("exit node has %d outgoing edges, want none", len(exits[0].Next))
	}

	var terminalReplies int
	for _, node := range nodes {
		if node.Method != domain.NodeMethodNPCReplica {
			continue
		}
		if len(node.Next) == 1 && node.Next[0] == exits[0] {
			terminalReplies++
		}
	}
	if terminalReplies != 1 {
		t.Fatalf("NPC replies linked to exit = %d, want the final ending reply", terminalReplies)
	}

	var gates []*domain.Node
	for _, node := range nodes {
		if node.Method == domain.NodeMethodAssessmentPoint {
			gates = append(gates, node)
		}
	}
	if len(gates) != 1 || len(gates[0].Next) != 1 ||
		gates[0].Next[0].Method != domain.NodeMethodPlayerReplica {
		t.Fatalf("assessment gates = %#v, want one gate before the ending dialogue", gates)
	}
}

func TestBuildGraphRemovesLeadingDotsFromNPCReplies(t *testing.T) {
	nodes, err := buildGraph([][]dialogBlock{{
		{SymptomComplexID: "schizophrenic", InternalMessage: "intro"},
		{
			AfterTests:     true,
			PlayerMessages: []string{"hello"},
			NPCMessages:    []string{"...Hello", "..."},
		},
	}})
	if err != nil {
		t.Fatal(err)
	}

	var replies []string
	for _, node := range nodes {
		if node.Method == domain.NodeMethodNPCReplica {
			replies = append(replies, node.Cont.Data)
		}
	}
	if len(replies) != 2 || replies[0] != "Hello" || replies[1] != "*молчит*" {
		t.Fatalf("NPC replies = %#v, want [Hello *молчит*]", replies)
	}
}
