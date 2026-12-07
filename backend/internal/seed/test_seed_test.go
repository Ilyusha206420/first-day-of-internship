package seed

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/domain"
)

type assessmentSeederStub struct {
	complexes []*domain.SymptomComplex
}

func (s *assessmentSeederStub) Sync(_ context.Context, complexes []*domain.SymptomComplex) error {
	s.complexes = complexes
	return nil
}

func TestCompareAndSeedTestsKeepsTestsScopedToComplex(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tests.json")
	content := `{
		"symptom_complexes": [{
			"id": "complex-a",
			"title": "Complex A",
			"tests": [{
				"id": "mmpi",
				"title": "MMPI",
				"category": "Личность",
				"description": "Profile",
				"result": {"metrics": [{"label": "L", "value": "40"}]}
			}]
		}]
	}`
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}

	repo := &assessmentSeederStub{}
	if err := CompareAndSeedTests(context.Background(), path, repo); err != nil {
		t.Fatal(err)
	}
	if len(repo.complexes) != 1 || repo.complexes[0].ID != "complex-a" ||
		len(repo.complexes[0].Tests) != 1 || repo.complexes[0].Tests[0].SymptomComplexID != "complex-a" {
		t.Fatalf("seeded complexes = %#v, want one test scoped to complex-a", repo.complexes)
	}
}
