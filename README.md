# kor-AssetForge

[![CI](https://github.com/parkerwinner/kor-AssetForge/actions/workflows/ci.yml/badge.svg)](https://github.com/parkerwinner/kor-AssetForge/actions/workflows/ci.yml)
![Backend coverage](https://img.shields.io/badge/backend%20coverage-tracked-blue)

A decentralized marketplace for tokenizing and trading real-world assets (RWAs) on the Stellar network using Soroban smart contracts.

## Overview

kor-AssetForge enables fractional ownership of real-world assets like real estate, art, and commodities through blockchain tokenization. Built on Stellar's Soroban platform for efficient, low-cost transactions.

## Tech Stack

- **Smart Contracts**: Rust + Soroban SDK (Stellar)
- **Backend**: Go 1.23+ with Gin framework
- **Database**: PostgreSQL with GORM
- **Blockchain**: Stellar Testnet/Futurenet
- **Containerization**: Docker & Docker Compose

## Features

- Asset tokenization with fractional ownership
- On-chain marketplace for listing and trading
- Compliance reporting with audit trail, exports, and scheduling
- Fractional transfer restrictions (whitelisting, lock-up, approval workflow)
- Multi-asset registry and per-asset analytics
- RESTful API for frontend integration
- PostgreSQL for off-chain metadata storage
- Soroban smart contracts for trustless transactions

## Quick Start

### Prerequisites

- Rust 1.81.0+ and Cargo (with `wasm32-unknown-unknown` target)
- Go 1.23+
- Docker and Docker Compose
- Stellar CLI (soroban-cli)
- Git

### Setup

```bash
# Clone the repository
git clone https://github.com/parkerwinner/kor-AssetForge.git
cd kor-AssetForge

# Run setup script
chmod +x scripts/setup.sh
./scripts/setup.sh

# Start local development environmentt
docker-compose up -d

# Build and test smart contracts
cd contracts
cargo build --target wasm32-unknown-unknown --release
cargo test

# Run backend server
cd ../backend
go mod download
go run main.go
```

### Deploy Smart Contracts

```bash
chmod +x scripts/deploy_contracts.sh scripts/config/networks.sh

# Preview deployment without executing
STELLAR_NETWORK=testnet ./scripts/deploy_contracts.sh --dry-run

# Deploy to testnet (or futurenet / mainnet)
STELLAR_NETWORK=testnet ./scripts/deploy_contracts.sh
```

Deployed contract IDs are saved per network in `contracts/deployed/<network>.contracts.json`. See [docs/CONTRACT_DEPLOYMENT.md](docs/CONTRACT_DEPLOYMENT.md) for full network, dry-run, and mainnet safety details.

## Project Structure

```
kor-AssetForge/
├── contracts/          # Soroban smart contracts (Rust)
├── backend/           # Go API server
├── docs/              # Documentation
├── scripts/           # Setup and deployment scripts
└── docker-compose.yml # Local development environment
```

## API Endpoints

See [docs/API_VERSIONING_POLICY.md](docs/API_VERSIONING_POLICY.md) for the versioning and deprecation strategy (issue #304).

- `GET /health` - Health check
- `POST /api/v1/assets` - Create new asset token
- `GET /api/v1/assets` - List all assets
- `GET /api/v1/assets/:id` - Get asset details
- `POST /api/v1/marketplace/list` - List asset for sale
- `POST /api/v1/marketplace/transfer` - Transfer asset ownership

## Environment Variables

Create a `.env` file in the backend directory:

```
DATABASE_URL=postgresql://postgres:password@localhost:5432/assetforge
STELLAR_NETWORK=testnet
STELLAR_HORIZON_URL=https://horizon-testnet.stellar.org
SOROBAN_ASSET_TOKEN_CONTRACT_ID=<your_deployed_asset_token_contract_address>
JWT_SECRET=<output_of_scripts/generate_jwt_secret.sh>
SERVER_PORT=8080
```

The backend validates these required settings before connecting to services.
See [Deployment](docs/DEPLOYMENT.md) for contract configuration and
[Security](docs/SECURITY.md) for secret requirements.

## Monitoring & Alerting

- Prometheus metrics are exposed by the backend at `GET /metrics`.
- Alert rules: `monitoring/prometheus/alerts.yml` (canonical) and `monitoring/prometheus-rules.yml` (compatibility copy).
- Alert routing: `monitoring/alertmanager/config.yml` (Slack + PagerDuty).
- Runbooks and setup details: `docs/MONITORING.md`, `docs/RUNBOOKS.md`.
- Provisioning reference: `terraform/monitoring.tf`.

## Frontend UX

- **Dark mode:** theme toggle in the header, persisted in `localStorage` (`kor-assetforge-theme`) with system preference fallback.
- **PWA:** installable app with offline fallback and update prompt. See `docs/PWA.md`.
- **Internationalization:** English, Spanish, French, and Chinese with browser-language detection and a header language switcher. See `docs/INTERNATIONALIZATION.md`.

## Testing

```bash
# Test smart contracts
cd contracts
cargo test

# Test backend
cd backend
go test ./...
```

## Security Best Practices

- Never commit private keys or secrets
- Use environment variables for sensitive data
- Validate all user inputs
- Implement rate limiting on APIs
- Use HTTPS in production
- Frequent security audits for smart contracts

## Contributing

Contributions are welcome! Please open an issue or submit a pull request.

## License

MIT License - see [LICENSE](LICENSE) file for details

## Resources

- [Stellar Documentation](https://developers.stellar.org/)
- [Soroban Documentation](https://soroban.stellar.org/docs)
- [Stellar Go SDK](https://github.com/stellar/go)
- [API Reference](docs/API.md)
- [API v1 → v2 Migration Guide](docs/API_MIGRATION_V1_TO_V2.md)
- [API Changelog](docs/api/CHANGELOG.md)
- [Performance Testing](docs/PERFORMANCE_TESTING.md)
- [Compliance Reporting Docs](docs/compliance_reporting.md)
- [Gas Optimization Notes](docs/gas_optimization.md)

## Support

For questions or support, please open an issue on GitHub.
