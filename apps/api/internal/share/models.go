package share

import (
	"time"

	"github.com/google/uuid"

	"kinetiq/internal/analytics"
	"kinetiq/internal/annotation"
)

type ScopeConfig struct {
	Title           string `json:"title"`
	Range           string `json:"range"`
	ShowTopEvents   bool   `json:"show_top_events"`
	ShowVolume      bool   `json:"show_volume"`
	ShowAnnotations bool   `json:"show_annotations"`
}

func (s ScopeConfig) WithDefaults() ScopeConfig {
	if s.Title == "" {
		s.Title = "Project Analytics"
	}
	if s.Range == "" {
		s.Range = "7d"
	}
	return s
}

type SharedDashboard struct {
	ID          uuid.UUID   `json:"id"`
	ProjectID   uuid.UUID   `json:"project_id"`
	Slug        string      `json:"slug"`
	ScopeConfig ScopeConfig `json:"scope_config"`
	ExpiresAt   *time.Time  `json:"expires_at,omitempty"`
	CreatedAt   time.Time   `json:"created_at"`
}

// PublicDashboardData contains strictly aggregate metrics (zero PII).
type PublicDashboardData struct {
	Slug        string                     `json:"slug"`
	Title       string                     `json:"title"`
	Range       string                     `json:"range"`
	From        string                     `json:"from"`
	To          string                     `json:"to"`
	Summary     *analytics.SummaryResponse `json:"summary"`
	Volume      *analytics.VolumeResponse  `json:"volume,omitempty"`
	TopEvents   []analytics.TopEventItem   `json:"top_events,omitempty"`
	Annotations []annotation.Annotation    `json:"annotations,omitempty"`
	Cached      bool                       `json:"cached,omitempty"`
}
