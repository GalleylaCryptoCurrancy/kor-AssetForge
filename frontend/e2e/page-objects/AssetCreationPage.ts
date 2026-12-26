import { expect } from "@playwright/test";
import { BasePage } from "./BasePage";

export class AssetCreationPage extends BasePage {
  async open(): Promise<void> {
    await this.setupMocks();
    await this.goto("/create-asset");
  }

  async expectHeadingVisible(): Promise<void> {
    await expect(
      this.page.getByRole("heading", { name: /asset tokenization/i })
    ).toBeVisible();
  }

  async fillAssetFormIfVisible(details: {
    name: string;
    symbol: string;
    totalSupply: string;
  }): Promise<void> {
    const nameInput = this.page.getByLabel(/asset name|name/i).first();
    if (await nameInput.count()) {
      await nameInput.fill(details.name);
    }

    const symbolInput = this.page.getByLabel(/symbol/i).first();
    if (await symbolInput.count()) {
      await symbolInput.fill(details.symbol);
    }

    const supplyInput = this.page.getByLabel(/supply/i).first();
    if (await supplyInput.count()) {
      await supplyInput.fill(details.totalSupply);
    }
  }
}
