package services

import (
	"context"
	"errors"
	"math/rand"
	"sort"
	"sync"

	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/domain"
)

var (
	ErrGameNotStarted         = errors.New("game is not started")
	ErrInvalidChoice          = errors.New("invalid player choice")
	ErrStartNotFound          = errors.New("start node is not found")
	ErrNoResponse             = errors.New("player choice has no NPC response")
	ErrSymptomComplexNotFound = errors.New("game has no symptom complex")
	ErrScenarioNotFinished    = errors.New("scenario is not finished")
)

type GameNodeRepository interface {
	FindByMethod(ctx context.Context, method string) ([]*domain.Node, error)
	FindNext(ctx context.Context, nodeID int64) ([]*domain.Node, error)
}

type GameService struct {
	mu        sync.RWMutex
	userNodes map[int64]*domain.Node
	complexes map[int64]string
	phases    map[int64]gamePhase
	NodeRepo  GameNodeRepository
}

type gamePhase int

const (
	phaseStory gamePhase = iota
	phaseTests
	phaseEnding
	phaseDiagnosis
)

type PlayerTurn struct {
	Choice   *domain.Node
	Response *domain.Node
}

func NewGameService(nodeRepo GameNodeRepository) *GameService {
	return &GameService{
		userNodes: make(map[int64]*domain.Node),
		complexes: make(map[int64]string),
		phases:    make(map[int64]gamePhase),
		NodeRepo:  nodeRepo,
	}
}

func (gs *GameService) Start(u *domain.User) error {
	if u == nil {
		return ErrGameNotStarted
	}
	if gs.NodeRepo == nil {
		return ErrStartNotFound
	}

	startNodes, err := gs.NodeRepo.FindByMethod(context.Background(), domain.NodeMethodStartPoint)
	if err != nil {
		return err
	}
	if len(startNodes) == 0 {
		return ErrStartNotFound
	}

	start := randomNode(startNodes)
	next, err := gs.NodeRepo.FindNext(context.Background(), start.ID)
	if err != nil {
		return err
	}

	internals := make([]*domain.Node, 0, len(next))
	for _, node := range next {
		if node != nil && node.Method == domain.NodeMethodInternalMsg {
			internals = append(internals, node)
		}
	}
	if len(internals) == 0 {
		return ErrStartNotFound
	}
	current := randomNode(internals)
	if current.SymptomComplexID == "" {
		return ErrSymptomComplexNotFound
	}

	gs.mu.Lock()
	gs.userNodes[u.ID] = current
	gs.complexes[u.ID] = current.SymptomComplexID
	gs.phases[u.ID] = phaseStory
	gs.mu.Unlock()
	return nil
}

func (gs *GameService) CurrentSymptomComplexID(playerID int64) (string, bool) {
	gs.mu.RLock()
	defer gs.mu.RUnlock()
	id, exists := gs.complexes[playerID]
	return id, exists && id != ""
}

func (gs *GameService) CanRunAssessments(playerID int64) bool {
	gs.mu.RLock()
	defer gs.mu.RUnlock()
	current, exists := gs.userNodes[playerID]
	return exists && current != nil &&
		current.Method == domain.NodeMethodAssessmentPoint &&
		gs.phases[playerID] == phaseTests
}

func (gs *GameService) IsDiagnosisPhase(playerID int64) bool {
	gs.mu.RLock()
	defer gs.mu.RUnlock()
	current, exists := gs.userNodes[playerID]
	return exists && current != nil &&
		current.Method == domain.NodeMethodExitPoint &&
		gs.phases[playerID] == phaseDiagnosis
}

func (gs *GameService) IsEndingPhase(playerID int64) bool {
	gs.mu.RLock()
	defer gs.mu.RUnlock()
	return gs.phases[playerID] == phaseEnding
}

func (gs *GameService) StartEnding(playerID int64) ([]*domain.Node, error) {
	gs.mu.Lock()
	current, exists := gs.userNodes[playerID]
	if !exists || current == nil || current.Method != domain.NodeMethodAssessmentPoint ||
		gs.phases[playerID] != phaseTests {
		gs.mu.Unlock()
		return nil, ErrScenarioNotFinished
	}
	gs.phases[playerID] = phaseEnding
	gs.mu.Unlock()

	choices, err := gs.AvailableMoves(playerID)
	if err != nil || len(choices) == 0 {
		gs.mu.Lock()
		gs.phases[playerID] = phaseTests
		gs.mu.Unlock()
		if err != nil {
			return nil, err
		}
		return nil, ErrStartNotFound
	}
	return choices, nil
}

func (gs *GameService) AvailableSymptomComplexIDs() ([]string, error) {
	nodes, err := gs.NodeRepo.FindByMethod(context.Background(), domain.NodeMethodInternalMsg)
	if err != nil {
		return nil, err
	}
	uniqueIDs := make(map[string]struct{}, len(nodes))
	for _, node := range nodes {
		if node != nil && node.SymptomComplexID != "" {
			uniqueIDs[node.SymptomComplexID] = struct{}{}
		}
	}
	ids := make([]string, 0, len(uniqueIDs))
	for id := range uniqueIDs {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids, nil
}

func (gs *GameService) End(playerID int64) {
	gs.mu.Lock()
	defer gs.mu.Unlock()
	delete(gs.userNodes, playerID)
	delete(gs.complexes, playerID)
	delete(gs.phases, playerID)
}

func (gs *GameService) PlayerMove(playerID int64, playerChoice int64) ([]*domain.Node, error) {
	turn, err := gs.PlayerMoveTurn(playerID, playerChoice)
	if err != nil {
		return nil, err
	}
	return []*domain.Node{turn.Response}, nil
}

func (gs *GameService) PlayerMoveTurn(playerID int64, playerChoice int64) (*PlayerTurn, error) {
	gs.mu.RLock()
	current, exists := gs.userNodes[playerID]
	phase := gs.phases[playerID]
	gs.mu.RUnlock()
	if !exists || current == nil || phase == phaseTests || phase == phaseDiagnosis {
		return nil, ErrGameNotStarted
	}

	choices, err := gs.NodeRepo.FindNext(context.Background(), current.ID)
	if err != nil {
		return nil, err
	}

	var selected *domain.Node
	for _, choice := range choices {
		if choice != nil && choice.Method == domain.NodeMethodPlayerReplica && choice.ID == playerChoice {
			selected = choice
			break
		}
	}
	if selected == nil {
		return nil, ErrInvalidChoice
	}

	responses, err := gs.NodeRepo.FindNext(context.Background(), selected.ID)
	if err != nil {
		return nil, err
	}
	npcResponses := make([]*domain.Node, 0, len(responses))
	for _, response := range responses {
		if response != nil && response.Method == domain.NodeMethodNPCReplica {
			npcResponses = append(npcResponses, response)
		}
	}
	if len(npcResponses) == 0 {
		return nil, ErrNoResponse
	}
	reply := randomNode(npcResponses)

	next, err := gs.NodeRepo.FindNext(context.Background(), reply.ID)
	if err != nil {
		return nil, err
	}
	current = reply
	nextPhase := phase
	for _, node := range next {
		if node == nil {
			continue
		}
		switch node.Method {
		case domain.NodeMethodAssessmentPoint:
			current = node
			nextPhase = phaseTests
		case domain.NodeMethodExitPoint:
			current = node
			if phase == phaseEnding {
				nextPhase = phaseDiagnosis
			} else {
				nextPhase = phaseTests
			}
		}
	}

	gs.mu.Lock()
	gs.userNodes[playerID] = current
	gs.phases[playerID] = nextPhase
	gs.mu.Unlock()

	return &PlayerTurn{Choice: selected, Response: reply}, nil
}

func (gs *GameService) AvailableMoves(playerID int64) ([]*domain.Node, error) {
	gs.mu.RLock()
	current, exists := gs.userNodes[playerID]
	phase := gs.phases[playerID]
	gs.mu.RUnlock()
	if !exists || current == nil {
		return nil, ErrGameNotStarted
	}
	if phase == phaseTests || phase == phaseDiagnosis {
		return []*domain.Node{}, nil
	}
	nodes, err := gs.NodeRepo.FindNext(context.Background(), current.ID)
	if err != nil {
		return nil, err
	}
	choices := make([]*domain.Node, 0, len(nodes))
	for _, node := range nodes {
		if node != nil && node.Method == domain.NodeMethodPlayerReplica {
			choices = append(choices, node)
		}
	}
	return choices, nil
}

func randomNode(nodes []*domain.Node) *domain.Node {
	return nodes[rand.Intn(len(nodes))]
}
