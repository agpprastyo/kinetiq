package app

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"streampulse/internal/auth"
	"streampulse/internal/config"
	"streampulse/internal/observability"
	"streampulse/internal/project"
	"streampulse/internal/validator"
)

type Container struct {
	Config         *config.Config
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
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}

	logger := observability.NewLogger()
	cfg.LogSafeConfig(logger)

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}

	redisOpts, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		return nil, err
	}
	rdb := redis.NewClient(redisOpts)

	v := validator.New()
	authClient := auth.NewHTTPClient(cfg.AuthBaseURL, cfg.AuthInternalSecret)
	projectRepo := project.NewSQLCRepository(pool, logger)
	projectService := project.NewProjectService(projectRepo, logger)
	projectHandler := project.NewHandler(projectService, v, logger)

	return &Container{
		Config:         cfg,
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
