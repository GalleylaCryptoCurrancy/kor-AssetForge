# Frontend Development & React 19 ESLint Setup

## Overview

The `frontend/` application runs **Next.js 16** and **React 19** with ESLint 9+ flat config in `frontend/eslint.config.mjs`.

## ESLint Flat Config & React 19 Compiler Rules

- `eslint-config-next/core-web-vitals` and `eslint-config-next/typescript` provide Next.js 16 and React 19 linting rules.
- React Compiler rules (`react-hooks/immutability`, `react-hooks/preserve-manual-memoization`, `react-hooks/purity`, `react-hooks/set-state-in-effect`) are enforced as errors across `src/`, with legacy exceptions temporarily set to `warn` in `frontend/eslint.config.mjs`.
- Custom local rule `local/require-use-server` enforces `'use server'` directives in `src/actions/`.

## Running Lint

```bash
cd frontend
npm run lint
```
