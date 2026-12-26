import { test, expect } from "@playwright/test";
import { AssetCreationPage } from "./page-objects/AssetCreationPage";

test.describe("Asset Creation Flow", () => {
  test("displays asset tokenization page and handles form interaction", async ({ page }) => {
    const assetPage = new AssetCreationPage(page);
    await assetPage.open();
    await assetPage.expectHeadingVisible();

    await assetPage.fillAssetFormIfVisible({
      name: "Manhattan Commercial Tower",
      symbol: "MCT",
      totalSupply: "10000",
    });

    await expect(page).toHaveURL(/create-asset/);
  });
});
