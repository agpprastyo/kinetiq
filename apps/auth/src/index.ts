import { Hono } from "hono";
import { cors } from "hono/cors";
import { swaggerUI } from "@hono/swagger-ui";
import { auth } from "./auth";

const app = new Hono();

const trustedOrigins = [
  process.env.PUBLIC_APP_URL || "http://localhost:5173",
  process.env.WEB_ORIGIN || "http://localhost:5173",
  "http://localhost:3001",
  "http://localhost:8080",
];

app.use("*", async (c, next) => {
  const reqId = c.req.header("x-request-id") || crypto.randomUUID();
  const traceParent = c.req.header("traceparent") || `00-${crypto.randomUUID().replace(/-/g, "")}-0000000000000000-01`;
  c.header("X-Request-ID", reqId);
  c.header("traceparent", traceParent);
  await next();
});

app.use(
  "*",
  cors({
    origin: (origin) => {
      if (!origin || trustedOrigins.includes(origin)) {
        return origin || "*";
      }
      return null;
    },
    credentials: true,
  })
);

// OpenAPI JSON definition
app.get("/swagger.json", (c) => {
  return c.json({
    openapi: "3.0.0",
    info: {
      title: "StreamPulse Auth API",
      version: "1.0.0",
      description: "Authentication and session introspection service",
    },
    paths: {
      "/health": {
        get: {
          summary: "Health Check",
          responses: {
            "200": {
              description: "Service is healthy",
            },
          },
        },
      },
      "/internal/session/introspect": {
        post: {
          summary: "Private session introspection for Go backend",
          parameters: [
            {
              name: "X-Internal-Auth",
              in: "header",
              required: true,
              schema: { type: "string" },
            },
          ],
          requestBody: {
            required: true,
            content: {
              "application/json": {
                schema: {
                  type: "object",
                  properties: {
                    cookie: { type: "string" },
                  },
                },
              },
            },
          },
          responses: {
            "200": {
              description: "Session introspection result",
            },
            "401": {
              description: "Invalid internal auth secret",
            },
          },
        },
      },
      "/api/auth/sign-up/email": {
        post: {
          summary: "Sign up with email and password",
          requestBody: {
            content: {
              "application/json": {
                schema: {
                  type: "object",
                  required: ["email", "password", "name"],
                  properties: {
                    email: { type: "string", format: "email" },
                    password: { type: "string" },
                    name: { type: "string" },
                  },
                },
              },
            },
          },
          responses: {
            "200": { description: "User registered and session created" },
          },
        },
      },
      "/api/auth/sign-in/email": {
        post: {
          summary: "Sign in with email and password",
          requestBody: {
            content: {
              "application/json": {
                schema: {
                  type: "object",
                  required: ["email", "password"],
                  properties: {
                    email: { type: "string", format: "email" },
                    password: { type: "string" },
                  },
                },
              },
            },
          },
          responses: {
            "200": { description: "User authenticated and session cookie returned" },
          },
        },
      },
      "/api/auth/sign-out": {
        post: {
          summary: "Sign out current session",
          responses: {
            "200": { description: "Session destroyed" },
          },
        },
      },
    },
  });
});

// Swagger UI mounted at /docs
app.get("/docs", swaggerUI({ url: "/swagger.json" }));

// Health & Readiness checks
app.get("/health", (c) => c.json({ status: "ok" }));
app.get("/healthz", (c) => c.json({ status: "alive" }));
app.get("/readyz", async (c) => {
  try {
    const { pool } = await import("./auth");
    await pool.query("SELECT 1");
    return c.json({ status: "ready", database: "connected" });
  } catch (err: any) {
    return c.json({ status: "unavailable", error: err.message }, 503);
  }
});

// Better Auth handler mounted at /api/auth/*
app.on(["POST", "GET"], "/api/auth/**", (c) => {
  return auth.handler(c.req.raw);
});

// Private session introspection for Go Fiber API
// Contract defined in docs/03-authentication-and-authorization.md
app.post("/internal/session/introspect", async (c) => {
  const secretHeader = c.req.header("X-Internal-Auth");
  const expectedSecret =
    process.env.AUTH_INTERNAL_SECRET || "test-internal-secret";

  if (!secretHeader || secretHeader !== expectedSecret) {
    return c.json({ error: "Unauthorized" }, 401);
  }

  let body: { cookie?: string };
  try {
    body = await c.req.json();
  } catch {
    return c.json({ error: "Invalid JSON body" }, 400);
  }

  const rawCookie = body?.cookie;
  if (!rawCookie || typeof rawCookie !== "string") {
    return c.json({ authenticated: false });
  }

  try {
    const headers = new Headers();
    headers.set("cookie", rawCookie);

    const session = await auth.api.getSession({
      headers,
    });

    if (!session || !session.user || !session.session) {
      return c.json({ authenticated: false });
    }

    return c.json({
      authenticated: true,
      user: {
        id: session.user.id,
      },
      session: {
        expiresAt: session.session.expiresAt,
      },
    });
  } catch {
    return c.json({ authenticated: false });
  }
});

export default app;
