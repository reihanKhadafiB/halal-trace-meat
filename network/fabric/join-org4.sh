#!/usr/bin/env bash
set -euo pipefail

REPO_ROOT="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd)"
FABRIC_SAMPLES_DIR="${FABRIC_SAMPLES_DIR:-$REPO_ROOT/fabric-samples}"
CHANNEL="${FABRIC_CHANNEL:-halaltrace}"
TEST_NETWORK_HOME="$FABRIC_SAMPLES_DIR/test-network"

export TEST_NETWORK_HOME
export VERBOSE=false
export OVERRIDE_ORG=""
export PATH="$FABRIC_SAMPLES_DIR/bin:$TEST_NETWORK_HOME:$PATH"
export FABRIC_CFG_PATH="$FABRIC_SAMPLES_DIR/config"

. "$TEST_NETWORK_HOME/scripts/envVar.sh"
setGlobals 4

BLOCKFILE="$TEST_NETWORK_HOME/channel-artifacts/${CHANNEL}.block"
peer channel fetch 0 "$BLOCKFILE" \
	-o localhost:7050 \
	--ordererTLSHostnameOverride orderer.example.com \
	-c "$CHANNEL" \
	--tls \
	--cafile "$ORDERER_CA"
peer channel join -b "$BLOCKFILE"
"$TEST_NETWORK_HOME/scripts/setAnchorPeer.sh" 4 "$CHANNEL"
