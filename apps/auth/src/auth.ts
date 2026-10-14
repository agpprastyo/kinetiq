import { betterAuth } from "better-auth";
import { drizzleAdapter } from "@better-auth/drizzle-adapter";
import { drizzle } from "drizzle-orm/node-postgres";
import pg from "pg";
import * as schema from "./db/schema";

const connectionString =
  process.env.DATABASE_URL ||
  "postgres://streampulse:streampulse@localhost:5432/streampulse?sslmode=disable";

export const pool = new pg.Pool({
  connectionString,
});

export const db = drizzle(pool, { schema });

export const auth = betterAuth({
  database: drizzleAdapter(db, {
    provider: "pg",
    schema,
  }),
  emailAndPassword: {
    enabled: true,
  },
  secret: process.env.BETTER_AUTH_SECRET || "test-secret-at-least-32-characters-long",
  baseURL: process.env.AUTH_BASE_URL || "http://localhost:3001",
  trustedOrigins: [
    process.env.PUBLIC_APP_URL || "http://localhost:5173",
    process.env.WEB_ORIGIN || "http://localhost:5173",
    "http://localhost:3001",
    "http://localhost:8080",
  ],
});
