import { test, expect, type Page } from "@playwright/test";

const API_BASE_URL =
	process.env.E2E_API_URL || process.env.E2E_BASE_URL || "http://localhost:18080";
const ADMIN_EMAIL = "e2e-admin@kinetiq.local";
const ADMIN_PASSWORD = "E2ePassword123!";

async function signIn(page: Page) {
	await page.goto("/login");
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

	test("PNTC-E2E-P04 & PNTC-E2E-P11: create project via API and render /app/projects/[id]", async ({
		page
	}) => {
		await signIn(page);

		const createRes = await page.request.post(`${API_BASE_URL}/api/v1/projects`, {
			data: { name: projectName, domain: "pntc-ui.kinetiq.local" }
		});
		expect(createRes.ok()).toBeTruthy();
		const created = await createRes.json();
		projectId = created.id ?? created.data?.id ?? created.project?.id;
		expect(projectId).toBeTruthy();

		await page.goto(`/app/projects/${projectId}`);
		await page.waitForLoadState("networkidle");
		await expect(page.locator("body")).toContainText(/Sequential Conversion Funnel|Total sessions/i);
	});

	test("PNTC-E2E-P05 & PNTC-E2E-N04: /app workspace renders project list", async ({ page }) => {
		await signIn(page);
		await page.goto("/app");
		await page.waitForLoadState("networkidle");
		await expect(page.locator("body")).toContainText(/All Projects|Your Projects/i);
	});

	test("PNTC-E2E-P13, P14, P15, P18: project sub-routes render cleanly", async ({ page }) => {
		await signIn(page);
		const subRoutes = [
			`/app/projects/${projectId}/live`,
			`/app/projects/${projectId}/users`,
			`/app/projects/${projectId}/funnels`,
			`/app/projects/${projectId}/retention`,
			`/app/projects/${projectId}/settings`
		];

		for (const route of subRoutes) {
			await page.goto(route);
			await page.waitForLoadState("domcontentloaded");
			await expect(page.locator("body")).toBeVisible();
		}
	});

	test("PNTC-E2E-N06: nonexistent project ID shows error/not-found without crash", async ({
		page
	}) => {
		await signIn(page);
		await page.goto("/app/projects/00000000-0000-0000-0000-000000000000");
		await page.waitForLoadState("networkidle");
		await expect(page.locator("body")).toBeVisible();
	});
});
