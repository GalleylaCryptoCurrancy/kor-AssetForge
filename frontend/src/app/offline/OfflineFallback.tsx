"use client";

import Link from "next/link";

export function OfflineFallback() {
  return (
    <main className="mx-auto flex min-h-[60vh] max-w-xl flex-col items-center justify-center gap-4 px-6 py-16 text-center">
      <div className="rounded-full border border-border bg-muted px-3 py-1 text-xs font-medium text-muted-foreground">
        Offline
      </div>
      <h1 className="text-3xl font-bold tracking-tight">You&apos;re offline</h1>
      <p className="text-muted-foreground">
        kor-AssetForge can still show pages you opened recently. Live prices, trading, and wallet
        actions need a connection and will resume automatically when you&apos;re back online.
      </p>
      <div className="mt-2 flex gap-3">
        <Link
          href="/"
          className="inline-flex h-9 items-center justify-center rounded-md bg-primary px-4 text-sm font-medium text-primary-foreground transition-colors hover:opacity-90"
        >
          Go to home
        </Link>
        <button
          type="button"
          onClick={() => window.location.reload()}
          className="inline-flex h-9 items-center justify-center rounded-md border border-input bg-background px-4 text-sm font-medium transition-colors hover:bg-accent"
        >
          Try again
        </button>
      </div>
    </main>
  );
}
