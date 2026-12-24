package live

import (
	"bufio"
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/valyala/fasthttp"

	"kinetiq/internal/memstore"
	"kinetiq/internal/project"
	"kinetiq/internal/response"
)

type Handler struct {
	rdb            *redis.Client
	broker         *memstore.Broker
	projectService project.Service
	logger         *slog.Logger
	shutdown       <-chan struct{}
}

// SetShutdown makes open SSE streams close when done is closed (server shutdown).
func (h *Handler) SetShutdown(done <-chan struct{}) { h.shutdown = done }

// SetBroker configures the in-memory pub/sub broker used when Redis is disabled.
func (h *Handler) SetBroker(b *memstore.Broker) { h.broker = b }

func NewHandler(rdb *redis.Client, projectService project.Service, logger *slog.Logger) *Handler {
	return &Handler{
		rdb:            rdb,
		projectService: projectService,
		logger:         logger,
	}
}

func writeSSELoop(userCtx context.Context, w *bufio.Writer, ch <-chan string, shutdown <-chan struct{}, limit int) {
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	sent := 0
	for {
		select {
		case <-userCtx.Done():
			return
		case <-shutdown:
			return
		case payload, ok := <-ch:
			if !ok {
				return
			}
			if _, err := fmt.Fprintf(w, "data: %s\n\n", payload); err != nil {
				return
			}
			if err := w.Flush(); err != nil {
				return
			}
			sent++
			if limit > 0 && sent >= limit {
				return
			}
		case <-ticker.C:
			// Heartbeat comment to keep connection alive
			if _, err := fmt.Fprintf(w, ": ping\n\n"); err != nil {
				return
			}
			if err := w.Flush(); err != nil {
				return
			}
		}
	}
}

func (h *Handler) StreamLiveEvents(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(string)
	if !ok || userID == "" {
		return response.Error(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "Unauthorized")
	}
	pid, err := uuid.Parse(c.Params("projectID"))
	if err != nil {
		return response.Error(c, fiber.StatusNotFound, "NOT_FOUND", "Project not found")
	}
	if proj, err := h.projectService.Get(c.UserContext(), userID, pid); err != nil || proj == nil {
		return response.Error(c, fiber.StatusNotFound, "NOT_FOUND", "Project not found")
	}
	projectID := pid.String()

	c.Set("Content-Type", "text/event-stream")
	c.Set("Cache-Control", "no-cache")
	c.Set("Connection", "keep-alive")
	c.Set("Transfer-Encoding", "chunked")

	once := c.QueryBool("once", false)
	limit := c.QueryInt("limit", 0)

	userCtx := c.UserContext()
	c.Context().SetBodyStreamWriter(fasthttp.StreamWriter(func(w *bufio.Writer) {
		ctx, cancel := context.WithCancel(userCtx)
		defer cancel()

		topic := fmt.Sprintf("events:pubsub:%s", projectID)
		var ch <-chan string
		switch {
		case h.rdb != nil:
			pubsub := h.rdb.Subscribe(ctx, topic)
			defer pubsub.Close()
			redisCh := pubsub.Channel()
			strCh := make(chan string, 64)
			go func() {
				defer close(strCh)
				for msg := range redisCh {
					select {
					case strCh <- msg.Payload:
					case <-ctx.Done():
						return
					}
				}
			}()
			ch = strCh
		case h.broker != nil:
			ch = h.broker.Subscribe(ctx, topic)
		default:
			ch = make(chan string)
		}

		// Initial connection acknowledgment comment
		if _, err := fmt.Fprintf(w, ": connected\n\n"); err != nil {
			return
		}
		if err := w.Flush(); err != nil {
			return
		}

		if once {
			return
		}

		writeSSELoop(userCtx, w, ch, h.shutdown, limit)
	}))

	return nil
}
