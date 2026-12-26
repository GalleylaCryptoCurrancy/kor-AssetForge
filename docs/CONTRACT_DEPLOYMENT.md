# Smart Contract Deployment Guide

`scripts/deploy_contracts.sh` deploys the kor-AssetForge Soroban smart contracts using environment-based network configuration defined in `scripts/config/networks.sh`.

## Supported Networks

| Network | `STELLAR_NETWORK` | Default Soroban RPC URL | Default Horizon URL | Friendbot |
| :--- | :--- | :--- | :--- | :--- |
| Testnet | `testnet` (default) | `https://soroban-testnet.stellar.org:443` | `https://horizon-testnet.stellar.org` | Yes |
| Futurenet | `futurenet` | `https://rpc-futurenet.stellar.org:443` | `https://horizon-futurenet.stellar.org` | Yes |
| Mainnet | `mainnet` | `https://soroban.stellar.org:443` | `https://horizon.stellar.org` | No |

You can override any default endpoint or passphrase by exporting `STELLAR_RPC_URL`, `STELLAR_HORIZON_URL`, or `STELLAR_NETWORK_PASSPHRASE` before running the deployment script.

## Prerequisites

- Rust 1.81.0+ with the `wasm32-unknown-unknown` target
- Stellar CLI (`stellar`)
- `jq` for JSON parsing and registry generation

## Usage

### Preview Deployment (Dry Run)

Always preview a deployment before executing it on a live network:

```bash
STELLAR_NETWORK=testnet ./scripts/deploy_contracts.sh --dry-run
```

Dry-run mode prints the resolved network configuration, branch checks, build command, deploy commands, and initialization arguments without modifying state or writing files.

### Deploy to Testnet

```bash
STELLAR_NETWORK=testnet ./scripts/deploy_contracts.sh
```

Or via CLI flag:

```bash
./scripts/deploy_contracts.sh --network testnet
```

### Deploy to Futurenet

```bash
STELLAR_NETWORK=futurenet ./scripts/deploy_contracts.sh
```

### Deploy to Mainnet

Mainnet deployments enforce two safety guardrails:

1. **Branch validation:** Deployments are only allowed from `main`, `master`, or `release/*` branches to prevent accidental mainnet deployments from feature/development branches. (Override only when intentionally required with `ALLOW_DEV_MAINNET_DEPLOY=true`.)
2. **Interactive confirmation:** You must type `DEPLOY TO MAINNET` when prompted before any contract is built or deployed.

```bash
git checkout main
STELLAR_NETWORK=mainnet ./scripts/deploy_contracts.sh
```

## Deployed Contract Registries

Each successful deployment writes contract IDs to:

- `contracts/deployed/<network>.contracts.json` (e.g., `contracts/deployed/testnet.contracts.json`) — structured per-network JSON registry with timestamps and endpoints.
- `backend/.contracts` and `backend/.env.contracts` — key-value outputs for local backend configuration.

Existing registry files are backed up to `scripts/backups/` before overwriting.

## Rollback

To remove recorded contract aliases for a network:

```bash
STELLAR_NETWORK=testnet ./scripts/deploy_contracts.sh --rollback
```
