#!/usr/bin/env bash
set -euo pipefail

mode="${1:-help}"
repo_root="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd)"
samples_dir="${2:-$repo_root/fabric-samples}"
channel="${3:-halaltrace}"
test_network="$samples_dir/test-network"

if [[ ! -d "$test_network/addOrg3" ]]; then
	printf 'fabric-samples test-network not found at %s\n' "$test_network" >&2
	exit 1
fi

prepare_org4() {
	python3 - "$test_network" <<'PY'
from pathlib import Path
import shutil
import sys

network = Path(sys.argv[1])
for source, target in (
    (network / "addOrg3", network / "addOrg4"),
    (network / "scripts/org3-scripts", network / "scripts/org4-scripts"),
):
    if not target.exists():
        shutil.copytree(source, target)

replacements = (
    ("org3", "org4"),
    ("Org3", "Org4"),
    ("ORG3", "ORG4"),
    ("11051", "12051"),
    ("11052", "12052"),
    ("11054", "12054"),
    ("ORG=3", "ORG=4"),
    ("setGlobals 3", "setGlobals 4"),
    ("joinChannel 3", "joinChannel 4"),
    ("setAnchorPeer 3", "setAnchorPeer 4"),
)
for root in (network / "addOrg4", network / "scripts/org4-scripts"):
    for path in list(root.rglob("*")):
        if not path.is_file():
            continue
        try:
            content = path.read_text()
        except UnicodeDecodeError:
            continue
        updated = content
        for old, new in replacements:
            updated = updated.replace(old, new)
        if updated != content:
            path.write_text(updated)

for root in (network / "addOrg4", network / "scripts/org4-scripts"):
    for path in sorted(root.rglob("*"), key=lambda item: len(item.parts), reverse=True):
        new_name = path.name.replace("org3", "org4").replace("Org3", "Org4").replace("ORG3", "ORG4")
        if new_name != path.name:
            path.rename(path.with_name(new_name))

# Add Org4 to the upstream peer CLI environment and anchor-peer helper.
env_file = network / "scripts/envVar.sh"
env = env_file.read_text()
needle = '''  elif [ $USING_ORG -eq 3 ]; then
    export CORE_PEER_LOCALMSPID=Org3MSP
    export CORE_PEER_TLS_ROOTCERT_FILE=$PEER0_ORG3_CA
    export CORE_PEER_MSPCONFIGPATH=${TEST_NETWORK_HOME}/organizations/peerOrganizations/org3.example.com/users/Admin@org3.example.com/msp
    export CORE_PEER_ADDRESS=localhost:11051
'''
addition = needle + '''  elif [ $USING_ORG -eq 4 ]; then
    export CORE_PEER_LOCALMSPID=Org4MSP
    export CORE_PEER_TLS_ROOTCERT_FILE=$PEER0_ORG4_CA
    export CORE_PEER_MSPCONFIGPATH=${TEST_NETWORK_HOME}/organizations/peerOrganizations/org4.example.com/users/Admin@org4.example.com/msp
    export CORE_PEER_ADDRESS=localhost:12051
'''
if "CORE_PEER_LOCALMSPID=Org4MSP" not in env:
    if needle not in env:
        raise SystemExit("Could not find the Org3 peer mapping in scripts/envVar.sh")
    env = env.replace(needle, addition, 1)
    env = env.replace(
        "export PEER0_ORG3_CA=${TEST_NETWORK_HOME}/organizations/peerOrganizations/org3.example.com/tlsca/tlsca.org3.example.com-cert.pem\n",
        "export PEER0_ORG3_CA=${TEST_NETWORK_HOME}/organizations/peerOrganizations/org3.example.com/tlsca/tlsca.org3.example.com-cert.pem\n"
        "export PEER0_ORG4_CA=${TEST_NETWORK_HOME}/organizations/peerOrganizations/org4.example.com/tlsca/tlsca.org4.example.com-cert.pem\n",
        1,
    )
    env_file.write_text(env)

anchor_file = network / "scripts/setAnchorPeer.sh"
anchor = anchor_file.read_text()
anchor_needle = '''  elif [ $ORG -eq 3 ]; then
    HOST="peer0.org3.example.com"
    PORT=11051
'''
anchor_addition = anchor_needle + '''  elif [ $ORG -eq 4 ]; then
    HOST="peer0.org4.example.com"
    PORT=12051
'''
if "peer0.org4.example.com" not in anchor:
    if anchor_needle not in anchor:
        raise SystemExit("Could not find the Org3 anchor-peer mapping in scripts/setAnchorPeer.sh")
    anchor_file.write_text(anchor.replace(anchor_needle, anchor_addition, 1))
PY
}

case "$mode" in
	prepare)
		prepare_org4
		printf 'Org4 helper siap di %s\n' "$test_network/addOrg4"
		;;
	up)
		prepare_org4
		(
			cd "$test_network/addOrg4"
			./addOrg4.sh up -c "$channel"
		)
		;;
	help|-h|--help)
		printf 'Usage: bash network/fabric/add-org4.sh <prepare|up> [fabric-samples-dir] [channel]\n'
		;;
	*)
		printf 'Unknown command: %s\n' "$mode" >&2
		exit 2
		;;
esac
