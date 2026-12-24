package memstore

import (
	"context"
	"testing"
	"time"
)

func TestDiskWAL_DurabilityAcrossReopen(t *testing.T) {
	dir := t.TempDir()

	wal, err := OpenDiskWAL(dir)
	if err != nil {
		t.Fatalf("OpenDiskWAL: %v", err)
	}
	if err := wal.Append([][]byte{[]byte(`{"event_id":"e1"}`), []byte(`{"event_id":"e2"}`)}); err != nil {
		t.Fatalf("Append: %v", err)
	}
	if err := wal.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	// Reopen simulates process restart before worker drained the WAL
	wal2, err := OpenDiskWAL(dir)
	if err != nil {
		t.Fatalf("reopen DiskWAL: %v", err)
	}
	defer func() { _ = wal2.Close() }()

	recs, nextOff, err := wal2.ReadBatch(10)
	if err != nil {
		t.Fatalf("ReadBatch: %v", err)
	}
	if len(recs) != 2 || string(recs[0]) != `{"event_id":"e1"}` || string(recs[1]) != `{"event_id":"e2"}` {
		t.Fatalf("unexpected WAL records: %q", recs)
	}
	if err := wal2.Commit(nextOff); err != nil {
		t.Fatalf("Commit: %v", err)
	}

	recsAfter, _, err := wal2.ReadBatch(10)
	if err != nil {
		t.Fatalf("ReadBatch after commit: %v", err)
	}
	if len(recsAfter) != 0 {
		t.Fatalf("expected empty WAL after commit, got %d records", len(recsAfter))
	}
}

func TestBroker_PublishSubscribeAndUnsubscribe(t *testing.T) {
	b := NewBroker()
	ctx, cancel := context.WithCancel(context.Background())
	ch := b.Subscribe(ctx, "events:pubsub:p1")

	b.Publish("events:pubsub:p1", `{"name":"click"}`)
	select {
	case msg := <-ch:
		if msg != `{"name":"click"}` {
			t.Fatalf("unexpected message: %q", msg)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for pubsub message")
	}

	cancel()
	select {
	case _, ok := <-ch:
		if ok {
			t.Fatal("expected channel to close on cancel")
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for channel close")
	}
}

func TestMemLimiter_ProjectAndBadKey(t *testing.T) {
	lim := NewLimiter()
	if ok, _ := lim.Allow("proj-1", 5, 10, time.Second); !ok {
		t.Fatal("expected first 5 events to be allowed")
	}
	if ok, retry := lim.Allow("proj-1", 6, 10, time.Second); ok || retry <= 0 {
		t.Fatalf("expected 11th event to be throttled, got ok=%v retry=%v", ok, retry)
	}

	for i := 0; i < 3; i++ {
		lim.Allow("ip-1", 1, 3, time.Minute)
	}
	if blocked, retry := lim.Blocked("ip-1", 3); !blocked || retry <= 0 {
		t.Fatalf("expected ip-1 blocked at 3 hits, got blocked=%v retry=%v", blocked, retry)
	}
}

func TestTTLCache(t *testing.T) {
	c := NewTTLCache()
	c.Set("k1", "v1", 50*time.Millisecond)
	if v, ok := c.Get("k1"); !ok || v != "v1" {
		t.Fatalf("expected k1=v1, got ok=%v v=%q", ok, v)
	}
	time.Sleep(70 * time.Millisecond)
	if _, ok := c.Get("k1"); ok {
		t.Fatal("expected k1 to expire")
	}
}
