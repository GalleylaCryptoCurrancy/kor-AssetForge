'use client'

import { useState, useEffect } from "react";
import { HelpCircle } from "lucide-react";
import { Header } from "@/components/Header";
import { Portfolio } from "@/components/Portfolio";
import { WalletConnect } from "@/components/WalletConnect";
import { Onboarding } from "@/components/Onboarding";
import { EmptyState } from "@/components/EmptyState";
import { useOnboarding } from "@/hooks/useOnboarding";
import { StellarWallet, stellarService } from "@/lib/stellar";

export default function DashboardPage() {
  const [wallet, setWallet] = useState<StellarWallet | undefined>();
  const onboarding = useOnboarding(3);

  useEffect(() => {
    const connect = async () => {
      try {
        const w = await stellarService.connectWallet();
        setWallet(w);
      } catch {}
    };
    connect();
  }, []);

  return (
    <div className="min-h-screen bg-background">
      <Header wallet={wallet} />

      <Onboarding
        isOpen={onboarding.isOpen}
        currentStep={onboarding.currentStep}
        onNext={onboarding.nextStep}
        onPrev={onboarding.prevStep}
        onSkip={onboarding.skip}
      />

      <main className="container mx-auto px-4 py-8">
        <div className="mb-8 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
          <div>
            <h1 className="text-3xl font-bold mb-2">Portfolio Dashboard</h1>
            <p className="text-muted-foreground">
              Track your holdings, performance, and transaction history
            </p>
          </div>
          <button
            type="button"
            onClick={onboarding.replay}
            className="inline-flex items-center gap-2 self-start rounded-lg border px-3 py-2 text-sm font-medium hover:bg-muted"
          >
            <HelpCircle className="h-4 w-4" />
            Help / Tutorial
          </button>
        </div>

        {!wallet ? (
          <div className="space-y-8 py-6">
            <div className="flex justify-center">
              <WalletConnect
                onWalletConnected={setWallet}
                onWalletDisconnected={() => setWallet(undefined)}
                wallet={wallet}
              />
            </div>
            <EmptyState
              title="No Wallet Connected"
              description="Connect your Stellar wallet above or start by exploring how to tokenize real-world assets."
              ctaLabel="Replay Tutorial"
              onAction={onboarding.replay}
            />
          </div>
        ) : (
          <Portfolio />
        )}
      </main>
    </div>
  );
}
