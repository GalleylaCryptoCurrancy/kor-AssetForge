# Contract Security and Edge-Case Testing

Contract tests should cover both successful flows and failure conditions. For each public state-changing entry point, tests should identify the authorized caller, invalid caller, invalid values, insufficient funds, and state transitions.

## Required cases

- Unauthorized access and incorrect signer addresses.
- Zero, negative, maximum, and overflow-boundary values where the contract API accepts numeric input.
- Insufficient balance and insufficient allowance scenarios.
- Replay and double-execution attempts.
- Reentrancy and cross-contract call behavior supported by the SDK test environment.
- Front-running-sensitive proposal and order flows.
- Integer overflow and underflow in arithmetic.
- Timelock, expiry, governance, and pause-state interactions.

Existing contract suites include `security_test.rs` and `upgrade_test.rs`. New attack and boundary suites should use Soroban's mock environment and isolated contract instances so state from one test cannot affect another.

## Evidence

Security tests should assert the panic reason or returned error for negative cases, not merely that execution fails. Boundary tests should include values immediately around limits and should avoid relying on host arithmetic behavior that differs from contract code.
