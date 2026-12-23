"use client";

import Link from "next/link";
import { PlusCircle } from "lucide-react";

interface EmptyStateProps {
  title: string;
  description: string;
  ctaLabel?: string;
  ctaHref?: string;
  onAction?: () => void;
}

export function EmptyState({
  title,
  description,
  ctaLabel = "Create Asset",
  ctaHref = "/create-asset",
  onAction,
}: EmptyStateProps) {
  return (
    <div className="flex flex-col items-center justify-center rounded-xl border border-dashed bg-muted/20 px-6 py-12 text-center">
      <svg
        className="mb-4 h-16 w-16 text-muted-foreground/60"
        viewBox="0 0 64 64"
        fill="none"
        aria-hidden="true"
      >
        <rect x="8" y="14" width="48" height="36" rx="6" stroke="currentColor" strokeWidth="2.5" />
        <path d="M20 32h24M32 22v20" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round" />
      </svg>
      <h3 className="text-lg font-semibold mb-1">{title}</h3>
      <p className="text-sm text-muted-foreground max-w-sm mb-6">{description}</p>
      {onAction ? (
        <button
          type="button"
          onClick={onAction}
          className="inline-flex items-center gap-2 rounded-lg bg-primary px-4 py-2 text-sm font-medium text-primary-foreground hover:opacity-90"
        >
          <PlusCircle className="h-4 w-4" />
          {ctaLabel}
        </button>
      ) : (
        <Link
          href={ctaHref}
          className="inline-flex items-center gap-2 rounded-lg bg-primary px-4 py-2 text-sm font-medium text-primary-foreground hover:opacity-90"
        >
          <PlusCircle className="h-4 w-4" />
          {ctaLabel}
        </Link>
      )}
    </div>
  );
}
