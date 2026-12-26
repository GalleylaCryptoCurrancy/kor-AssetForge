# Asset Token Transfer Restrictions

This document covers the whitelist, blacklist, and freeze controls enforced by the
asset token contract (issue #478).

## Overview

Real-world asset tokens often represent securities or regulated instruments. The
asset token contract therefore enforces transfer restrictions before moving
balances:

- **Blacklist** — sanctioned or non-compliant accounts are blocked as both sender
  and recipient.
- **Emergency freeze** — an administrator can freeze an account immediately. A
  frozen account cannot send or receive tokens until unfrozen.
- **Whitelist enforcement** — optional mode that requires both sender and
  recipient to be on the whitelist.

Whitelist enforcement starts **off** while the whitelist is empty to preserve
backwards compatibility with existing deployments. It turns on automatically
once at least one account is whitelisted, and `set_whitelist_enforcement` can
explicitly force it on or off. Blacklist and freeze checks are always active.

## Contract API

All administrative functions require the direct admin or, when configured with
`set_multisig`, the multi-sig contract address. Every change emits an event for
the audit trail.

| Function | Purpose | Event |
| --- | --- | --- |
| `set_whitelist_enforcement(caller, enabled)` | Turn whitelist enforcement on/off. | `whitelist_enforcement_set` |
| `add_to_whitelist(caller, account)` | Allow an account under whitelist mode. | `whitelist_added` |
| `remove_from_whitelist(caller, account)` | Remove an account from the whitelist. | `whitelist_removed` |
| `is_whitelisted(account)` | Query whitelist status. | — |
| `is_whitelist_enforcement_enabled()` | Query enforcement mode. | — |
| `add_to_blacklist(caller, account)` | Block an account (also removes whitelist status). | `blacklist_added` |
| `remove_from_blacklist(caller, account)` | Unblock an account. | `blacklist_removed` |
| `is_blacklisted(account)` | Query blacklist status. | — |
| `emergency_freeze_account(caller, account)` | Freeze an account immediately. | `account_frozen` |
| `unfreeze_account(caller, account)` | Lift a freeze. | `account_unfrozen` |
| `is_frozen(account)` | Query freeze status. | — |

## Enforcement points

- `transfer` calls `compliance::require_transfer_allowed` for the sender and
  recipient.
- `batch_transfer` validates every recipient in the batch. If any entry is
  blocked, the whole batch reverts.
- `mint` and `mint_fractional` reject restricted recipients so tokens cannot be
  issued to sanctioned or frozen accounts.

`require_transfer_allowed` panics with one of these messages:

| Condition | Panic message |
| --- | --- |
| Account frozen | `account frozen` |
| Account blacklisted | `account blacklisted` |
| Whitelist mode enabled and account not whitelisted | `account not whitelisted` |

## Multi-sig requirement

Compliance operations use the existing `require_admin_or_multisig` helper:

1. If `set_multisig` has not been called, the direct admin can perform the
   operation.
2. If a multi-sig contract is configured, only that contract address can perform
   whitelist, blacklist, freeze, and enforcement-mode changes.

This keeps high-risk compliance actions behind multi-party approval without
changing the contract architecture.

## Backend management

`backend/services/compliance/whitelist.go` provides an off-chain mirror of the
lists:

```go
svc := compliance.NewWhitelistService(db)
_ = svc.AutoMigrate()

_, err := svc.AddToWhitelist("G...", "accredited investor", adminUserID)
blocked, err := svc.IsBlacklisted("G...")
allowed, err := svc.IsTransferAllowed("GFROM...", "GTO...")
```

The service stores `ComplianceRule` rows in the `compliance_rules` table with a
unique constraint on `(address, rule_type)`.

## Tests

`contracts/tests/transfer_restrictions_test.rs` covers:

- Default transfers with restrictions disabled.
- Blocked non-whitelisted sender and recipient.
- Successful whitelisted transfers.
- Blacklisted sender and recipient.
- Emergency freeze and unfreeze behaviour.
- Batch transfer rejection when any recipient is blocked.
- Multi-sig authorization for compliance operations.

## Operational notes

- Whitelist and blacklist changes are on-chain events; index them off-chain for
  audit and reporting.
- Always verify the multi-sig address with `get_multisig()` before granting
  admin privileges.
- Unfreezing an account does not re-add it to the whitelist. Re-whitelist it
  explicitly if whitelist enforcement is enabled.

## Emergency Pause Mechanism

`AssetToken` also provides a contract-level emergency pause for regulatory
halts, security incidents, or compliance investigations:

- `pause(caller)` / `unpause(caller)` — toggles the contract `Paused` flag and
  emits `Paused` and `Unpaused` events.
- **Blocked operations while paused:** `transfer`, `batch_transfer`, `mint`, and
  `mint_fractional` revert with `"contract is paused"`.
- **Unblocked admin operations:** compliance and recovery actions
  (`add_to_whitelist`, `add_to_blacklist`, `emergency_freeze_account`,
  `set_concentration_limit`, `emergency_recover`, `unpause`) remain operational
  while paused so administrators can remediate issues before resuming.
- **Multi-sig enforcement:** both `pause` and `unpause` use
  `require_admin_or_multisig`. Once `set_multisig` is configured, only the
  multi-sig contract can pause or unpause.
- **Unpause time-lock:** `unpause` records `LastUnpauseTime`. Calling `pause`
  again before `PauseCooldown` (default `3600` seconds, configurable via
  `set_pause_cooldown`) elapses is rejected to prevent immediate re-pause abuse.
