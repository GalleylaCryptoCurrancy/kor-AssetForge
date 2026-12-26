# Mobile Testing Guide

## Overview

The `mobile/` app uses **Jest** (`react-native` preset) and **React Native Testing Library** (`@testing-library/react-native`) for unit and component testing.

## Running Tests

```bash
cd mobile
npm test
```

With coverage:

```bash
cd mobile
npx jest --coverage
```

## Configuration

- `mobile/jest.config.js`: Configures the `react-native` preset, `transformIgnorePatterns` for React Navigation and native UI packages, and coverage collection from `src/**/*.{ts,tsx}`.
- `mobile/jest.setup.js`: Provides mocks for native modules (`AsyncStorage`, `NetInfo`, `SplashScreen`, `Ionicons`, `Biometrics`, `HapticFeedback`).
- `mobile/src/__tests__/`: Component and hook unit tests.
