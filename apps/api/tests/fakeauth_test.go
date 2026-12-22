package tests

import (
	"context"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"kinetiq/internal/app"
	"kinetiq/internal/auth"
)

// fakeAuthClient resolves test cookies in-process so tests never depend on the auth service.
type fakeAuthClient struct{}

func (fakeAuthClient) ValidateSession(cookie string) (*auth.IntrospectResponse, error) {
	resp := &auth.IntrospectResponse{Authenticated: true}
	workspaceAdmin := func(id, email, role string) {
		resp.User.ID, resp.User.Email, resp.User.Role = id, email, role
		resp.User.OrganizationPermissions = []string{"*:*"}
	}
	switch {
	case strings.HasPrefix(cookie, "admin_session"):
		workspaceAdmin("admin-1-id", "admin@kinetiq.dev", "owner")
	case strings.HasPrefix(cookie, "ops_session"):
		workspaceAdmin("ops-1-id", "ops@kinetiq.dev", "admin")
	case strings.HasPrefix(cookie, "user1_session"):
		resp.User.ID, resp.User.Email, resp.User.Role = "user-1-id", "user1@example.com", "owner"
	case strings.HasPrefix(cookie, "user2_session"):
		resp.User.ID, resp.User.Email, resp.User.Role = "user-2-id", "user2@example.com", "user"
	default:
		return &auth.IntrospectResponse{Authenticated: false}, nil
	}
	return resp, nil
}

func withFakeAuth(c *app.Container) *app.Container {
	c.AuthClient = fakeAuthClient{}
	return c
}

func setupTestServer() *fiber.App {
	c, err := app.NewContainer(context.Background())
	if err != nil {
		panic(err)
	}
	return app.SetupWithContainer(withFakeAuth(c))
}

func ensureTestUser(t *testing.T, ctx context.Context, pool *pgxpool.Pool, userID string) {
	t.Helper()
	_, err := pool.Exec(ctx, `
		INSERT INTO "user" (id, name, email, "emailVerified", role, "twoFactorEnabled", banned, "isPlatformStaff", "createdAt", "updatedAt")
		VALUES ($1, $1, $2, true, 'user', false, false, false, NOW(), NOW())
		ON CONFLICT (id) DO NOTHING
	`, userID, userID+"-"+uuid.NewString()[:6]+"@example.com")
	if err != nil {
		t.Fatalf("failed to seed test user %s: %v", userID, err)
	}
}
