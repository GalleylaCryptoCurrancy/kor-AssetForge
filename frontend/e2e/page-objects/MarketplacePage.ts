import { expect } from "@playwright/test";
import { BasePage } from "./BasePage";

export class MarketplacePage extends BasePage {
  async open(): Promise<void> {
    await this.setupMocks();
    await this.goto("/");
  }

  async expectMarketplaceLoaded(): Promise<void> {
    await expect(this.page.getByRole("heading", { name: /kor-AssetForge/i })).toBeVisible();
    await expect(this.page.locator("header")).toBeVisible();
  }

  async mockListingAndPurchaseEndpoints(): Promise<void> {
    await this.page.route("**/api/v1/marketplace/list", async (route) => {
      await route.fulfill({
        status: 201,
        contentType: "application/json",
        body: JSON.stringify({
          id: 101,
          asset_id: 1,
          amount: 50,
          price_per_unit: 100,
          active: true,
        }),
      });
    });

    await this.page.route("**/api/v1/marketplace/buy**", async (route) => {
      await route.fulfill({
        status: 200,
        contentType: "application/json",
        body: JSON.stringify({
          status: "completed",
          tx_hash: "mock-buy-tx-hash",
        }),
      });
    });
  }
}
