package analytics

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"time"
)

const DefaultSessionTimeout = 30 * time.Minute

type SessionEvent struct {
	DistinctID string
	EventName  string
	OccurredAt time.Time
	Properties map[string]interface{}
}

type Session struct {
	SessionID       string    `json:"session_id"`
	DistinctID      string    `json:"distinct_id"`
	StartedAt       time.Time `json:"started_at"`
	EndedAt         time.Time `json:"ended_at"`
	DurationSeconds int64     `json:"duration_seconds"`
	EventCount      int       `json:"event_count"`
	Pageviews       int       `json:"pageviews"`
	EntryPage       string    `json:"entry_page"`
	ExitPage        string    `json:"exit_page"`
	Referrer        string    `json:"referrer,omitempty"`
	ReferringDomain string    `json:"referring_domain,omitempty"`
	UTMSource       string    `json:"utm_source,omitempty"`
	UTMMedium       string    `json:"utm_medium,omitempty"`
	UTMCampaign     string    `json:"utm_campaign,omitempty"`
	UTMTerm         string    `json:"utm_term,omitempty"`
	UTMContent      string    `json:"utm_content,omitempty"`
}

type SessionCount struct {
	Value string `json:"value"`
	Count int64  `json:"count"`
}

type SessionsResponse struct {
	TotalSessions       int64          `json:"total_sessions"`
	AvgDurationSeconds  int64          `json:"avg_duration_seconds"`
	TopEntryPages       []SessionCount `json:"top_entry_pages"`
	TopReferringDomains []SessionCount `json:"top_referring_domains"`
	Sessions            []Session      `json:"sessions"`
}

func propStr(p map[string]interface{}, key string) string {
	s, _ := p[key].(string)
	return s
}

// DeriveSessions groups events into sessions. Events carrying a client
// `$session_id` are grouped by it; the rest are grouped per distinct_id and
// split whenever the gap between consecutive events exceeds timeout.
// Attribution (referrer/UTM) is first-touch: the first non-empty value wins.
func DeriveSessions(events []SessionEvent, timeout time.Duration) []Session {
	if timeout <= 0 {
		timeout = DefaultSessionTimeout
	}
	sorted := make([]SessionEvent, len(events))
	copy(sorted, events)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].OccurredAt.Before(sorted[j].OccurredAt) })

	var out []*Session
	byClient := map[string]*Session{}
	openByUser := map[string]*Session{}

	for _, e := range sorted {
		var s *Session
		if cid := propStr(e.Properties, "$session_id"); cid != "" {
			s = byClient[cid]
			if s == nil {
				s = &Session{SessionID: cid, DistinctID: e.DistinctID, StartedAt: e.OccurredAt, EndedAt: e.OccurredAt}
				byClient[cid] = s
				out = append(out, s)
			}
		} else if e.DistinctID != "" {
			s = openByUser[e.DistinctID]
			if s == nil || e.OccurredAt.Sub(s.EndedAt) > timeout {
				sum := sha256.Sum256([]byte(e.DistinctID + "|" + e.OccurredAt.UTC().Format(time.RFC3339Nano)))
				s = &Session{SessionID: hex.EncodeToString(sum[:8]), DistinctID: e.DistinctID, StartedAt: e.OccurredAt, EndedAt: e.OccurredAt}
				openByUser[e.DistinctID] = s
				out = append(out, s)
			}
		} else {
			continue
		}

		s.EndedAt = e.OccurredAt
		s.EventCount++
		if e.EventName == "$pageview" {
			s.Pageviews++
		}
		if path := propStr(e.Properties, "$pathname"); path != "" {
			if s.EntryPage == "" {
				s.EntryPage = path
			}
			s.ExitPage = path
		}
		first := func(dst *string, key string) {
			if *dst == "" {
				*dst = propStr(e.Properties, key)
			}
		}
		first(&s.Referrer, "$referrer")
		first(&s.ReferringDomain, "$referring_domain")
		first(&s.UTMSource, "utm_source")
		first(&s.UTMMedium, "utm_medium")
		first(&s.UTMCampaign, "utm_campaign")
		first(&s.UTMTerm, "utm_term")
		first(&s.UTMContent, "utm_content")
	}

	res := make([]Session, 0, len(out))
	for _, s := range out {
		s.DurationSeconds = int64(s.EndedAt.Sub(s.StartedAt).Seconds())
		res = append(res, *s)
	}
	return res
}

func topCounts(m map[string]int64, n int) []SessionCount {
	items := make([]SessionCount, 0, len(m))
	for k, v := range m {
		items = append(items, SessionCount{Value: k, Count: v})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Count != items[j].Count {
			return items[i].Count > items[j].Count
		}
		return items[i].Value < items[j].Value
	})
	if len(items) > n {
		items = items[:n]
	}
	return items
}

// SummarizeSessions aggregates sessions; Sessions holds the most recent `limit`.
func SummarizeSessions(sessions []Session, limit int) *SessionsResponse {
	r := &SessionsResponse{TotalSessions: int64(len(sessions))}
	var total int64
	entries, refs := map[string]int64{}, map[string]int64{}
	for _, s := range sessions {
		total += s.DurationSeconds
		if s.EntryPage != "" {
			entries[s.EntryPage]++
		}
		if s.ReferringDomain != "" {
			refs[s.ReferringDomain]++
		}
	}
	if len(sessions) > 0 {
		r.AvgDurationSeconds = total / int64(len(sessions))
	}
	r.TopEntryPages = topCounts(entries, 10)
	r.TopReferringDomains = topCounts(refs, 10)

	recent := make([]Session, len(sessions))
	copy(recent, sessions)
	sort.Slice(recent, func(i, j int) bool { return recent[i].StartedAt.After(recent[j].StartedAt) })
	if limit > 0 && len(recent) > limit {
		recent = recent[:limit]
	}
	r.Sessions = recent
	return r
}
