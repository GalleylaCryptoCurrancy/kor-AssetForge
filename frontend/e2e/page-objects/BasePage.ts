import { Page } from "@playwright/test";
import { waitForHydration } from "../helpers";
import { mockBackendApi } from "../fixtures/api-mock";

export const TEST_WALLET_PUBLIC_KEY =
  "GAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAWHF";

export class BasePage {
  constructor(protected readonly page: Page) {}

  async goto(path: string): Promise<void> {
    await this.page.goto(path);
    await waitForHydration(this.page);
  }

  /**
   * Injects a deterministic Freighter-compatible Stellar wallet mock into the browser context
   * and sets localStorage wallet session state before navigation.
   */
  async mockStellarWallet(publicKey: string = TEST_WALLET_PUBLIC_KEY): Promise<void> {
    await this.page.addInitScript((pk) => {
      window.localStorage.setItem("kor_wallet_provider", "freighter");
      window.localStorage.setItem("kor_wallet_public_key", pk);
      (window as unknown as Record<string, unknown>).freighterApi = {
        isConnected: async () => ({ isConnected: true }),
        getAddress: async () => ({ address: pk }),
        getNetwork: async () => ({ network: "TESTNET", networkPassphrase: "Test SDF Network ; September 2015" }),
        signTransaction: async (xdr: string) => ({ signedTxXdr: xdr }),
      };
    }, publicKey);
  }

  async setupMocks(): Promise<void> {
    await this.mockStellarWallet();
    await mockBackendApi(this.page);
  }
}
