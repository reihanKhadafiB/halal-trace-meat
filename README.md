# HalalTrace

Purwarupa traceability batch daging halal dari RPH hingga ritel. Repository ini memakai monorepo agar aplikasi web, API Go, chaincode Fabric, dan konfigurasi jaringan dapat dikembangkan serta dijalankan dari satu tempat.

## Komponen

- `apps/web` — dashboard pelaku rantai pasok dan halaman verifikasi publik.
- `apps/api` — REST API Go; saat ini menyediakan endpoint health dan menjadi batas integrasi web dengan Fabric/IPFS.
- `chaincode/halal-meat` — aturan siklus hidup batch dan perpindahan antar organisasi.
- `network` — Kubo IPFS lokal dan catatan setup Fabric untuk pengembangan.
- `docs` — keputusan desain dan dokumentasi sistem.

## Aktor jaringan awal

1. `RPHMSP` mendaftarkan batch dan memulai pengiriman.
2. `AUDITORMSP` memverifikasi data penyembelihan serta sertifikat.
3. `DISTRIBUTORMSP` menerima batch dari RPH dan meneruskannya.
4. `RETAILMSP` menerima batch akhir untuk dijual.
5. Konsumen membaca halaman QR publik; konsumen tidak menjadi organisasi Fabric.

Nama MSP tersebut adalah nilai konfigurasi awal untuk jaringan lokal. Sistem hanya membuktikan aturan atas catatan digital, bukan memeriksa daging secara fisik.

## Menjalankan komponen

Frontend:

```bash
npm install
npm run dev:web
```

API Go:

```bash
cd apps/api
go run ./cmd/server
```

Health endpoint tersedia di `http://localhost:8080/healthz`.

API menerima unggahan dokumen lewat `POST /api/v1/documents` sebagai `multipart/form-data` dengan field `file`. Maksimum 10 MiB; format PDF, JPEG, dan PNG. Respons sukses berisi CID Kubo. Untuk uji manual, jalankan Kubo dan API, lalu kirim berkas yang memang boleh disimpan pada node IPFS.

IPFS lokal:

```bash
docker compose -f network/compose.yaml up -d
```

## Status pengembangan

Tahap awal mencakup kerangka UI, health endpoint API, aturan bisnis chaincode, dan node IPFS lokal. Integrasi Fabric Gateway, autentikasi pengguna, unggah IPFS melalui API, jaringan Fabric lokal, serta koneksi UI ke API akan ditambahkan bertahap.

