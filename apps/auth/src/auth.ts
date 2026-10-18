import { betterAuth } from "better-auth";
import { organization, twoFactor, admin } from "better-auth/plugins";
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

export interface OutboxEmailItem {
  id: string;
  type: "reset_password" | "verify_email" | "invitation";
  to: string;
  subject: string;
  url: string;
  createdAt: string;
}

export const devEmailOutbox: OutboxEmailItem[] = [];

export function pushDevEmail(item: Omit<OutboxEmailItem, "id" | "createdAt">) {
  const entry: OutboxEmailItem = {
    ...item,
    id: crypto.randomUUID(),
    createdAt: new Date().toISOString(),
  };
  devEmailOutbox.unshift(entry);
  if (devEmailOutbox.length > 50) {
    devEmailOutbox.pop();
  }
  console.log(`[Tilik Auth Mailer] (${item.type}) -> ${item.to}: ${item.url}`);
  return entry;
}

const webOrigin = process.env.PUBLIC_APP_URL || process.env.WEB_ORIGIN || "http://localhost:5173";

export const auth = betterAuth({
  appName: "Tilik Analytics",
  database: drizzleAdapter(db, {
    provider: "pg",
    schema,
  }),
  emailAndPassword: {
    enabled: true,
    async sendResetPassword({ user, url }) {
      const targetUrl = url.startsWith("http") ? url : `${webOrigin}/reset-password?url=${encodeURIComponent(url)}`;
      pushDevEmail({
        type: "reset_password",
        to: user.email,
        subject: "Reset your Tilik password",
        url: targetUrl,
      });
    },
  },
  emailVerification: {
    sendOnSignUp: false,
    async sendVerificationEmail({ user, url }) {
      pushDevEmail({
        type: "verify_email",
        to: user.email,
        subject: "Verify your Tilik email address",
        url,
      });
    },
  },
  socialProviders: {
    google: {
      clientId: process.env.GOOGLE_CLIENT_ID || "tilik-google-client-id-placeholder",
      clientSecret: process.env.GOOGLE_CLIENT_SECRET || "tilik-google-client-secret-placeholder",
    },
    github: {
      clientId: process.env.GITHUB_CLIENT_ID || "tilik-github-client-id-placeholder",
      clientSecret: process.env.GITHUB_CLIENT_SECRET || "tilik-github-client-secret-placeholder",
    },
  },
  plugins: [
    organization({
      allowUserToCreateOrganization: true,
      async sendInvitationEmail(data) {
        const inviteUrl = `${webOrigin}/app/settings?invite=${data.id}`;
        pushDevEmail({
          type: "invitation",
          to: data.email,
          subject: `Invitation to join ${data.organization.name} on Tilik`,
          url: inviteUrl,
        });
      },
    }),
    twoFactor({
      issuer: "Tilik Analytics",
    }),
    admin({
      defaultRole: "owner",
    }),
  ],
  secret: process.env.BETTER_AUTH_SECRET || "test-secret-at-least-32-characters-long",
  baseURL: process.env.AUTH_BASE_URL || "http://localhost:3001",
  trustedOrigins: [
    webOrigin,
    "http://localhost:5173",
    "http://127.0.0.1:5173",
    "http://localhost:3001",
    "http://localhost:8080",
  ],
});
