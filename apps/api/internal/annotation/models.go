package annotation

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type Annotation struct {
	ID         uuid.UUID       `json:"id"`
	ProjectID  uuid.UUID       `json:"project_id"`
	Label      string          `json:"label"`
	Category   string          `json:"category"`
	OccurredAt time.Time       `json:"occurred_at"`
	Metadata   json.RawMessage `json:"metadata"`
	CreatedAt  time.Time       `json:"created_at"`
}

type CreateInput struct {
	Label      string          `json:"label"`
	Category   string          `json:"category"`
	OccurredAt *time.Time      `json:"occurred_at,omitempty"`
	Metadata   json.RawMessage `json:"metadata,omitempty"`
}

var ValidCategories = map[string]bool{
	"deploy":   true,
	"campaign": true,
	"release":  true,
	"incident": true,
	"other":    true,
}
