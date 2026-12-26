import { expect } from "@playwright/test";
import { BasePage } from "./BasePage";

export class TransferPage extends BasePage {
  async openTransactions(): Promise<void> {
    await this.setupMocks();
    await this.page.route("**/api/v1/marketplace/transfer", async (route) => {
      await route.fulfill({
        status: 200,
        contentType: "application/json",
        body: JSON.stringify({
          status: "confirmed",
          tx_hash: "mock-transfer-tx-hash",
        }),
      });
    });
    await this.page.route("**/api/v1/transactions**", async (route) => {
      await route.fulfill({
        status: 200,
        contentType: "application/json",
        body: JSON.stringify({
          transactions: [
            {
              id: 1,
              asset_id: 1,
              from_address: "GAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAWHF",
              to_address: "GBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBD",
              amount: 25,
              status: "confirmed",
              tx_hash: "mock-transfer-tx-hash",
            },
          ],
          total: 1,
        }),
      });
    });
    await this.goto("/transactions");
  }

  async expectTransactionsVisible(): Promise<void> {
    await expect(this.page.locator("main")).toBeVisible();
  }
}
