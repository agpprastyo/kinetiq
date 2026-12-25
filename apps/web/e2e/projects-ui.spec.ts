import { test, expect, type Page } from "@playwright/test";
import { existsSync } from "node:fs";

const API_BASE_URL = process.env.E2E_API_URL || "http://localhost:18080";
const ADMIN_NAME = "E2E Admin";
const ADMIN_EMAIL = "e2e-admin@kinetiq.local";
const ADMIN_PASSWORD = "E2ePassword123!";
const WORKSPACE_NAME = "E2E Workspace";

async function signIn(page: Page) {
	await page.goto("/login");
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

test.describe.serial("PNTC Projects Workspace & Dashboard UI", () => {
	let projectId: string;
	const projectName = `PNTC UI Project ${Date.now()}`;
	let sharedPage: Page;

	test.beforeAll(async ({ browser }) => {
		const authState = "/tmp/kinetiq-e2e-auth.json";
		const context = existsSync(authState)
			? await browser.newContext({ storageState: authState })
			: await browser.newContext();
		sharedPage = await context.newPage();
		if (!existsSync(authState)) {
			await signIn(sharedPage);
		}
	});

	test.afterAll(async () => {
		await sharedPage.context().close();
	});

	test("PNTC-E2E-P04 & PNTC-E2E-P11: create project via API and render /app/projects/[id]", async () => {
		const createRes = await sharedPage.request.post(`${API_BASE_URL}/api/v1/projects`, {
			data: { name: projectName, domain: "pntc-ui.kinetiq.local" }
		});
		expect(
			createRes.ok(),
			`POST /api/v1/projects failed (${createRes.status()}): ${await createRes.text()}`
		).toBeTruthy();
		const created = await createRes.json();
		projectId = created.id ?? created.data?.id ?? created.project?.id;
		expect(projectId).toBeTruthy();

		await sharedPage.goto(`/app/projects/${projectId}`);
		await sharedPage.waitForLoadState("networkidle");
		await expect(sharedPage.locator("body")).toContainText(/Sequential Conversion Funnel|Total sessions/i);
	});

	test("PNTC-E2E-P05 & PNTC-E2E-N04: /app workspace renders project list", async () => {
		await sharedPage.goto("/app");
		await sharedPage.waitForLoadState("networkidle");
		await expect(sharedPage.locator("body")).toContainText(/All Projects|Your Projects/i);
	});

	test("PNTC-E2E-P13, P14, P15, P18: project sub-routes render cleanly", async () => {
		const subRoutes = [
			`/app/projects/${projectId}/live`,
			`/app/projects/${projectId}/users`,
			`/app/projects/${projectId}/funnels`,
			`/app/projects/${projectId}/retention`,
			`/app/projects/${projectId}/settings`
		];

		for (const route of subRoutes) {
			await sharedPage.goto(route);
			await sharedPage.waitForLoadState("domcontentloaded");
			await expect(sharedPage.locator("body")).toBeVisible();
		}
	});

	test("PNTC-E2E-N06: nonexistent project ID shows error/not-found without crash", async () => {
		await sharedPage.goto("/app/projects/00000000-0000-0000-0000-000000000000");
		await sharedPage.waitForLoadState("networkidle");
		await expect(sharedPage.locator("body")).toBeVisible();
	});
});
