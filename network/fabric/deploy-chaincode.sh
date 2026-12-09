#!/usr/bin/env bash
set -euo pipefail

REPO_ROOT="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd)"
FABRIC_SAMPLES_DIR="${FABRIC_SAMPLES_DIR:-$REPO_ROOT/fabric-samples}"
CHANNEL="${FABRIC_CHANNEL:-halaltrace}"
CHAINCODE_NAME="halal-meat"
CHAINCODE_VERSION="${CHAINCODE_VERSION:-}"
CHAINCODE_SEQUENCE="${CHAINCODE_SEQUENCE:-}"
CHAINCODE_PATH="$REPO_ROOT/chaincode/halal-meat"
TEST_NETWORK_HOME="$FABRIC_SAMPLES_DIR/test-network"
PACKAGE_FILE="$TEST_NETWORK_HOME/${CHAINCODE_NAME}.tar.gz"
ENDORSEMENT_POLICY="OR('Org1MSP.peer','Org2MSP.peer','Org3MSP.peer','Org4MSP.peer')"

if [[ ! -x "$FABRIC_SAMPLES_DIR/bin/peer" || ! -d "$TEST_NETWORK_HOME/organizations/peerOrganizations/org4.example.com" ]]; then
	printf 'Fabric four-organization network is not ready. Run the network setup commands first.\n' >&2
	exit 1
fi

export TEST_NETWORK_HOME
export PATH="$FABRIC_SAMPLES_DIR/bin:$TEST_NETWORK_HOME:$PATH"
export FABRIC_CFG_PATH="$FABRIC_SAMPLES_DIR/config"
export VERBOSE=false
export OVERRIDE_ORG=""

cd "$TEST_NETWORK_HOME"
. scripts/envVar.sh
. scripts/utils.sh

if [[ -z "$CHAINCODE_VERSION" || -z "$CHAINCODE_SEQUENCE" ]]; then
	CURRENT_DEFINITION="$(peer lifecycle chaincode querycommitted --channelID "$CHANNEL" --name "$CHAINCODE_NAME" --output json 2>/dev/null || true)"
	CURRENT_SEQUENCE="$(printf '%s' "$CURRENT_DEFINITION" | jq -r '.sequence // empty')"
	if [[ "$CURRENT_SEQUENCE" =~ ^[0-9]+$ ]]; then
		CURRENT_VERSION="$(printf '%s' "$CURRENT_DEFINITION" | jq -r '.version // empty')"
		CHAINCODE_VERSION="${CHAINCODE_VERSION:-$(awk -F. 'NF == 2 && $1 ~ /^[0-9]+$/ && $2 ~ /^[0-9]+$/ { print $1 "." ($2 + 1) }' <<< "$CURRENT_VERSION")}"
		CHAINCODE_SEQUENCE="${CHAINCODE_SEQUENCE:-$((CURRENT_SEQUENCE + 1))}"
	else
		CHAINCODE_VERSION="${CHAINCODE_VERSION:-1.0}"
		CHAINCODE_SEQUENCE="${CHAINCODE_SEQUENCE:-1}"
	fi
fi

printf 'Using chaincode version %s, sequence %s.\n' "$CHAINCODE_VERSION" "$CHAINCODE_SEQUENCE"

printf 'Vendoring chaincode dependencies...\n'
(
	cd "$CHAINCODE_PATH"
	GO111MODULE=on go mod vendor
)

printf 'Packaging %s...\n' "$CHAINCODE_NAME"
peer lifecycle chaincode package "$PACKAGE_FILE" \
	--path "$CHAINCODE_PATH" \
	--lang golang \
	--label "${CHAINCODE_NAME}_${CHAINCODE_VERSION}"
PACKAGE_ID="$(peer lifecycle chaincode calculatepackageid "$PACKAGE_FILE")"
printf 'Package ID: %s\n' "$PACKAGE_ID"

for org in 1 2 3 4; do
	setGlobals "$org"
	printf 'Installing on Org%s...\n' "$org"
	peer lifecycle chaincode install "$PACKAGE_FILE"
done

ORDERER_ARGS=(
	-o localhost:7050
	--ordererTLSHostnameOverride orderer.example.com
	--tls
	--cafile "$ORDERER_CA"
)
DEFINITION_ARGS=(
	--channelID "$CHANNEL"
	--name "$CHAINCODE_NAME"
	--version "$CHAINCODE_VERSION"
	--sequence "$CHAINCODE_SEQUENCE"
	--signature-policy "$ENDORSEMENT_POLICY"
)

for org in 1 2 3 4; do
	setGlobals "$org"
	printf 'Approving definition from Org%s...\n' "$org"
	peer lifecycle chaincode approveformyorg "${ORDERER_ARGS[@]}" "${DEFINITION_ARGS[@]}" --package-id "$PACKAGE_ID"
done

setGlobals 1
READINESS="$(peer lifecycle chaincode checkcommitreadiness "${DEFINITION_ARGS[@]}" --output json)"
printf '%s\n' "$READINESS" | jq .
printf '%s\n' "$READINESS" | jq -e '.approvals | .Org1MSP == true and .Org2MSP == true and .Org3MSP == true and .Org4MSP == true' >/dev/null

peer lifecycle chaincode commit "${ORDERER_ARGS[@]}" "${DEFINITION_ARGS[@]}" \
	--peerAddresses localhost:7051 \
	--tlsRootCertFiles "$TEST_NETWORK_HOME/organizations/peerOrganizations/org1.example.com/peers/peer0.org1.example.com/tls/ca.crt" \
	--peerAddresses localhost:9051 \
	--tlsRootCertFiles "$TEST_NETWORK_HOME/organizations/peerOrganizations/org2.example.com/peers/peer0.org2.example.com/tls/ca.crt" \
	--peerAddresses localhost:11051 \
	--tlsRootCertFiles "$TEST_NETWORK_HOME/organizations/peerOrganizations/org3.example.com/peers/peer0.org3.example.com/tls/ca.crt" \
	--peerAddresses localhost:12051 \
	--tlsRootCertFiles "$TEST_NETWORK_HOME/organizations/peerOrganizations/org4.example.com/peers/peer0.org4.example.com/tls/ca.crt"

peer lifecycle chaincode querycommitted --channelID "$CHANNEL" --name "$CHAINCODE_NAME"
printf 'Chaincode %s committed to channel %s.\n' "$CHAINCODE_NAME" "$CHANNEL"
