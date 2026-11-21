package superadmin_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"

	"kinetiq/internal/superadmin"
)

type fakeSvc struct {
	superadmin.Service
	limit, offset int
	total         int64
}

func (f *fakeSvc) ListTenants(_ context.Context, limit, offset int) ([]superadmin.TenantDetail, int64, error) {
	f.limit, f.offset = limit, offset
	return nil, f.total, nil
}

func (f *fakeSvc) ListAuditLogs(_ context.Context, limit, offset int) ([]superadmin.AuditLogEntry, int64, error) {
	f.limit, f.offset = limit, offset
	return nil, f.total, nil
}

func get(t *testing.T, f *fakeSvc, path, url string) map[string]any {
	t.Helper()
	h := superadmin.NewHandler(f, nil)
	app := fiber.New()
	app.Get("/ops/tenants", h.ListTenants)
	app.Get("/ops/audit-logs", h.ListAuditLogs)
	resp, err := app.Test(httptest.NewRequest("GET", url, nil))
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("%s: %v %d", url, err, resp.StatusCode)
	}
	b, _ := io.ReadAll(resp.Body)
	var out map[string]any
	_ = json.Unmarshal(b, &out)
	return out["data"].(map[string]any)
}

func TestSuperadminOffsetEnvelope(t *testing.T) {
	for _, path := range []string{"/ops/tenants", "/ops/audit-logs"} {
		f := &fakeSvc{total: 137}
		data := get(t, f, path, path+"?page=2&limit=500")
		pg := data["pagination"].(map[string]any)
		if f.limit != 100 || f.offset != 100 {
			t.Fatalf("%s: limit/offset = %d/%d", path, f.limit, f.offset)
		}
		if pg["total"] != float64(137) || pg["total_pages"] != float64(2) || pg["page"] != float64(2) || pg["limit"] != float64(100) {
			t.Fatalf("%s: %v", path, pg)
		}
		if items, ok := data["items"].([]any); !ok || len(items) != 0 {
			t.Fatalf("%s: items must be [] not null: %v", path, data["items"])
		}
	}
}

func TestSuperadminDefaultsAndLegacyOffset(t *testing.T) {
	f := &fakeSvc{}
	get(t, f, "/ops/tenants", "/ops/tenants")
	if f.limit != 20 || f.offset != 0 {
		t.Fatalf("defaults: %d/%d", f.limit, f.offset)
	}
	get(t, f, "/ops/tenants", "/ops/tenants?offset=40&limit=20")
	if f.offset != 40 {
		t.Fatalf("legacy offset: %d", f.offset)
	}
}
