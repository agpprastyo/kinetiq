package goauth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"kinetiq/internal/auth"
)

const (
	sessionCookieName       = "better-auth.session_token"
	secureSessionCookieName = "__Secure-better-auth.session_token"
	defaultSessionTTL       = 7 * 24 * time.Hour
)

// Client validates Better Auth-compatible sessions directly against PostgreSQL.
type Client struct {
	pool *pgxpool.Pool
}

// NewClient constructs a PostgreSQL-backed auth.Client.
func NewClient(pool *pgxpool.Pool) *Client {
	return &Client{pool: pool}
}

// ExtractSessionToken parses the session token from a Cookie header, stripping any ".sig" suffix.
func ExtractSessionToken(cookieHeader string) string {
	if strings.TrimSpace(cookieHeader) == "" {
		return ""
	}
	req := http.Request{Header: http.Header{"Cookie": {cookieHeader}}}
	for _, name := range []string{secureSessionCookieName, sessionCookieName} {
		if c, err := req.Cookie(name); err == nil {
			val := strings.TrimSpace(c.Value)
			if decoded, derr := url.QueryUnescape(val); derr == nil {
				val = decoded
			}
			if tok, _, hasSig := strings.Cut(val, "."); hasSig {
				val = tok
			}
			if val != "" {
				return val
			}
		}
	}
	return ""
}

// PermissionsForRole maps workspace/member role strings to granular organization permissions.
func PermissionsForRole(role string) []string {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case "owner", "admin":
		return []string{"*:*"}
	case "viewer":
		return []string{"project:read"}
	default:
		return []string{"project:read", "project:write"}
	}
}

// ValidateSession implements auth.Client directly against PostgreSQL without an HTTP sidecar hop.
func (c *Client) ValidateSession(cookie string) (*auth.IntrospectResponse, error) {
	token := ExtractSessionToken(cookie)
	if token == "" {
		return &auth.IntrospectResponse{Authenticated: false}, nil
	}
	if c.pool == nil {
		return nil, errors.New("database pool is nil")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var (
		userID      string
		email       string
		userRole    string
		banned      bool
		expiresAt   time.Time
		activeOrgID *string
	)
	err := c.pool.QueryRow(ctx, `
		SELECT u.id, u.email, u.role, u.banned, s."expiresAt", s."activeOrganizationId"
		FROM "session" s
		JOIN "user" u ON u.id = s."userId"
		WHERE s.token = $1
		LIMIT 1
	`, token).Scan(&userID, &email, &userRole, &banned, &expiresAt, &activeOrgID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return &auth.IntrospectResponse{Authenticated: false}, nil
		}
		return nil, err
	}

	if banned || time.Now().After(expiresAt) {
		return &auth.IntrospectResponse{Authenticated: false}, nil
	}

	effectiveRole := userRole
	if activeOrgID != nil && *activeOrgID != "" {
		var memberRole string
		if merr := c.pool.QueryRow(ctx, `
			SELECT role FROM "member" WHERE "organizationId" = $1 AND "userId" = $2 LIMIT 1
		`, *activeOrgID, userID).Scan(&memberRole); merr == nil && memberRole != "" {
			effectiveRole = memberRole
		}
	}

	resp := &auth.IntrospectResponse{Authenticated: true}
	resp.User.ID = userID
	resp.User.Email = email
	resp.User.Role = effectiveRole
	resp.User.OrganizationPermissions = PermissionsForRole(effectiveRole)
	resp.Session.ExpiresAt = expiresAt.UTC().Format(time.RFC3339)
	resp.Session.ActiveOrganizationID = activeOrgID
	return resp, nil
}

func randomHexID(nBytes int) (string, error) {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
