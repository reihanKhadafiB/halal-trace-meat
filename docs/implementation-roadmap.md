# Rencana penyelesaian HalalTrace

Tujuan rencana ini adalah menghasilkan MVP traceability yang bisa dijalankan lokal dari pencatatan batch sampai publik memindai QR. Implementasi produksi masih memerlukan organisasi nyata, identitas CA, kebijakan endorsement, hosting, dan peninjauan keamanan.

## Tahap dan kriteria selesai

1. **Fondasi ledger** — aturan siklus hidup batch konsisten; query batch, riwayat, dan daftar batch tersedia.
2. **API dan akses organisasi** — query publik; aksi tulis memakai token backend per peran dan sertifikat Fabric organisasi yang cocok; validasi input serta error HTTP jelas.
3. **Frontend operasional** — dashboard memakai ledger; RPH membuat batch, auditor menyetujui, pemilik mengirim, tujuan menerima; kontrol berubah sesuai aktor.
4. **Verifikasi publik dan QR** — halaman batch mengambil data sungguhan, menampilkan riwayat dan QR yang dapat dipindai.
5. **Berkas/IPFS** — sertifikat diunggah, CID direferensikan saat membuat batch, tautan berkas dapat dibuka bila IPFS tersedia.
6. **Pengembangan lokal** — konfigurasi dan perintah untuk Fabric, API, Kubo, dan web terdokumentasi; status layanan dapat diperiksa.
7. **Penerimaan** — compile/build, lint/static checks yang tersedia, alur integrasi lokal yang berjalan; batas dan langkah deployment dicatat.

## Status penyelesaian MVP

- **Selesai:** chaincode query daftar batch, detail, dan riwayat; versi `1.1`, sequence `2` telah di-commit pada channel lokal `halaltrace` dengan persetujuan empat MSP.
- **Selesai:** API memuat empat signing identity server-side, memetakan token bearer ke organisasi, dan menyediakan endpoint query, upload, pembuatan batch, persetujuan auditor, transfer, serta penerimaan.
- **Selesai:** dashboard membaca ledger, menyediakan input token per role, form batch beserta upload sertifikat, serta kontrol aksi sesuai status/peran.
- **Selesai:** halaman publik membaca detail dan riwayat ledger, membuat QR lokal, serta menautkan dokumen lewat gateway Kubo.
- **Selesai:** panduan start lokal, konfigurasi role, endpoint, dan upgrade chaincode tersedia. Endpoint list dibaca melalui API setelah upgrade; smoke check mengonfirmasi liveness, daftar kosong, 404, serta penolakan request tanpa token.
- Build API/chaincode/web dan lint web berhasil. Pemeriksaan ini tidak menulis batch demonstrasi ke ledger.

MVP lokal tidak mencakup autentikasi produksi/SSO, TLS dan deployment server, kredensial CA organisasi nyata, tata kelola endorsement lintas organisasi, atau audit keamanan sebelum digunakan pada rantai pasok nyata.
