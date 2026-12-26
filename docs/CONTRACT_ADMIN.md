# Contract Administration and RBAC

The `AccessControl` contract provides role grants, revocation, expiration, role
membership, and minimum-role checks. Initialization grants `Admin` to the
configured administrator.

## Roles

| Role | Intended permissions |
| --- | --- |
| Admin | Contract upgrades, role administration, and emergency governance |
| Compliance Officer | Manage whitelist, blacklist, freeze, and compliance restrictions |
| Operator | Execute approved operational functions and pause/unpause where authorized |
| Emergency Responder | Emergency controls and constrained role administration |

The existing numeric RBAC implementation includes Admin and Operator. Integrations
that add a compliance officer must grant the dedicated role and enforce it in the
compliance contract rather than relying on the Admin role as a catch-all.

Administrative functions must authenticate the caller and verify the required role
in contract code. Granting or revoking a role must not grant a role whose hierarchy
level exceeds the granter's active role.

## Upgrade and role changes

All upgrades and role changes should be recorded as governance actions and reviewed
according to `CONTRACT_GOVERNANCE.md`. Emergency responders should have narrow,
time-bounded authority.

## Emergency Pause Governance

`AssetToken` exposes `pause(caller)`, `unpause(caller)`, `is_paused()`,
`set_pause_cooldown(caller, cooldown_secs)`, and `get_pause_cooldown()`:

1. **Multi-sig requirement:** When `set_multisig` is configured on `AssetToken`,
   only the multi-sig contract address can invoke `pause` or `unpause`.
2. **Admin continuity:** Administrative compliance and recovery functions remain
   callable while paused so incidents can be resolved before unpausing.
3. **Unpause time-lock:** After `unpause` is executed, `pause` cannot be called
   again until the configured cooldown (default 3600 seconds) has elapsed.
