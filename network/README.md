# Lingkungan lokal

`compose.yaml` menjalankan satu node Kubo untuk pengembangan. Data node disimpan pada Docker volume agar tetap ada setelah container dihentikan.

## Menjalankan Kubo

Dari root repository:

```bash
docker compose -f network/compose.yaml up -d
```

Endpoint lokal:

- API untuk aplikasi backend: `http://127.0.0.1:5001`
- Gateway baca berkas: `http://127.0.0.1:8081`
- Swarm P2P: port `4001`

Kredensial atau API Kubo tidak boleh dipanggil langsung dari browser. Nanti API Go menjadi perantara untuk unggah dan pengambilan metadata berkas. Port API dan gateway dipetakan ke loopback host agar tidak terbuka ke jaringan luar.

API Go menyediakan `POST /api/v1/documents` dengan multipart field `file`. Maksimum berkas 10 MiB dan format yang diterima PDF, JPEG, serta PNG. Respons sukses mengembalikan CID, nama, ukuran, dan tipe konten.

## Batas penggunaan

Node ini hanya untuk pengembangan lokal. Satu node tidak memberi redundansi atau ketersediaan berkas; produksi memerlukan strategi pinning dan penyimpanan pada beberapa node. Berkas sertifikat berisi data pribadi harus diminimalkan atau disamarkan sebelum disimpan. Ledger sebaiknya menyimpan CID dan metadata minimum, bukan salinan berkas.

## Hyperledger Fabric

Panduan setup dan wrapper Fabric ada di [`fabric/README.md`](fabric/README.md). Baseline test-network resmi sudah aktif dengan channel `halaltrace` dan dua organisasi upstream. Jaringan ini belum mewakili RPH, auditor, distributor, dan ritel. Jangan deploy alur bisnis HalalTrace ke baseline itu sebelum MSP empat organisasi dan kebijakan endorsement disiapkan. Test-network juga bukan template deployment produksi.
