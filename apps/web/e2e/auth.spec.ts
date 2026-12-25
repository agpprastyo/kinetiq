import { test, expect, type Page } from "@playwright/test";

const ADMIN_NAME = "E2E Admin";
const ADMIN_EMAIL = "e2e-admin@kinetiq.local";
const ADMIN_PASSWORD = "E2ePassword123!";
const WORKSPACE_NAME = "E2E Workspace";

async function ensureSignedIn(page: Page) {
	await page.goto("/login");
	await page.waitForLoadState("networkidle");

	if (page.url().includes("/setup")) {
		const welcome = page.getByTestId("setup-welcome");
		if (await welcome.isVisible().catch(() => false)) {
			await welcome.getByRole("button").click();
		}

		const adminForm = page.getByTestId("setup-admin");
		await expect(adminForm).toBeVisible();
		await adminForm.locator("#name").fill(ADMIN_NAME);
		await adminForm.locator("#email").fill(ADMIN_EMAIL);
		await adminForm.locator("#password").fill(ADMIN_PASSWORD);
		await adminForm.getByRole("button", { name: /next/i }).click();

		const configForm = page.getByTestId("setup-config");
		await expect(configForm).toBeVisible();
		await configForm.locator("#workspaceName").fill(WORKSPACE_NAME);
		await configForm.getByRole("button", { name: /create instance/i }).click();

		await page.waitForURL(/\/(app|login)/, { timeout: 20_000 });
	}

	if (page.url().includes("/login")) {
		await page.locator('input[type="email"]').fill(ADMIN_EMAIL);
		await page.locator('input[type="password"]').fill(ADMIN_PASSWORD);
		await page.locator('button[type="submit"]').click();
		await page.waitForURL(/\/app/, { timeout: 20_000 });
	}
}

test.describe("PNTC Auth & Session Flows", () => {
	test("PNTC-E2E-N01: unauthenticated /app redirects to /login", async ({ page }) => {
		await page.goto("/app");
		await page.waitForURL(/\/(login|setup)/, { timeout: 15_000 });
		expect(page.url()).toMatch(/\/(login|setup)/);
	});

	test("PNTC-E2E-N02: /login with wrong password stays on /login", async ({ page }) => {
		await ensureSignedIn(page);
		await page.context().clearCookies();

		await page.goto("/login");
		await page.locator('input[type="email"]').fill(ADMIN_EMAIL);
		await page.locator('input[type="password"]').fill("WrongPassword999!");
		await page.locator('button[type="submit"]').click();

		await page.waitForTimeout(1000);
		expect(page.url()).toContain("/login");
	});

	test("PNTC-E2E-P01 & PNTC-E2E-P02: setup/login redirects to /app", async ({ page }) => {
		await ensureSignedIn(page);
		await expect(page).toHaveURL(/\/app/);
	});

	test("PNTC-E2E-N03: /setup after initialization renders without crash", async ({ page }) => {
		await ensureSignedIn(page);
		await page.goto("/setup");
		await page.waitForLoadState("networkidle");
		await expect(page.locator("body")).toBeVisible();
	});
});
