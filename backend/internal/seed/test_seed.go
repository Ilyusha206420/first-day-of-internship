package seed

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/domain"
)

type TestSeederRepository interface {
	Sync(ctx context.Context, complexes []*domain.SymptomComplex) error
}

func CompareAndSeedTests(ctx context.Context, filePath string, repo TestSeederRepository) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("read assessment configuration: %w", err)
	}

	var config struct {
		SymptomComplexes []domain.SymptomComplex `json:"symptom_complexes"`
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&config); err != nil {
		return fmt.Errorf("decode assessment configuration: %w", err)
	}
	if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
		if err == nil {
			return errors.New("decode assessment configuration: multiple JSON values")
		}
		return fmt.Errorf("decode assessment configuration: %w", err)
	}

	if len(config.SymptomComplexes) == 0 {
		return errors.New("assessment configuration must contain at least one symptom complex")
	}

	complexIDs := make(map[string]struct{}, len(config.SymptomComplexes))
	for i := range config.SymptomComplexes {
		complex := &config.SymptomComplexes[i]
		complex.ID = strings.TrimSpace(complex.ID)
		complex.Title = strings.TrimSpace(complex.Title)
		if complex.ID == "" || complex.Title == "" || len(complex.Tests) == 0 {
			return fmt.Errorf("symptom complex %d must have an id, title, and tests", i+1)
		}
		if _, exists := complexIDs[complex.ID]; exists {
			return fmt.Errorf("duplicate symptom complex id %q", complex.ID)
		}
		complexIDs[complex.ID] = struct{}{}

		testIDs := make(map[string]struct{}, len(complex.Tests))
		for j := range complex.Tests {
			test := &complex.Tests[j]
			test.ID = strings.TrimSpace(test.ID)
			if test.ID == "" || strings.TrimSpace(test.Title) == "" ||
				strings.TrimSpace(test.Category) == "" || strings.TrimSpace(test.Description) == "" ||
				len(test.Result) == 0 || !json.Valid(test.Result) {
				return fmt.Errorf("test %d in symptom complex %q has invalid fields or result JSON", j+1, complex.ID)
			}
			if _, exists := testIDs[test.ID]; exists {
				return fmt.Errorf("duplicate test id %q in symptom complex %q", test.ID, complex.ID)
			}
			testIDs[test.ID] = struct{}{}
			test.SymptomComplexID = complex.ID
		}
	}

	if err := repo.Sync(ctx, complexPointers(config.SymptomComplexes)); err != nil {
		return fmt.Errorf("synchronize assessment configuration: %w", err)
	}
	return nil
}

func complexPointers(complexes []domain.SymptomComplex) []*domain.SymptomComplex {
	result := make([]*domain.SymptomComplex, len(complexes))
	for i := range complexes {
		result[i] = &complexes[i]
	}
	return result
}
