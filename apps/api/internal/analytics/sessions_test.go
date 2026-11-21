package analytics

import (
	"testing"
	"time"
)

func TestDeriveSessions(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	pv := func(d, path string, at time.Duration, extra map[string]interface{}) SessionEvent {
		p := map[string]interface{}{"$pathname": path}
		for k, v := range extra {
			p[k] = v
		}
		return SessionEvent{DistinctID: d, EventName: "$pageview", OccurredAt: t0.Add(at), Properties: p}
	}

	events := []SessionEvent{
		pv("u1", "/", 0, map[string]interface{}{"utm_source": "google", "$referring_domain": "google.com"}),
		{DistinctID: "u1", EventName: "clicked", OccurredAt: t0.Add(5 * time.Minute), Properties: map[string]interface{}{}},
		pv("u1", "/pricing", 20*time.Minute, map[string]interface{}{"utm_source": "twitter"}),
		// 31-minute gap: new session
		pv("u1", "/docs", 51*time.Minute, nil),
		// other user, out of order input
		pv("u2", "/b", 2*time.Minute, nil),
		pv("u2", "/a", 1*time.Minute, nil),
		// client-provided session id wins over gap rule
		pv("u3", "/x", 0, map[string]interface{}{"$session_id": "client-s"}),
		pv("u3", "/y", 2*time.Hour, map[string]interface{}{"$session_id": "client-s"}),
	}

	got := DeriveSessions(events, 30*time.Minute)
	if len(got) != 4 {
		t.Fatalf("expected 4 sessions, got %d: %+v", len(got), got)
	}
	byKey := map[string]Session{}
	for _, s := range got {
		byKey[s.DistinctID+s.EntryPage] = s
	}

	s1 := byKey["u1/"]
	if s1.DurationSeconds != 1200 || s1.ExitPage != "/pricing" || s1.EventCount != 3 || s1.Pageviews != 2 {
		t.Errorf("u1 session 1 wrong: %+v", s1)
	}
	if s1.UTMSource != "google" || s1.ReferringDomain != "google.com" {
		t.Errorf("first-touch attribution not kept: %+v", s1)
	}
	if s2 := byKey["u1/docs"]; s2.DurationSeconds != 0 || s2.SessionID == s1.SessionID {
		t.Errorf("u1 session 2 wrong: %+v", s2)
	}
	if s := byKey["u2/a"]; s.ExitPage != "/b" || s.DurationSeconds != 60 {
		t.Errorf("u2 session wrong: %+v", s)
	}
	if s := byKey["u3/x"]; s.SessionID != "client-s" || s.DurationSeconds != 7200 {
		t.Errorf("u3 session wrong: %+v", s)
	}
}

func TestSummarizeSessions(t *testing.T) {
	sessions := []Session{
		{EntryPage: "/", DurationSeconds: 100, ReferringDomain: "google.com", UTMSource: "google"},
		{EntryPage: "/", DurationSeconds: 200},
		{EntryPage: "/docs", DurationSeconds: 0},
	}
	r := SummarizeSessions(sessions, 2)
	if r.TotalSessions != 3 || r.AvgDurationSeconds != 100 || len(r.Sessions) != 2 {
		t.Fatalf("bad summary: %+v", r)
	}
	if len(r.TopEntryPages) != 2 || r.TopEntryPages[0].Value != "/" || r.TopEntryPages[0].Count != 2 {
		t.Errorf("bad entry pages: %+v", r.TopEntryPages)
	}
	if len(r.TopReferringDomains) != 1 || r.TopReferringDomains[0].Value != "google.com" {
		t.Errorf("bad referrers: %+v", r.TopReferringDomains)
	}
}
