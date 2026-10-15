package alerting

type AlertRule struct {
	ID             string `json:"id"`
	ProjectID      string `json:"project_id"`
	Name           string `json:"name"`
	EventName      string `json:"event_name"`
	Condition      string `json:"condition"` // spike_gt, drop_lt
	ThresholdCount int64  `json:"threshold_count"`
	WindowMinutes  int    `json:"window_minutes"`
	WebhookURL     string `json:"webhook_url"`
	WebhookSecret  string `json:"webhook_secret"`
}

// EvaluateAlert checks if current event count breaches rule threshold
func EvaluateAlert(rule AlertRule, currentVolume int64) bool {
	switch rule.Condition {
	case "spike_gt":
		return currentVolume > rule.ThresholdCount
	case "drop_lt":
		return currentVolume < rule.ThresholdCount
	default:
		return false
	}
}
