package app

import (
	"context"
	"log/slog"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"streampulse/internal/auth"
	"streampulse/internal/observability"
	"streampulse/internal/project"
	"streampulse/internal/validator"
)

type Container struct {
	Logger         *slog.Logger
	DBPool         *pgxpool.Pool
	RedisClient    *redis.Client
	AuthClient     auth.Client
	Validator      *validator.CustomValidator
	ProjectRepo    project.Repository
	ProjectService project.Service
	ProjectHandler *project.Handler
}

func NewContainer(ctx context.Context) (*Container, error) {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://streampulse:streampulse@localhost:5432/streampulse?sslmode=disable"
	}

	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		return nil, err
	}

	authBaseURL := os.Getenv("AUTH_BASE_URL")
	if authBaseURL == "" {
		authBaseURL = "http://localhost:3001"
	}
	authSecret := os.Getenv("AUTH_INTERNAL_SECRET")
	if authSecret == "" {
		authSecret = "test-internal-secret"
	}

	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		redisURL = "redis://localhost:6379/0"
	}
	redisOpts, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, err
	}
	rdb := redis.NewClient(redisOpts)

	logger := observability.NewLogger()
	v := validator.New()
	authClient := auth.NewHTTPClient(authBaseURL, authSecret)
	projectRepo := project.NewSQLCRepository(pool, logger)
	projectService := project.NewProjectService(projectRepo, logger)
	projectHandler := project.NewHandler(projectService, v, logger)

	return &Container{
		Logger:         logger,
		DBPool:         pool,
		RedisClient:    rdb,
		AuthClient:     authClient,
		Validator:      v,
		ProjectRepo:    projectRepo,
		ProjectService: projectService,
		ProjectHandler: projectHandler,
	}, nil
}
