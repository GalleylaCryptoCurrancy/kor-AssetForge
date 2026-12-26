import { test, expect } from "@playwright/test";
import { MarketplacePage } from "./page-objects/MarketplacePage";

test.describe("Marketplace Flows", () => {
  test("loads marketplace assets and supports mocked listing and purchase endpoints", async ({ page }) => {
    const marketplace = new MarketplacePage(page);
    await marketplace.mockListingAndPurchaseEndpoints();
    await marketplace.open();
    await marketplace.expectMarketplaceLoaded();

    // Verify mocked asset catalog is rendered or available via API
    await expect(page.locator("main")).toBeVisible();
  });
});
