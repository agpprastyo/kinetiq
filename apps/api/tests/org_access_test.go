package tests

import (
	"context"
	"os"
	"testing"

	"github.com/google/uuid"
	"kinetiq/internal/app"
)

func TestOrgRoleEnforcement(t *testing.T) {
	os.Setenv("AUTH_INTERNAL_SECRET", "test-internal-secret")
	os.Setenv("AUTH_BASE_URL", "http://localhost:3001")

	ctx := context.Background()
	container, err := app.NewContainer(ctx)
	if err != nil {
		t.Fatalf("failed to create container: %v", err)
	}

	db := container.DBPool
	orgID := uuid.New()
	userIDViewer := "user_viewer_1"
	userIDOwner := "user_owner_1"

	// Insert test org & memberships
	_, err = db.Exec(ctx, "INSERT INTO organizations (id, name) VALUES ($1, $2)", orgID, "Acme Corp")
	if err != nil {
		t.Fatalf("failed to insert org: %v", err)
	}
	_, err = db.Exec(ctx, "INSERT INTO organization_members (organization_id, user_id, role) VALUES ($1, $2, 'viewer'), ($1, $3, 'owner')", orgID, userIDViewer, userIDOwner)
	if err != nil {
		t.Fatalf("failed to insert members: %v", err)
	}

	svc := container.ProjectService

	// Viewer cannot perform manage actions
	canAdmin, err := svc.CanUserManageOrg(ctx, userIDViewer, orgID.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if canAdmin {
		t.Errorf("expected viewer cannot manage org, got true")
	}

	// Owner can perform manage actions
	canAdminOwner, err := svc.CanUserManageOrg(ctx, userIDOwner, orgID.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !canAdminOwner {
		t.Errorf("expected owner can manage org, got false")
	}

	// Better-Auth "member" table with non-UUID org ID ("org_...")
	for _, uid := range []string{"ba_owner", "ba_admin", "ba_viewer", "ba_proj_admin"} {
		ensureTestUser(t, ctx, db, uid)
	}
	baOrgID := "org_" + uuid.NewString()[:12]
	if _, err := db.Exec(ctx, `INSERT INTO "organization" (id, name, slug) VALUES ($1, 'BA Org', $1)`, baOrgID); err != nil {
		t.Fatalf("failed to insert Better-Auth org: %v", err)
	}
	defer func() {
		_, _ = db.Exec(ctx, `DELETE FROM "organization" WHERE id = $1`, baOrgID)
	}()

	if _, err := db.Exec(ctx, `
		INSERT INTO "member" (id, "organizationId", "userId", role, "scopeType")
		VALUES
			($1, $2, 'ba_owner', 'owner', 'workspace'),
			($3, $2, 'ba_admin', 'admin', 'workspace'),
			($4, $2, 'ba_viewer', 'viewer', 'workspace'),
			($5, $2, 'ba_proj_admin', 'admin', 'project')
	`, "mem_o_"+uuid.NewString()[:8], baOrgID, "mem_a_"+uuid.NewString()[:8], "mem_v_"+uuid.NewString()[:8], "mem_p_"+uuid.NewString()[:8]); err != nil {
		t.Fatalf("failed to insert Better-Auth members: %v", err)
	}

	for _, tc := range []struct {
		userID string
		want   bool
	}{
		{"ba_owner", true},
		{"ba_admin", true},
		{"ba_viewer", false},
		{"ba_proj_admin", false},
		{"ba_outsider", false},
	} {
		got, err := svc.CanUserManageOrg(ctx, tc.userID, baOrgID)
		if err != nil {
			t.Fatalf("CanUserManageOrg(%s): unexpected error %v", tc.userID, err)
		}
		if got != tc.want {
			t.Errorf("CanUserManageOrg(%s): got %v, want %v", tc.userID, got, tc.want)
		}
	}
}
