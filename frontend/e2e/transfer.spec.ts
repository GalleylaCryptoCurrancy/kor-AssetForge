import { test, expect } from "@playwright/test";
import { TransferPage } from "./page-objects/TransferPage";

test.describe("Asset Transfer Flow", () => {
  test("renders transactions view with deterministic transfer mocks", async ({ page }) => {
    const transferPage = new TransferPage(page);
    await transferPage.openTransactions();
    await transferPage.expectTransactionsVisible();
    await expect(page).toHaveURL(/transactions/);
  });
});
