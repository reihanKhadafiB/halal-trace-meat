# HalalTrace

Purwarupa traceability batch daging halal dari RPH hingga ritel. Repository ini memakai monorepo agar aplikasi web, API Go, chaincode Fabric, dan konfigurasi jaringan dapat dikembangkan serta dijalankan dari satu tempat.

## Komponen

- `apps/web` — dashboard pelaku rantai pasok dan halaman verifikasi publik.
- `apps/api` — REST API Go dengan health check dan unggah dokumen IPFS; integrasi Fabric Gateway menyusul.
- `chaincode/halal-meat` — aturan siklus hidup batch dan perpindahan antar organisasi.
- `network` — Kubo IPFS lokal dan catatan setup Fabric untuk pengembangan.
- `docs` — keputusan desain dan dokumentasi sistem.

## Aktor jaringan awal

1. `Org1MSP` (peran RPH) mendaftarkan batch dan memulai pengiriman.
2. `Org2MSP` (peran auditor) memverifikasi data penyembelihan serta sertifikat.
3. `Org3MSP` (peran distributor) menerima batch dari RPH dan meneruskannya.
4. `Org4MSP` (peran ritel) menerima batch akhir untuk dijual.
5. Konsumen membaca halaman QR publik; konsumen tidak menjadi organisasi Fabric.

ID `Org1MSP` sampai `Org4MSP` dipakai pada test-network lokal dan dipetakan ke empat peran di atas. Sistem hanya membuktikan aturan atas catatan digital, bukan memeriksa daging secara fisik.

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

Menyalakan jaringan Fabric lokal:

```bash
bash network/fabric/test-network.sh up
```

Pada setup awal, tambahkan peer Org3 dan Org4. Setelah itu deploy chaincode dengan `bash network/fabric/test-network.sh deploy-chaincode`. Detail dan batas lingkungan ada di [panduan Fabric](network/fabric/README.md).

## Status pengembangan

Jaringan lokal empat organisasi sudah berjalan pada channel `halaltrace`. Chaincode `halal-meat` versi 1.0 sequence 1 sudah di-commit dengan endorsement dari peer organisasi mana pun. Integrasi Fabric Gateway, autentikasi pengguna, dan koneksi UI ke API belum dilakukan.

