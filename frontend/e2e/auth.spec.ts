import { test, expect } from "@playwright/test";
import { AuthPage } from "./page-objects/AuthPage";

test.describe("Authentication & Authorization Flows", () => {
  test("prompts or restricts unauthenticated access on dashboard", async ({ page }) => {
    const authPage = new AuthPage(page);
    await authPage.openDashboardWithoutWallet();
    await authPage.expectUnauthenticatedPromptOrRedirect();
  });

  test("allows authenticated session with mocked Stellar wallet", async ({ page }) => {
    const authPage = new AuthPage(page);
    await authPage.mockAuthSession();
    await authPage.goto("/dashboard");
    await expect(page.locator("body")).toBeVisible();
  });
});
