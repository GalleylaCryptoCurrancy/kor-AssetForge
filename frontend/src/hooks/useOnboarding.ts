"use client";

import { useState, useEffect, useCallback } from "react";

const STORAGE_KEY = "assetforge_onboarding_completed";

export function useOnboarding(totalSteps = 3) {
  const [isOpen, setIsOpen] = useState(false);
  const [currentStep, setCurrentStep] = useState(0);
  const [isCompleted, setIsCompleted] = useState(true);

  useEffect(() => {
    try {
      const completed = localStorage.getItem(STORAGE_KEY) === "true";
      setIsCompleted(completed);
      if (!completed) {
        setIsOpen(true);
      }
    } catch {
      // Ignore storage access errors in restricted environments
    }
  }, []);

  const complete = useCallback(() => {
    try {
      localStorage.setItem(STORAGE_KEY, "true");
    } catch {
      // Ignore storage errors
    }
    setIsCompleted(true);
    setIsOpen(false);
    setCurrentStep(0);
  }, []);

  const skip = useCallback(() => {
    complete();
  }, [complete]);

  const nextStep = useCallback(() => {
    if (currentStep + 1 >= totalSteps) {
      complete();
    } else {
      setCurrentStep((s) => s + 1);
    }
  }, [currentStep, totalSteps, complete]);

  const prevStep = useCallback(() => {
    setCurrentStep((s) => Math.max(0, s - 1));
  }, []);

  const replay = useCallback(() => {
    setCurrentStep(0);
    setIsOpen(true);
  }, []);

  return {
    isOpen,
    currentStep,
    totalSteps,
    isCompleted,
    nextStep,
    prevStep,
    skip,
    complete,
    replay,
  };
}
