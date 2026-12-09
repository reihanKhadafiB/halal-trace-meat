# HalalTrace

Purwarupa traceability batch daging halal dari RPH sampai ritel. Repository ini memakai monorepo untuk aplikasi Next.js, REST API Go, chaincode Hyperledger Fabric, dan konfigurasi jaringan lokal.

## Aktor dan batas sistem

1. `Org1MSP` (RPH) mendaftarkan batch dan mengirimkannya ke distributor.
2. `Org2MSP` (auditor) memeriksa serta menyetujui catatan batch.
3. `Org3MSP` (distributor) menerima batch dan mengirimkannya ke ritel.
4. `Org4MSP` (ritel) menerima batch akhir.
5. Konsumen memindai QR untuk membaca informasi publik, tanpa identitas Fabric.

Ledger membuktikan urutan catatan yang disetujui jaringan; ledger tidak memeriksa kondisi daging fisik atau menerbitkan sertifikat halal.

## Menjalankan lingkungan lokal

Prasyarat: Go `1.26.7+`, Node.js yang didukung Next.js 16, npm, Docker, dan Fabric samples/binaries. Detail instalasi dan troubleshooting Fabric ada di [panduan jaringan](network/fabric/README.md).

### 1. Fabric dan chaincode

```bash
bash network/fabric/test-network.sh up
bash network/fabric/test-network.sh add-org3
bash network/fabric/test-network.sh add-org4
bash network/fabric/test-network.sh deploy-chaincode
```

Perintah deploy mendeteksi sequence yang sudah ter-commit lalu menaikkan versi/sequence untuk upgrade. Pada channel baru, deploy dimulai dari versi `1.0`, sequence `1`.

### 2. Kubo IPFS

```bash
docker compose -f network/compose.yaml up -d
```

### 3. API Go

```bash
cd apps/api
cp .env.example .env
# Untuk penggunaan bersama, ganti semua API_TOKEN_* dengan secret acak yang berbeda.
set -a
source .env
set +a
go run ./cmd/server
```

API memakai sertifikat penandatanganan server-side. Jangan kirim private key Fabric ke browser. Token API contoh hanya untuk eksperimen lokal dan harus diganti sebelum layanan dibagikan.

### 4. Frontend

Dari root repository:

```bash
cp apps/web/.env.local.example apps/web/.env.local
npm install
npm run dev:web
```

Buka `http://localhost:3000`. Dashboard membaca daftar batch dari ledger. Untuk aksi operasional, pilih peran dan masukkan token yang cocok dari `apps/api/.env`. Form pendaftaran juga mengunggah sertifikat ke IPFS terlebih dahulu. Halaman QR publik tersedia lewat tautan detail tiap batch.

## API

Semua respons ledger menggunakan JSON.

| Metode | Endpoint | Akses | Fungsi |
| --- | --- | --- | --- |
| `GET` | `/healthz` | Publik | Liveness API |
| `GET` | `/api/v1/batches` | Publik | Daftar batch untuk dashboard |
| `GET` | `/api/v1/batches/{batchID}` | Publik | Detail batch |
| `GET` | `/api/v1/batches/{batchID}/history` | Publik | Riwayat ledger |
| `POST` | `/api/v1/documents` | Bearer token organisasi | Unggah PDF/JPEG/PNG, maksimum 10 MiB, field multipart `file` |
| `POST` | `/api/v1/batches` | RPH | Daftarkan batch dengan `certificateCid` hasil upload |
| `POST` | `/api/v1/batches/{batchID}/approve` | Auditor | Setujui batch, body `{"note":"..."}` |
| `POST` | `/api/v1/batches/{batchID}/transfer` | RPH/Distributor | Mulai pengiriman, body `{"shipmentId":"..."}`; tujuan ditentukan server dari peran |
| `POST` | `/api/v1/batches/{batchID}/accept` | Distributor/Ritel | Terima batch yang ditujukan ke organisasi pemanggil |

Aksi tulis memerlukan `Authorization: Bearer <API_TOKEN_ROLE>`. API memilih sertifikat Fabric berdasarkan token, lalu chaincode tetap memvalidasi MSP dan status batch. Token statis ini adalah autentikasi prototipe; deployment nyata perlu login/identity provider, rotasi secret, TLS, dan pengelolaan kredensial yang sesuai.

## Alur batch

`PENDING_AUDIT → VERIFIED → IN_TRANSIT → RECEIVED → IN_TRANSIT → RETAIL`

RPH mendaftarkan batch dan CID sertifikat; auditor menyetujui; pemilik mengirim ke organisasi berikutnya; organisasi tujuan menerima. Halaman publik menampilkan detail serta riwayat transaksi dan QR.

## Tahapan dan batas MVP

Status terperinci dicatat di [rencana implementasi](docs/implementation-roadmap.md). MVP ini ditujukan untuk demonstrasi/penelitian lokal. Empat identitas dan endorsement policy pada test-network bukan konfigurasi produksi.
