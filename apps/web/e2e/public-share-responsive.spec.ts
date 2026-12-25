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

test.describe("PNTC Public Share & Responsive Layout", () => {
	test("PNTC-E2E-P16 & PNTC-E2E-P19: public /share/[slug] renders without auth", async ({
		browser
	}) => {
		const authState = "/tmp/kinetiq-e2e-auth.json";
		const authedCtx = existsSync(authState)
			? await browser.newContext({ storageState: authState })
			: await browser.newContext();
		const page = await authedCtx.newPage();
		if (!existsSync(authState)) {
			await signIn(page);
		}

		const createRes = await page.request.post(`${API_BASE_URL}/api/v1/projects`, {
			data: { name: `Share Project ${Date.now()}`, domain: "share.kinetiq.local" }
		});
		expect(
			createRes.ok(),
			`POST /api/v1/projects failed (${createRes.status()}): ${await createRes.text()}`
		).toBeTruthy();
		const created = await createRes.json();
		const projectId = created.id ?? created.data?.id ?? created.project?.id;

		const shareRes = await page.request.post(`${API_BASE_URL}/api/v1/projects/${projectId}/shares`, {
			data: { title: "E2E Public Share" }
		});
		expect(
			shareRes.ok(),
			`POST /api/v1/projects/${projectId}/shares failed (${shareRes.status()}): ${await shareRes.text()}`
		).toBeTruthy();
		const shareData = await shareRes.json();
		const slug = shareData.slug ?? shareData.data?.slug;
		expect(slug).toBeTruthy();

		// Open in fresh incognito context (no auth cookie)
		const incognito = await browser.newContext();
		const anonPage = await incognito.newPage();
		await anonPage.goto(`/share/${slug}`);
		await anonPage.waitForLoadState("networkidle");
		expect(anonPage.url()).toContain(`/share/${slug}`);
		await expect(anonPage.locator("body")).toBeVisible();
		await incognito.close();
		await authedCtx.close();
	});

	test("PNTC-E2E-N08: nonexistent /share/nonexistent-slug-999 handled cleanly", async ({
		page
	}) => {
		await page.goto("/share/nonexistent-slug-999");
		await page.waitForLoadState("networkidle");
		await expect(page.locator("body")).toBeVisible();
	});

	for (const width of [390, 768, 1440]) {
		test(`PNTC-E2E-P21/P22/P23: no horizontal overflow at ${width}px`, async ({ page }) => {
			await page.setViewportSize({ width, height: 844 });
			await page.goto("/login");
			await page.waitForLoadState("networkidle");
			const overflow = await page.evaluate(
				() => document.documentElement.scrollWidth > window.innerWidth
			);
			expect(overflow, `Horizontal overflow detected at ${width}px`).toBe(false);
		});
	}
});
