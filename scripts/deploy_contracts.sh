#!/bin/bash

set -e

# Enhanced deployment script for kor-AssetForge contracts
# Features: environment-based network configuration, mainnet safety checks,
#           dry-run preview, per-network contract registries, rollback support.

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"

# Load network configuration helper
# shellcheck source=scripts/config/networks.sh
source "$SCRIPT_DIR/config/networks.sh"

DEPLOYMENT_LOG="$SCRIPT_DIR/deployment.log"
CONTRACT_ADDRESSES_FILE="$ROOT_DIR/backend/.contracts"
DEPLOYED_DIR="$ROOT_DIR/contracts/deployed"
BACKUP_DIR="$SCRIPT_DIR/backups"
DEPLOY_CONFIG_FILE="$SCRIPT_DIR/deploy_config.json"

NETWORK="${STELLAR_NETWORK:-testnet}"
ROLLBACK=false
DRY_RUN="${DRY_RUN:-false}"
ALLOW_DEV_MAINNET_DEPLOY="${ALLOW_DEV_MAINNET_DEPLOY:-false}"

usage() {
  cat << EOF
Usage: $(basename "$0") [OPTIONS] [NETWORK]

Deploy kor-AssetForge Soroban smart contracts to a Stellar network.

Options:
  --network <name>     Target Stellar network (testnet | futurenet | mainnet).
                       Defaults to \$STELLAR_NETWORK or 'testnet'.
  --dry-run            Preview deployment steps without executing commands or writing files.
  --rollback           Roll back previously recorded contracts on the target network.
  -h, --help           Show this help message and exit.

Environment Variables:
  STELLAR_NETWORK             Target network (testnet | futurenet | mainnet)
  STELLAR_RPC_URL             Override default Soroban RPC URL for the selected network
  STELLAR_HORIZON_URL         Override default Horizon URL for the selected network
  STELLAR_NETWORK_PASSPHRASE  Override default network passphrase
  DRY_RUN                     Set to 'true' to enable dry-run mode
  ALLOW_DEV_MAINNET_DEPLOY    Set to 'true' to bypass branch check on mainnet
EOF
}

# Parse command line arguments
while [[ $# -gt 0 ]]; do
  case "$1" in
    --rollback)
      ROLLBACK=true
      shift
      ;;
    --dry-run|-n)
      DRY_RUN=true
      shift
      ;;
    --network)
      if [ -z "${2:-}" ]; then
        echo "ERROR: --network requires an argument (testnet | futurenet | mainnet)" >&2
        exit 1
      fi
      NETWORK="$2"
      shift 2
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    testnet|futurenet|mainnet)
      NETWORK="$1"
      shift
      ;;
    *)
      echo "ERROR: Unknown argument: $1" >&2
      usage
      exit 1
      ;;
  esac
done

# Logging function
log() {
  if [ "$DRY_RUN" = true ]; then
    echo "[DRY-RUN] [$(date '+%Y-%m-%d %H:%M:%S')] $1"
  else
    echo "[$(date '+%Y-%m-%d %H:%M:%S')] $1" | tee -a "$DEPLOYMENT_LOG"
  fi
}

# Error handling
error_exit() {
  log "ERROR: $1"
  if [ "$ROLLBACK" = false ] && [ "$DRY_RUN" = false ]; then
    log "Deployment failed. Use --rollback to cleanup"
  fi
  exit 1
}

# Load and validate network URLs and passphrase
if ! load_network_config "$NETWORK"; then
  exit 1
fi

NETWORK_CONTRACTS_FILE="$DEPLOYED_DIR/${STELLAR_NETWORK}.contracts.json"

# Check required tooling (in dry-run mode, warn if stellar/jq are missing instead of failing)
if ! command -v stellar &> /dev/null; then
  if [ "$DRY_RUN" = true ]; then
    log "WARNING: Stellar CLI not found; continuing dry-run preview"
  else
    error_exit "Stellar CLI not found. Run ./scripts/setup.sh first"
  fi
fi

if ! command -v jq &> /dev/null; then
  if [ "$DRY_RUN" = true ]; then
    log "WARNING: jq not found; continuing dry-run preview"
  else
    error_exit "jq not found. Please install jq for JSON parsing"
  fi
fi

if [ ! -f "$DEPLOY_CONFIG_FILE" ]; then
  error_exit "Deployment configuration file not found: $DEPLOY_CONFIG_FILE"
fi

# Validate git branch for mainnet deployments to prevent accidental deploys from dev branches
validate_mainnet_branch() {
  if [ "$STELLAR_NETWORK" != "mainnet" ]; then
    return 0
  fi

  if [ "$ALLOW_DEV_MAINNET_DEPLOY" = true ]; then
    log "WARNING: Bypassing mainnet branch check (ALLOW_DEV_MAINNET_DEPLOY=true)"
    return 0
  fi

  if ! command -v git &> /dev/null || ! git -C "$ROOT_DIR" rev-parse --is-inside-work-tree &> /dev/null; then
    error_exit "Cannot verify git branch for mainnet deployment. Set ALLOW_DEV_MAINNET_DEPLOY=true to override."
  fi

  local current_branch
  current_branch="$(git -C "$ROOT_DIR" rev-parse --abbrev-ref HEAD)"

  case "$current_branch" in
    main|master|release/*)
      log "Branch check passed for mainnet deployment: $current_branch"
      ;;
    *)
      error_exit "Mainnet deployments are blocked from branch '$current_branch'. Switch to 'main', 'master', or 'release/*', or set ALLOW_DEV_MAINNET_DEPLOY=true to override."
      ;;
  esac
}

# Require explicit interactive confirmation before mainnet deployments
confirm_mainnet_deployment() {
  if [ "$STELLAR_NETWORK" != "mainnet" ]; then
    return 0
  fi

  if [ "$DRY_RUN" = true ]; then
    log "Would prompt for interactive mainnet confirmation"
    return 0
  fi

  echo ""
  echo "=================================================================="
  echo "WARNING: You are about to deploy contracts to STELLAR MAINNET!"
  echo "  Network:    $STELLAR_NETWORK"
  echo "  RPC URL:    $STELLAR_RPC_URL"
  echo "  Passphrase: $STELLAR_NETWORK_PASSPHRASE"
  echo "=================================================================="
  echo ""
  read -r -p "Type 'DEPLOY TO MAINNET' to continue: " confirmation

  if [ "$confirmation" != "DEPLOY TO MAINNET" ]; then
    error_exit "Mainnet deployment aborted by user."
  fi
}

# Rollback function
rollback_deployment() {
  log "Rolling back deployment on $STELLAR_NETWORK..."

  if [ -f "$CONTRACT_ADDRESSES_FILE" ]; then
    while IFS= read -r line; do
      if [[ "$line" == *=* ]]; then
        contract_name=$(echo "$line" | cut -d'=' -f1)
        contract_id=$(echo "$line" | cut -d'=' -f2)

        log "Rolling back $contract_name ($contract_id)"
        if [ "$DRY_RUN" = true ]; then
          log "Would run: stellar contract remove $contract_id --network $STELLAR_NETWORK --source deployer"
        else
          stellar contract remove "$contract_id" --network "$STELLAR_NETWORK" --source deployer || true
        fi
      fi
    done < "$CONTRACT_ADDRESSES_FILE"

    if [ "$DRY_RUN" = false ]; then
      mkdir -p "$BACKUP_DIR"
      mv "$CONTRACT_ADDRESSES_FILE" "$BACKUP_DIR/.contracts.backup.$(date +%s)"
      if [ -f "$NETWORK_CONTRACTS_FILE" ]; then
        mv "$NETWORK_CONTRACTS_FILE" "$BACKUP_DIR/${STELLAR_NETWORK}.contracts.json.backup.$(date +%s)"
      fi
    fi
    log "Rollback completed"
  else
    log "No previous deployment found to rollback"
  fi
}

# If rollback flag is set, perform rollback and exit
if [ "$ROLLBACK" = true ]; then
  rollback_deployment
  exit 0
fi

log "Starting deployment of kor-AssetForge contracts"
log "  Network:        $STELLAR_NETWORK"
log "  RPC URL:        $STELLAR_RPC_URL"
log "  Horizon URL:    $STELLAR_HORIZON_URL"
log "  Registry file:  $NETWORK_CONTRACTS_FILE"

validate_mainnet_branch
confirm_mainnet_deployment

if [ "$DRY_RUN" = false ]; then
  mkdir -p "$BACKUP_DIR" "$DEPLOYED_DIR"
fi

# Build contracts
log "Building contracts..."
if [ "$DRY_RUN" = true ]; then
  log "Would run: (cd contracts && cargo build --target wasm32-unknown-unknown --release)"
else
  (cd "$ROOT_DIR/contracts" && cargo build --target wasm32-unknown-unknown --release) || error_exit "Contract build failed"
fi

# Configure Stellar network
log "Configuring Stellar network: $STELLAR_NETWORK"
if [ "$DRY_RUN" = true ]; then
  log "Would run: stellar network add --global $STELLAR_NETWORK --rpc-url $STELLAR_RPC_URL --network-passphrase \"$STELLAR_NETWORK_PASSPHRASE\""
else
  stellar network add \
    --global "$STELLAR_NETWORK" \
    --rpc-url "$STELLAR_RPC_URL" \
    --network-passphrase "$STELLAR_NETWORK_PASSPHRASE" || error_exit "Failed to configure network"
fi

# Generate identity if not exists
if [ "$DRY_RUN" = true ]; then
  log "Would ensure deployer identity exists (stellar keys generate --global deployer --network $STELLAR_NETWORK)"
else
  if ! stellar keys ls | grep -q "deployer"; then
    log "Creating deployer identity..."
    stellar keys generate --global deployer --network "$STELLAR_NETWORK" || error_exit "Failed to generate deployer identity"
  fi
fi

# Fund account for non-mainnet networks with friendbot
if [ -n "$STELLAR_FRIENDBOT_URL" ]; then
  log "Funding deployer account via friendbot ($STELLAR_FRIENDBOT_URL)..."
  if [ "$DRY_RUN" = true ]; then
    log "Would run: stellar keys fund deployer --network $STELLAR_NETWORK"
  else
    stellar keys fund deployer --network "$STELLAR_NETWORK" || error_exit "Failed to fund deployer account"
  fi
fi

# Backup existing deployment files
if [ "$DRY_RUN" = false ]; then
  if [ -f "$CONTRACT_ADDRESSES_FILE" ]; then
    cp "$CONTRACT_ADDRESSES_FILE" "$BACKUP_DIR/.contracts.backup.$(date +%s)"
    log "Backed up existing $CONTRACT_ADDRESSES_FILE"
  fi
  if [ -f "$NETWORK_CONTRACTS_FILE" ]; then
    cp "$NETWORK_CONTRACTS_FILE" "$BACKUP_DIR/${STELLAR_NETWORK}.contracts.json.backup.$(date +%s)"
    log "Backed up existing $NETWORK_CONTRACTS_FILE"
  fi
  : > "$CONTRACT_ADDRESSES_FILE"
fi

# Initialize deployment tracking
DEPLOYED_CONTRACTS=""
CONTRACTS_JSON="{}"

if command -v jq &> /dev/null; then
  CONTRACT_COUNT=$(jq '.contracts | length' "$DEPLOY_CONFIG_FILE")
else
  # Fallback count when jq is unavailable during dry-run
  CONTRACT_COUNT=$(grep -c '"wasm_file"' "$DEPLOY_CONFIG_FILE" || echo 0)
fi

for ((i=0; i<CONTRACT_COUNT; i++)); do
  if command -v jq &> /dev/null; then
    contract_name=$(jq -r ".contracts[$i].name" "$DEPLOY_CONFIG_FILE")
    wasm_file=$(jq -r ".contracts[$i].wasm_file" "$DEPLOY_CONFIG_FILE")
    init_function=$(jq -r ".contracts[$i].init_function" "$DEPLOY_CONFIG_FILE")
    depends_on=$(jq -r ".contracts[$i].depends_on[]?" "$DEPLOY_CONFIG_FILE")
    init_args=$(jq -r ".contracts[$i].init_args | to_entries | map(\"\(.key)=\(.value)\") | join(\" \")" "$DEPLOY_CONFIG_FILE")
  else
    contract_name="contract_$i"
    wasm_file="kor_assetforge_contracts.wasm"
    init_function="initialize"
    depends_on=""
    init_args=""
  fi

  log "Deploying $contract_name contract..."

  # Check dependencies
  if [ -n "$depends_on" ]; then
    for dep in $depends_on; do
      if ! echo "$DEPLOYED_CONTRACTS" | grep -q "$dep"; then
        error_exit "Dependency $dep not yet deployed for $contract_name"
      fi
    done
  fi

  if [ "$DRY_RUN" = true ]; then
    contract_id="<DRY_RUN_${contract_name^^}_ID>"
    log "Would run: stellar contract deploy --wasm contracts/target/wasm32-unknown-unknown/release/$wasm_file --source deployer --network $STELLAR_NETWORK"
  else
    contract_id=$(stellar contract deploy \
      --wasm "$ROOT_DIR/contracts/target/wasm32-unknown-unknown/release/$wasm_file" \
      --source deployer \
      --network "$STELLAR_NETWORK" 2>&1 | tail -1) || error_exit "Failed to deploy $contract_name"
    log "$contract_name deployed: $contract_id"
  fi

  # Substitute contract addresses in init args
  for deployed in $DEPLOYED_CONTRACTS; do
    deployed_name=$(echo "$deployed" | cut -d':' -f1)
    deployed_id=$(echo "$deployed" | cut -d':' -f2)
    init_args=$(echo "$init_args" | sed "s/{{$deployed_name}}/$deployed_id/g")
  done

  if [ "$init_function" != "null" ] && [ -n "$init_args" ]; then
    log "Initializing $contract_name with: $init_args"
    if [ "$DRY_RUN" = true ]; then
      log "Would run: stellar contract invoke --id $contract_id --source deployer --network $STELLAR_NETWORK -- $init_function $init_args"
    else
      # shellcheck disable=SC2086
      stellar contract invoke \
        --id "$contract_id" \
        --source deployer \
        --network "$STELLAR_NETWORK" \
        -- "$init_function" $init_args || error_exit "Failed to initialize $contract_name"
    fi
  fi

  if [ "$DRY_RUN" = false ]; then
    echo "${contract_name^^}_CONTRACT_ID=$contract_id" >> "$CONTRACT_ADDRESSES_FILE"
    CONTRACTS_JSON=$(echo "$CONTRACTS_JSON" | jq --arg name "$contract_name" --arg id "$contract_id" '. + {($name): $id}')
  fi
  DEPLOYED_CONTRACTS="$DEPLOYED_CONTRACTS $contract_name:$contract_id"
done

if [ "$DRY_RUN" = true ]; then
  log "Dry-run complete. Would write contract IDs to $NETWORK_CONTRACTS_FILE and $CONTRACT_ADDRESSES_FILE."
  exit 0
fi

# Write network-specific contract registry JSON
jq -n \
  --arg network "$STELLAR_NETWORK" \
  --arg rpc_url "$STELLAR_RPC_URL" \
  --arg horizon_url "$STELLAR_HORIZON_URL" \
  --arg deployed_at "$(date -u '+%Y-%m-%dT%H:%M:%SZ')" \
  --argjson contracts "$CONTRACTS_JSON" \
  '{
    network: $network,
    rpc_url: $rpc_url,
    horizon_url: $horizon_url,
    deployed_at: $deployed_at,
    contracts: $contracts
  }' > "$NETWORK_CONTRACTS_FILE"

# Generate environment file
log "Generating environment configuration..."
cat > "$ROOT_DIR/backend/.env.contracts" << EOF
# Contract Addresses - Generated on $(date)
$(cat "$CONTRACT_ADDRESSES_FILE")

# Network Configuration
STELLAR_NETWORK=$STELLAR_NETWORK
STELLAR_RPC_URL=$STELLAR_RPC_URL
STELLAR_HORIZON_URL=$STELLAR_HORIZON_URL
STELLAR_NETWORK_PASSPHRASE=$STELLAR_NETWORK_PASSPHRASE
EOF

log ""
log "Deployment complete!"
log "Network contract registry saved to: $NETWORK_CONTRACTS_FILE"
log "Contract addresses saved to: $CONTRACT_ADDRESSES_FILE"
log "Environment configuration saved to: backend/.env.contracts"
log "Deployment log: $DEPLOYMENT_LOG"
