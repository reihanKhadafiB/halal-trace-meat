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
	add-org3)
		(
			cd "$FABRIC_SAMPLES_DIR/test-network/addOrg3"
			./addOrg3.sh up -c "$CHANNEL"
		)
		;;
	add-org4)
		bash "$SCRIPT_DIR/add-org4.sh" up "$FABRIC_SAMPLES_DIR" "$CHANNEL"
		;;
	prepare-org4)
		bash "$SCRIPT_DIR/add-org4.sh" prepare "$FABRIC_SAMPLES_DIR" "$CHANNEL"
		;;
	join-org4)
		FABRIC_CHANNEL="$CHANNEL" bash "$SCRIPT_DIR/join-org4.sh"
		;;
	deploy-chaincode)
		FABRIC_CHANNEL="$CHANNEL" bash "$SCRIPT_DIR/deploy-chaincode.sh"
		;;
	down)
		if [[ -f "$FABRIC_SAMPLES_DIR/test-network/addOrg4/compose/compose-org4.yaml" ]]; then
			docker compose -f "$FABRIC_SAMPLES_DIR/test-network/addOrg4/compose/compose-org4.yaml" down --volumes --remove-orphans
		fi
		"$NETWORK_SCRIPT" down
		;;
	help|-h|--help)
		cat <<EOF
Penggunaan: $0 <up|add-org3|prepare-org4|add-org4|join-org4|deploy-chaincode|down>

  up    Menyalakan Fabric test-network resmi dan membuat channel lokal.
  add-org3  Menambah peer Org3 ke channel (distributor pada konfigurasi lokal).
  prepare-org4 Membuat helper Org4 dari konfigurasi Org3 upstream.
  add-org4  Menyiapkan dan menambah peer Org4 ke channel (ritel pada konfigurasi lokal).
  join-org4 Mengulangi join peer Org4 jika update membership channel sudah berhasil.
  deploy-chaincode  Mem-package, install, approve, dan commit chaincode pada empat peer.
  down  Menghentikan test-network.

Variabel opsional:
	  FABRIC_SAMPLES_DIR  Direktori fabric-samples (default: fabric-samples)
  FABRIC_CHANNEL      Nama channel (default: halaltrace)

Mapping lokal: Org1MSP=RPH, Org2MSP=auditor, Org3MSP=distributor, Org4MSP=ritel.
EOF
		;;
	*)
		printf 'Perintah tidak dikenal: %s\n' "$command" >&2
		exit 2
		;;
esac
