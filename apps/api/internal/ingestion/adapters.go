package ingestion

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"kinetiq/internal/observability"
	"kinetiq/internal/response"
)

type postHogEvent struct {
	APIKey     string         `json:"api_key"`
	Event      string         `json:"event"`
	DistinctID string         `json:"distinct_id"`
	UUID       string         `json:"uuid"`
	MessageID  string         `json:"messageId"`
	Timestamp  string         `json:"timestamp"`
	Properties map[string]any `json:"properties"`
}

type postHogBatch struct {
	APIKey string         `json:"api_key"`
	Batch  []postHogEvent `json:"batch"`
}

type segmentMessage struct {
	Type        string         `json:"type"`
	MessageID   string         `json:"messageId"`
	Event       string         `json:"event"`
	UserID      string         `json:"userId"`
	AnonymousID string         `json:"anonymousId"`
	Timestamp   string         `json:"timestamp"`
	Properties  map[string]any `json:"properties"`
	Traits      map[string]any `json:"traits"`
	WriteKey    string         `json:"writeKey"`
}

type segmentBatch struct {
	WriteKey string           `json:"writeKey"`
	Batch    []segmentMessage `json:"batch"`
}

func parseOptionalTimestamp(raw string) *time.Time {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	if t, err := time.Parse(time.RFC3339Nano, raw); err == nil {
		return &t
	}
	if t, err := time.Parse(time.RFC3339, raw); err == nil {
		return &t
	}
	return nil
}

func normalizeEventID(candidates ...string) string {
	for _, c := range candidates {
		c = strings.TrimSpace(c)
		if c != "" {
			if len(c) > 64 {
				return c[:64]
			}
			return c
		}
	}
	return uuid.NewString()
}

func postHogToEventPayload(e postHogEvent) (EventPayload, error) {
	eventName := strings.TrimSpace(e.Event)
	if eventName == "" {
		return EventPayload{}, errors.New("missing event name")
	}
	distinctID := strings.TrimSpace(e.DistinctID)
	if distinctID == "" && e.Properties != nil {
		if v, ok := e.Properties["distinct_id"].(string); ok {
			distinctID = strings.TrimSpace(v)
		}
	}
	return EventPayload{
		EventID:    normalizeEventID(e.UUID, e.MessageID),
		EventName:  eventName,
		OccurredAt: parseOptionalTimestamp(e.Timestamp),
		DistinctID: distinctID,
		Properties: e.Properties,
	}, nil
}

func translatePostHogCapture(raw []byte) ([]EventPayload, string, error) {
	var body postHogEvent
	if err := json.Unmarshal(raw, &body); err != nil {
		return nil, "", err
	}
	evt, err := postHogToEventPayload(body)
	if err != nil {
		return nil, "", err
	}
	return []EventPayload{evt}, strings.TrimSpace(body.APIKey), nil
}

func translatePostHogBatch(raw []byte) ([]EventPayload, string, error) {
	var body postHogBatch
	if err := json.Unmarshal(raw, &body); err != nil {
		return nil, "", err
	}
	if len(body.Batch) == 0 {
		return nil, "", errors.New("empty batch")
	}
	events := make([]EventPayload, 0, len(body.Batch))
	for _, item := range body.Batch {
		evt, err := postHogToEventPayload(item)
		if err != nil {
			return nil, "", err
		}
		events = append(events, evt)
	}
	return events, strings.TrimSpace(body.APIKey), nil
}

func segmentToEventPayload(m segmentMessage, defaultType string) (EventPayload, error) {
	msgType := strings.ToLower(strings.TrimSpace(m.Type))
	if msgType == "" {
		msgType = defaultType
	}
	distinctID := strings.TrimSpace(m.UserID)
	if distinctID == "" {
		distinctID = strings.TrimSpace(m.AnonymousID)
	}

	if msgType == "identify" {
		props := make(map[string]any, len(m.Traits)+2)
		for k, v := range m.Traits {
			props[k] = v
		}
		if len(m.Traits) > 0 {
			props["$set"] = m.Traits
		}
		if anon := strings.TrimSpace(m.AnonymousID); anon != "" && m.UserID != "" {
			props["anonymous_id"] = anon
		}
		return EventPayload{
			EventID:    normalizeEventID(m.MessageID),
			EventName:  "$identify",
			OccurredAt: parseOptionalTimestamp(m.Timestamp),
			DistinctID: distinctID,
			Properties: props,
		}, nil
	}

	eventName := strings.TrimSpace(m.Event)
	if eventName == "" {
		return EventPayload{}, errors.New("missing event name")
	}
	return EventPayload{
		EventID:    normalizeEventID(m.MessageID),
		EventName:  eventName,
		OccurredAt: parseOptionalTimestamp(m.Timestamp),
		DistinctID: distinctID,
		Properties: m.Properties,
	}, nil
}

func translateSegmentSingle(raw []byte, defaultType string) ([]EventPayload, string, error) {
	var body segmentMessage
	if err := json.Unmarshal(raw, &body); err != nil {
		return nil, "", err
	}
	evt, err := segmentToEventPayload(body, defaultType)
	if err != nil {
		return nil, "", err
	}
	return []EventPayload{evt}, strings.TrimSpace(body.WriteKey), nil
}

func translateSegmentBatch(raw []byte) ([]EventPayload, string, error) {
	var body segmentBatch
	if err := json.Unmarshal(raw, &body); err != nil {
		return nil, "", err
	}
	if len(body.Batch) == 0 {
		return nil, "", errors.New("empty batch")
	}
	events := make([]EventPayload, 0, len(body.Batch))
	for _, item := range body.Batch {
		evt, err := segmentToEventPayload(item, "track")
		if err != nil {
			return nil, "", err
		}
		events = append(events, evt)
	}
	return events, strings.TrimSpace(body.WriteKey), nil
}

func extractAdapterKey(c *fiber.Ctx, bodyKey string) string {
	authHeader := c.Get("Authorization")
	if strings.HasPrefix(authHeader, "Bearer ") {
		if k := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer ")); k != "" {
			return k
		}
	}
	if strings.HasPrefix(authHeader, "Basic ") {
		decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(strings.TrimPrefix(authHeader, "Basic ")))
		if err == nil {
			user, _, _ := strings.Cut(string(decoded), ":")
			if k := strings.TrimSpace(user); k != "" {
				return k
			}
		}
	}
	return strings.TrimSpace(bodyKey)
}

func (h *Handler) authenticateAdapterKey(c *fiber.Ctx, bodyKey string) (uuid.UUID, bool, error) {
	ctx := c.UserContext()
	ip := c.IP()
	if h.limiter != nil {
		if blocked, retry := h.limiter.IPBlocked(ctx, ip); blocked {
			observability.DefaultMetrics.IngestRequestRejected("ip_throttled")
			return uuid.Nil, false, tooManyRequests(c, retry, "RATE_LIMITED", "Too many invalid API key attempts")
		}
	}

	rawKey := extractAdapterKey(c, bodyKey)
	if rawKey == "" {
		observability.DefaultMetrics.IngestRequestRejected("unauthorized")
		return uuid.Nil, false, response.Error(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "Missing API key")
	}

	projectID, err := h.keyAuth.ValidateKey(ctx, rawKey)
	if err != nil {
		if h.limiter != nil {
			h.limiter.RecordBadKey(ctx, ip)
		}
		observability.DefaultMetrics.IngestRequestRejected("invalid_key")
		return uuid.Nil, false, response.Error(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "Invalid API key")
	}
	return projectID, true, nil
}

func (h *Handler) handleAdapterIngest(c *fiber.Ctx, translate func([]byte) ([]EventPayload, string, error)) error {
	events, bodyKey, err := translate(c.Body())
	if err != nil || len(events) == 0 {
		observability.DefaultMetrics.IngestRequestRejected("invalid_body")
		return response.Error(c, fiber.StatusBadRequest, "INVALID_BODY", "Invalid event JSON payload")
	}
	projectID, ok, authErr := h.authenticateAdapterKey(c, bodyKey)
	if !ok {
		return authErr
	}
	return h.ingestNormalizedEvents(c, projectID, events)
}

// IngestPostHogCapture accepts PostHog /capture single-event payloads.
func (h *Handler) IngestPostHogCapture(c *fiber.Ctx) error {
	return h.handleAdapterIngest(c, translatePostHogCapture)
}

// IngestPostHogBatch accepts PostHog /batch payloads.
func (h *Handler) IngestPostHogBatch(c *fiber.Ctx) error {
	return h.handleAdapterIngest(c, translatePostHogBatch)
}

// IngestSegmentTrack accepts Segment /v1/t track payloads.
func (h *Handler) IngestSegmentTrack(c *fiber.Ctx) error {
	return h.handleAdapterIngest(c, func(raw []byte) ([]EventPayload, string, error) {
		return translateSegmentSingle(raw, "track")
	})
}

// IngestSegmentIdentify accepts Segment /v1/i identify payloads.
func (h *Handler) IngestSegmentIdentify(c *fiber.Ctx) error {
	return h.handleAdapterIngest(c, func(raw []byte) ([]EventPayload, string, error) {
		return translateSegmentSingle(raw, "identify")
	})
}

// IngestSegmentBatch accepts Segment /v1/batch payloads.
func (h *Handler) IngestSegmentBatch(c *fiber.Ctx) error {
	return h.handleAdapterIngest(c, translateSegmentBatch)
}
