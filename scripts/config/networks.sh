#!/bin/bash

# Stellar network URL and passphrase configuration for kor-AssetForge.
# Supports: testnet, futurenet, mainnet.

SUPPORTED_STELLAR_NETWORKS=("testnet" "futurenet" "mainnet")

is_supported_network() {
  local target="$1"
  for net in "${SUPPORTED_STELLAR_NETWORKS[@]}"; do
    if [ "$net" = "$target" ]; then
      return 0
    fi
  done
  return 1
}

# Load network configuration into environment variables:
#   STELLAR_NETWORK
#   STELLAR_RPC_URL
#   STELLAR_HORIZON_URL
#   STELLAR_NETWORK_PASSPHRASE
#   STELLAR_FRIENDBOT_URL
load_network_config() {
  local network="${1:-${STELLAR_NETWORK:-testnet}}"

  if ! is_supported_network "$network"; then
    echo "ERROR: Unsupported STELLAR_NETWORK '$network'. Must be one of: ${SUPPORTED_STELLAR_NETWORKS[*]}" >&2
    return 1
  fi

  local default_rpc_url=""
  local default_horizon_url=""
  local default_passphrase=""
  local default_friendbot_url=""

  case "$network" in
    testnet)
      default_rpc_url="https://soroban-testnet.stellar.org:443"
      default_horizon_url="https://horizon-testnet.stellar.org"
      default_passphrase="Test SDF Network ; September 2015"
      default_friendbot_url="https://friendbot.stellar.org"
      ;;
    futurenet)
      default_rpc_url="https://rpc-futurenet.stellar.org:443"
      default_horizon_url="https://horizon-futurenet.stellar.org"
      default_passphrase="Test SDF Future Network ; October 2022"
      default_friendbot_url="https://friendbot-futurenet.stellar.org"
      ;;
    mainnet)
      default_rpc_url="https://soroban.stellar.org:443"
      default_horizon_url="https://horizon.stellar.org"
      default_passphrase="Public Global Stellar Network ; September 2015"
      default_friendbot_url=""
      ;;
  esac

  export STELLAR_NETWORK="$network"
  export STELLAR_RPC_URL="${STELLAR_RPC_URL:-$default_rpc_url}"
  export STELLAR_HORIZON_URL="${STELLAR_HORIZON_URL:-$default_horizon_url}"
  export STELLAR_NETWORK_PASSPHRASE="${STELLAR_NETWORK_PASSPHRASE:-$default_passphrase}"
  export STELLAR_FRIENDBOT_URL="${STELLAR_FRIENDBOT_URL:-$default_friendbot_url}"
}
