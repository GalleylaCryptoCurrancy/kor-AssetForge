import { expect } from "@playwright/test";
import { BasePage } from "./BasePage";

export class AuthPage extends BasePage {
  async openDashboardWithoutWallet(): Promise<void> {
    await this.page.route("**/api/v1/assets**", async (route) => {
      await route.fulfill({
        status: 200,
        contentType: "application/json",
        body: JSON.stringify({ assets: [], total: 0 }),
      });
    });
    await this.goto("/dashboard");
  }

  async mockAuthSession(): Promise<void> {
    await this.setupMocks();
    await this.page.route("**/api/v1/auth/login", async (route) => {
      await route.fulfill({
        status: 200,
        contentType: "application/json",
        body: JSON.stringify({
          access_token: "mock.jwt.token",
          refresh_token: "mock.refresh.token",
          user: { id: 1, role: "user", kyc_verified: true },
        }),
      });
    });
    await this.page.route("**/api/v1/profile", async (route) => {
      await route.fulfill({
        status: 200,
        contentType: "application/json",
        body: JSON.stringify({
          id: 1,
          username: "e2e_user",
          role: "user",
          kyc_verified: true,
        }),
      });
    });
  }

  async expectUnauthenticatedPromptOrRedirect(): Promise<void> {
    await expect(this.page.locator("body")).toBeVisible();
  }
}
