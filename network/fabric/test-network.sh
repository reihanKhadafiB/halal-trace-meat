#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd -- "$SCRIPT_DIR/../.." && pwd)"
FABRIC_SAMPLES_DIR="${FABRIC_SAMPLES_DIR:-$REPO_ROOT/fabric-samples}"
CHANNEL="${FABRIC_CHANNEL:-halaltrace}"
NETWORK_SCRIPT="$FABRIC_SAMPLES_DIR/test-network/network.sh"

if [[ ! -x "$NETWORK_SCRIPT" && "${1:-help}" != "help" && "${1:-help}" != "-h" && "${1:-help}" != "--help" ]]; then
	cat >&2 <<EOF
Fabric test-network belum tersedia atau tidak executable:
  $NETWORK_SCRIPT

Ikuti langkah instalasi di $SCRIPT_DIR/README.md, atau atur FABRIC_SAMPLES_DIR.
EOF
	exit 1
fi

command="${1:-help}"
case "$command" in
	up)
		"$NETWORK_SCRIPT" up createChannel -ca -c "$CHANNEL"
		printf '\nFabric test-network aktif pada channel %s. Baseline ini hanya memiliki Org1MSP dan Org2MSP.\n' "$CHANNEL"
		;;
	down)
		"$NETWORK_SCRIPT" down
		;;
	help|-h|--help)
		cat <<EOF
Penggunaan: $0 <up|down>

  up    Menyalakan Fabric test-network resmi dan membuat channel lokal.
  down  Menghentikan test-network.

Variabel opsional:
	  FABRIC_SAMPLES_DIR  Direktori fabric-samples (default: fabric-samples)
  FABRIC_CHANNEL      Nama channel (default: halaltrace)

Jaringan baseline ini dua organisasi dan belum cocok untuk alur MSP empat pihak HalalTrace.
EOF
		;;
	*)
		printf 'Perintah tidak dikenal: %s\n' "$command" >&2
		exit 2
		;;
esac
