package domain

import (
	"encoding/json"
	"time"
)

type Dialog struct {
	ID                  int64           `json:"id"`
	UserID              int64           `json:"-"`
	SymptomComplexID    string          `json:"symptom_complex_id"`
	SymptomComplexTitle string          `json:"symptom_complex_title,omitempty"`
	DiagnosisID         string          `json:"diagnosis_id,omitempty"`
	DiagnosisTitle      string          `json:"diagnosis_title,omitempty"`
	FullName            string          `json:"full_name"`
	Course              int             `json:"course"`
	StartedAt           time.Time       `json:"started_at"`
	EndedAt             *time.Time      `json:"ended_at,omitempty"`
	Messages            []DialogMessage `json:"messages,omitempty"`
	Tests               []DialogTest    `json:"tests,omitempty"`
}

type DialogMessage struct {
	Step      int64     `json:"step"`
	Speaker   string    `json:"speaker"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

type AssessmentTest struct {
	ID               string          `json:"id"`
	SymptomComplexID string          `json:"-"`
	Title            string          `json:"title"`
	Category         string          `json:"category"`
	Description      string          `json:"description"`
	Result           json.RawMessage `json:"result"`
}

type SymptomComplex struct {
	ID    string           `json:"id"`
	Title string           `json:"title"`
	Tests []AssessmentTest `json:"tests"`
}

type DialogTest struct {
	ID               string          `json:"id"`
	SymptomComplexID string          `json:"symptom_complex_id"`
	Title            string          `json:"title"`
	Category         string          `json:"category"`
	Result           json.RawMessage `json:"result"`
	SelectedAt       time.Time       `json:"selected_at"`
}
