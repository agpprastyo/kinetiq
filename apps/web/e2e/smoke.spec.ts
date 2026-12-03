import { test, expect, type Page } from "@playwright/test";

const API_BASE_URL = process.env.E2E_API_URL || "http://localhost:18080";
const ADMIN_NAME = "E2E Admin";
const ADMIN_EMAIL = "e2e-admin@kinetiq.local";
const ADMIN_PASSWORD = "E2ePassword123!";
const WORKSPACE_NAME = "E2E Workspace";

interface PageDiagnostics {
	consoleErrors: string[];
	pageErrors: string[];
	serverErrors: string[];
}

function attachDiagnostics(page: Page): PageDiagnostics {
	const diag: PageDiagnostics = {
		consoleErrors: [],
		pageErrors: [],
		serverErrors: []
	};

	page.on("console", (msg) => {
		if (msg.type() === "error") {
			diag.consoleErrors.push(msg.text());
		}
	});

	page.on("pageerror", (err) => {
		diag.pageErrors.push(err.message);
	});

	page.on("response", (res) => {
		if (res.status() >= 500) {
			diag.serverErrors.push(`${res.status()} ${res.url()}`);
		}
	});

	return diag;
}

function assertNoDiagnostics(diag: PageDiagnostics, context: string) {
	expect(diag.pageErrors, `Uncaught page errors on ${context}`).toEqual([]);
	expect(diag.serverErrors, `HTTP 5xx responses on ${context}`).toEqual([]);
	expect(diag.consoleErrors, `Console errors on ${context}`).toEqual([]);
}

test.describe.serial("Kinetiq E2E Smoke Suite", () => {
	let projectId: string;
	let emptyProjectId: string;

	test("1. Setup / Login flow redirects to /app", async ({ page }) => {
		const diag = attachDiagnostics(page);

		await page.goto("/setup");
		await page.waitForLoadState("networkidle");

		// If setup is not yet completed, complete the 3-step setup wizard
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

		// If redirected to /login (or already on /login), sign in
		if (page.url().includes("/login")) {
			await page.locator('input[type="email"]').fill(ADMIN_EMAIL);
			await page.locator('input[type="password"]').fill(ADMIN_PASSWORD);
			await page.locator('button[type="submit"]').click();
			await page.waitForURL(/\/app/, { timeout: 20_000 });
		}

		await expect(page).toHaveURL(/\/app/);
		assertNoDiagnostics(diag, "/setup -> /login -> /app");
	});

	test("2. Create project & ingest event via API, verify in UI", async ({ page }) => {
		const diag = attachDiagnostics(page);

		// Ensure authenticated session
		await page.goto("/login");
		if (page.url().includes("/login")) {
			await page.locator('input[type="email"]').fill(ADMIN_EMAIL);
			await page.locator('input[type="password"]').fill(ADMIN_PASSWORD);
			await page.locator('button[type="submit"]').click();
			await page.waitForURL(/\/app/, { timeout: 20_000 });
		}

		// Create project via API request context
		const projectName = `E2E Smoke Project ${Date.now()}`;
		const createRes = await page.request.post(`${API_BASE_URL}/api/v1/projects`, {
			data: {
				name: projectName,
				domain: "e2e.kinetiq.local"
			}
		});
		expect(createRes.ok(), `Create project failed: ${createRes.status()}`).toBeTruthy();
		const created = await createRes.json();
		projectId = created.id ?? created.data?.id ?? created.project?.id;
		expect(projectId, "Project ID should be returned").toBeTruthy();

		const apiKey = created.api_key ?? created.apiKey ?? created.data?.api_key;
		if (apiKey) {
			const ingestRes = await page.request.post(`${API_BASE_URL}/api/v1/ingest`, {
				headers: {
					"x-api-key": apiKey
				},
				data: {
					event: "page_view",
					distinct_id: "e2e-user-1",
					properties: {
						path: "/e2e-landing",
						source: "playwright"
					}
				}
			});
			expect(ingestRes.status()).toBeLessThan(500);
		}

		// Navigate to project dashboard and verify it renders
		await page.goto(`/app/projects/${projectId}`);
		await page.waitForLoadState("networkidle");
		await expect(page.locator("body")).toContainText(projectName);

		assertNoDiagnostics(diag, `/app/projects/${projectId}`);
	});

	test("3. Render dashboard sub-routes and settings without errors", async ({ page }) => {
		const diag = attachDiagnostics(page);

		await page.goto("/login");
		if (page.url().includes("/login")) {
			await page.locator('input[type="email"]').fill(ADMIN_EMAIL);
			await page.locator('input[type="password"]').fill(ADMIN_PASSWORD);
			await page.locator('button[type="submit"]').click();
			await page.waitForURL(/\/app/, { timeout: 20_000 });
		}

		const routes = [
			`/app/projects/${projectId}`,
			`/app/projects/${projectId}/live`,
			`/app/projects/${projectId}/funnels`,
			`/app/projects/${projectId}/retention`,
			"/app/settings"
		];

		for (const route of routes) {
			await page.goto(route);
			await page.waitForLoadState("networkidle");
			await expect(page.locator("body")).not.toBeEmpty();
		}

		assertNoDiagnostics(diag, "dashboard routes & settings");
	});

	test("4. Empty state check: new project without events does not crash", async ({ page }) => {
		const diag = attachDiagnostics(page);

		await page.goto("/login");
		if (page.url().includes("/login")) {
			await page.locator('input[type="email"]').fill(ADMIN_EMAIL);
			await page.locator('input[type="password"]').fill(ADMIN_PASSWORD);
			await page.locator('button[type="submit"]').click();
			await page.waitForURL(/\/app/, { timeout: 20_000 });
		}

		const emptyProjectName = `E2E Empty Project ${Date.now()}`;
		const createRes = await page.request.post(`${API_BASE_URL}/api/v1/projects`, {
			data: {
				name: emptyProjectName,
				domain: "empty.kinetiq.local"
			}
		});
		expect(createRes.ok()).toBeTruthy();
		const created = await createRes.json();
		emptyProjectId = created.id ?? created.data?.id ?? created.project?.id;
		expect(emptyProjectId).toBeTruthy();

		await page.goto(`/app/projects/${emptyProjectId}`);
		await page.waitForLoadState("networkidle");
		await expect(page.locator("body")).toContainText(emptyProjectName);

		assertNoDiagnostics(diag, `/app/projects/${emptyProjectId} (empty state)`);
	});
});
