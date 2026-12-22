package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestHTTPClientRejectsLegacyTestCookies(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv.Close()

	c := NewHTTPClient(srv.URL, "secret")
	for _, cookie := range []string{"admin_session", "ops_session_x", "user1_session_cookie", "user2_session_cookie"} {
		res, err := c.ValidateSession(cookie)
		if err != nil {
			t.Fatalf("%s: unexpected error %v", cookie, err)
		}
		if res.Authenticated {
			t.Errorf("%s: must not authenticate without auth service approval", cookie)
		}
	}
}

func TestRequireOrganizationPermission_NoUserRoleOwnerBypass(t *testing.T) {
	makeApp := func(userRole string, orgPerms []string) *fiber.App {
		app := fiber.New()
		app.Use(func(c *fiber.Ctx) error {
			c.Locals("userRole", userRole)
			c.Locals("organizationPermissions", orgPerms)
			return c.Next()
		})
		app.Delete("/projects/:id", RequireOrganizationPermission("projects", "delete"), func(c *fiber.Ctx) error {
			return c.SendStatus(fiber.StatusOK)
		})
		return app
	}

	// Regression (#90): userRole="owner" without organizationPermissions MUST NOT bypass RBAC.
	resp, err := makeApp("owner", []string{"analytics:read"}).Test(httptest.NewRequest(http.MethodDelete, "/projects/1", nil))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 when userRole=owner lacks org permission, got %d", resp.StatusCode)
	}

	// Explicit org permission or wildcard is allowed.
	for _, perms := range [][]string{{"projects:delete"}, {"projects:*"}, {"*:*"}} {
		resp, err := makeApp("user", perms).Test(httptest.NewRequest(http.MethodDelete, "/projects/1", nil))
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200 for perms %v, got %d", perms, resp.StatusCode)
		}
	}
}

func TestRequireOrganizationPermission_CEAdminAndOpsRoutes(t *testing.T) {
	makeApp := func(orgPerms []string) *fiber.App {
		app := fiber.New()
		app.Use(func(c *fiber.Ctx) error {
			c.Locals("organizationPermissions", orgPerms)
			return c.Next()
		})
		app.Get("/admin/backup/files", RequireOrganizationPermission("backup", "manage"), func(c *fiber.Ctx) error {
			return c.SendStatus(fiber.StatusOK)
		})
		app.Get("/admin/storage/", RequireOrganizationPermission("storage", "manage"), func(c *fiber.Ctx) error {
			return c.SendStatus(fiber.StatusOK)
		})
		app.Get("/ops/dlq", RequireOrganizationPermission("dlq", "manage"), func(c *fiber.Ctx) error {
			return c.SendStatus(fiber.StatusOK)
		})
		return app
	}

	routes := []string{"/admin/backup/files", "/admin/storage/", "/ops/dlq"}
	for _, route := range routes {
		// Regular member without manage permissions -> 403
		resp, err := makeApp([]string{"analytics:read"}).Test(httptest.NewRequest(http.MethodGet, route, nil))
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusForbidden {
			t.Fatalf("%s: expected 403 for analytics:read, got %d", route, resp.StatusCode)
		}

		// Workspace owner (*:*) -> 200
		resp, err = makeApp([]string{"*:*"}).Test(httptest.NewRequest(http.MethodGet, route, nil))
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("%s: expected 200 for *:*, got %d", route, resp.StatusCode)
		}
	}
}
