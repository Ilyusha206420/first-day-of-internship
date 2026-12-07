package services

import (
	"context"
	"testing"

	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/domain"
)

type memoryGameNodeRepository struct {
	nodes []*domain.Node
	edges map[int64][]int64
}

func (r *memoryGameNodeRepository) FindByMethod(_ context.Context, method string) ([]*domain.Node, error) {
	result := make([]*domain.Node, 0)
	for _, node := range r.nodes {
		if node.Method == method {
			result = append(result, node)
		}
	}
	return result, nil
}

func (r *memoryGameNodeRepository) FindNext(_ context.Context, nodeID int64) ([]*domain.Node, error) {
	result := make([]*domain.Node, 0, len(r.edges[nodeID]))
	for _, targetID := range r.edges[nodeID] {
		for _, node := range r.nodes {
			if node.ID == targetID {
				result = append(result, node)
				break
			}
		}
	}
	return result, nil
}

func TestPlayerMoveTransitionsThroughAssessmentsAndEnding(t *testing.T) {
	repo := &memoryGameNodeRepository{
		nodes: []*domain.Node{
			domain.NewNode(1, domain.NodeMethodStartPoint, nil),
			{ID: 2, Method: domain.NodeMethodInternalMsg, SymptomComplexID: "complex-a"},
			domain.NewNode(3, domain.NodeMethodPlayerReplica, nil),
			domain.NewNode(4, domain.NodeMethodPlayerReplica, nil),
			domain.NewNode(5, domain.NodeMethodNPCReplica, nil),
			domain.NewNode(6, domain.NodeMethodNPCReplica, nil),
			domain.NewNode(7, domain.NodeMethodPlayerReplica, nil),
			domain.NewNode(8, domain.NodeMethodNPCReplica, nil),
			domain.NewNode(9, domain.NodeMethodNPCReplica, nil),
			domain.NewNode(10, domain.NodeMethodAssessmentPoint, nil),
			domain.NewNode(11, domain.NodeMethodPlayerReplica, nil),
			domain.NewNode(12, domain.NodeMethodNPCReplica, nil),
			domain.NewNode(13, domain.NodeMethodPlayerReplica, nil),
			domain.NewNode(14, domain.NodeMethodNPCReplica, nil),
			domain.NewNode(15, domain.NodeMethodExitPoint, nil),
		},
		edges: map[int64][]int64{
			1:  {2},
			2:  {3, 4},
			3:  {5, 6},
			4:  {5, 6},
			5:  {7},
			6:  {7},
			7:  {8, 9},
			8:  {10},
			9:  {10},
			10: {11},
			11: {12},
			12: {13},
			13: {14},
			14: {15},
		},
	}

	game := NewGameService(repo)
	player := &domain.User{ID: 42}

	if err := game.Start(player); err != nil {
		t.Fatal(err)
	}
	if game.CanRunAssessments(player.ID) {
		t.Fatal("new scenario is already at the assessment phase")
	}
	choices, err := game.AvailableMoves(player.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(choices) != 2 {
		t.Fatalf("initial choices = %d, want 2", len(choices))
	}

	replies, err := game.PlayerMove(player.ID, 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(replies) != 1 || (replies[0].ID != 5 && replies[0].ID != 6) {
		t.Fatalf("first move replies = %#v, want exactly one random NPC reply", replies)
	}

	choices, err = game.AvailableMoves(player.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(choices) != 1 || choices[0].ID != 7 {
		t.Fatalf("next choices = %#v, want the next player replica", choices)
	}

	replies, err = game.PlayerMove(player.ID, 7)
	if err != nil {
		t.Fatal(err)
	}
	if len(replies) != 1 || (replies[0].ID != 8 && replies[0].ID != 9) {
		t.Fatalf("second story replies = %#v, want exactly one random NPC reply", replies)
	}
	if !game.CanRunAssessments(player.ID) {
		t.Fatal("scenario should reach the assessment phase before the ending")
	}
	choices, err = game.AvailableMoves(player.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(choices) != 0 || !game.CanRunAssessments(player.ID) {
		t.Fatalf("assessment gate state choices=%#v, can assess=%t", choices, game.CanRunAssessments(player.ID))
	}

	choices, err = game.StartEnding(player.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(choices) != 1 || choices[0].ID != 11 {
		t.Fatalf("ending choices = %#v, want the ending dialogue start", choices)
	}

	replies, err = game.PlayerMove(player.ID, 11)
	if err != nil {
		t.Fatal(err)
	}
	if len(replies) != 1 || replies[0].ID != 12 {
		t.Fatalf("ending reply = %#v, want the NPC response", replies)
	}
	choices, err = game.AvailableMoves(player.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(choices) != 1 || choices[0].ID != 13 {
		t.Fatalf("choices after first ending turn = %#v, want next ending reply", choices)
	}
	replies, err = game.PlayerMove(player.ID, 13)
	if err != nil {
		t.Fatal(err)
	}
	if len(replies) != 1 || replies[0].ID != 14 {
		t.Fatalf("final ending replies = %#v, want the final NPC reply", replies)
	}
	if !game.IsDiagnosisPhase(player.ID) {
		t.Fatal("scenario should reach diagnosis selection after the ending")
	}
	choices, err = game.AvailableMoves(player.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(choices) != 0 {
		t.Fatalf("choices after the ending = %#v, want none", choices)
	}
}

func TestAvailableSymptomComplexIDsAreUniqueAndSorted(t *testing.T) {
	repo := &memoryGameNodeRepository{
		nodes: []*domain.Node{
			{ID: 1, Method: domain.NodeMethodInternalMsg, SymptomComplexID: "complex-b"},
			{ID: 2, Method: domain.NodeMethodInternalMsg, SymptomComplexID: "complex-a"},
			{ID: 3, Method: domain.NodeMethodInternalMsg, SymptomComplexID: "complex-b"},
			{ID: 4, Method: domain.NodeMethodInternalMsg},
		},
	}
	game := NewGameService(repo)
	ids, err := game.AvailableSymptomComplexIDs()
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 2 || ids[0] != "complex-a" || ids[1] != "complex-b" {
		t.Fatalf("available symptom complexes = %#v, want sorted unique ids", ids)
	}
}
