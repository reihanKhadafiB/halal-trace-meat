# Arsitektur Awal

```text
Browser (Next.js)
       │ HTTPS / REST
       ▼
Go API ───── Fabric Gateway ───── Hyperledger Fabric
  │                                  ├─ Org1MSP (RPH)
  └──────── Kubo IPFS                ├─ Org2MSP (Auditor)
                                     ├─ Org3MSP (Distributor)
                                     └─ Org4MSP (Ritel)
```

API menjadi satu-satunya jalur aplikasi web menuju Fabric dan IPFS. Kredensial organisasi Fabric tidak dikirim ke browser. API menyediakan query daftar/detail/riwayat melalui Fabric Gateway. Aksi tulis memakai bearer token per organisasi untuk memilih signing identity server-side; chaincode tetap menjadi otoritas validasi MSP dan transisi status. UI publik hanya membaca data ledger, sedangkan dashboard operasional memakai token API simulasi lokal.

Pada pengembangan lokal, Kubo dijalankan melalui `network/compose.yaml`; port API Kubo hanya dipetakan ke loopback. Test-network Fabric lokal memakai empat peer dengan MSP ID upstream dan role mapping yang dijelaskan dalam `network/fabric/README.md`.

## Siklus batch MVP

`PENDING_AUDIT → VERIFIED → IN_TRANSIT → RECEIVED → IN_TRANSIT → RETAIL`

- RPH membuat batch dengan referensi CID dokumen.
- Auditor memverifikasi batch; batch dengan sertifikat kedaluwarsa ditolak.
- Pemilik batch mengusulkan transfer ke organisasi berikutnya.
- Organisasi tujuan menerima transfer.
- Penerimaan oleh ritel menandai batch siap tampil sebagai riwayat publik.

Setiap perubahan status menjadi transaksi baru. Riwayat audit Fabric menjadi sumber urutan peristiwa; chaincode juga menyimpan ringkasan peristiwa pada state batch agar query detail tetap sederhana.

## Batas kepercayaan

Ledger menjaga konsistensi catatan yang disetujui jaringan. Ledger tidak memastikan bahwa pernyataan awal benar atau bahwa isi batch fisik cocok dengan catatan. CID dipakai untuk mendeteksi perbedaan berkas; ketersediaan berkas tetap bergantung pada node IPFS yang menyimpannya.

