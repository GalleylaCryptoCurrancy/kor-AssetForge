"use client";

import { X, ArrowRight, ArrowLeft, Sparkles, Wallet, PlusCircle } from "lucide-react";

interface OnboardingProps {
  isOpen: boolean;
  currentStep: number;
  onNext: () => void;
  onPrev: () => void;
  onSkip: () => void;
}

const STEPS = [
  {
    title: "Welcome to kor-AssetForge",
    description:
      "Tokenize, manage, and trade real-world assets on the Stellar network. Let's walk through the key features in 3 quick steps.",
    icon: Sparkles,
  },
  {
    title: "Connect Your Stellar Wallet",
    description:
      "Connect Freighter or another supported Stellar wallet to view your portfolio, sign transactions, and manage your tokenized assets.",
    icon: Wallet,
  },
  {
    title: "Create & List Your First Asset",
    description:
      "Use the Create Asset flow to mint a new asset on Soroban, then list it on the marketplace for fractional or full ownership.",
    icon: PlusCircle,
  },
];

export function Onboarding({
  isOpen,
  currentStep,
  onNext,
  onPrev,
  onSkip,
}: OnboardingProps) {
  if (!isOpen) return null;

  const step = STEPS[currentStep] ?? STEPS[0];
  const Icon = step.icon;
  const isLast = currentStep === STEPS.length - 1;

  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4 backdrop-blur-sm"
      role="dialog"
      aria-modal="true"
      aria-labelledby="onboarding-title"
    >
      <div className="relative w-full max-w-md rounded-xl border bg-background p-6 shadow-xl">
        <button
          type="button"
          onClick={onSkip}
          aria-label="Skip onboarding"
          className="absolute right-4 top-4 text-muted-foreground hover:text-foreground"
        >
          <X className="h-5 w-5" />
        </button>

        <div className="mb-4 flex h-12 w-12 items-center justify-center rounded-full bg-primary/10 text-primary">
          <Icon className="h-6 w-6" />
        </div>

        <p className="text-xs font-medium text-muted-foreground mb-1">
          Step {currentStep + 1} of {STEPS.length}
        </p>
        <h2 id="onboarding-title" className="text-xl font-bold mb-2">
          {step.title}
        </h2>
        <p className="text-sm text-muted-foreground mb-6">{step.description}</p>

        <div className="flex items-center justify-between">
          <button
            type="button"
            onClick={onSkip}
            className="text-sm text-muted-foreground hover:text-foreground"
          >
            Skip
          </button>

          <div className="flex items-center gap-2">
            {currentStep > 0 && (
              <button
                type="button"
                onClick={onPrev}
                className="inline-flex items-center gap-1 rounded-lg border px-3 py-2 text-sm font-medium hover:bg-muted"
              >
                <ArrowLeft className="h-4 w-4" />
                Back
              </button>
            )}
            <button
              type="button"
              onClick={onNext}
              className="inline-flex items-center gap-1 rounded-lg bg-primary px-4 py-2 text-sm font-medium text-primary-foreground hover:opacity-90"
            >
              {isLast ? "Get Started" : "Next"}
              {!isLast && <ArrowRight className="h-4 w-4" />}
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}
