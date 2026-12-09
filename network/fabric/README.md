# Hyperledger Fabric lokal

## Baseline pengembangan

Fabric test-network resmi membantu menjalankan peer, orderer, CA, dan channel lokal dengan Docker. Baseline upstream ini berisi dua organisasi (`Org1MSP` dan `Org2MSP`), jadi dipakai hanya untuk mempelajari operasi jaringan.

Chaincode HalalTrace menetapkan identitas empat organisasi (`RPHMSP`, `AUDITORMSP`, `DISTRIBUTORMSP`, `RETAILMSP`). Karena itu, jangan deploy dan menganggap alur transaksi HalalTrace berfungsi di baseline dua organisasi. Langkah berikutnya setelah runtime dasar adalah menambah dua organisasi dan menyelaraskan MSP/channel policy sebelum deploy chaincode.

## Instalasi sampel dan tools

Perintah resmi memasang Docker images Fabric, binaries CLI, serta repository `fabric-samples`. Proses ini mengunduh beberapa komponen dan membutuhkan ruang disk.

Unduh skrip instalasi resmi ke direktori kerja repository, kemudian jalankan dari root repository. Cara ini menempatkan sampel dan binary di dalam folder `fabric-samples/`:

```bash
mkdir -p network/fabric-tools
curl -fsSL https://raw.githubusercontent.com/hyperledger/fabric/main/scripts/install-fabric.sh -o network/fabric-tools/install-fabric.sh
chmod +x network/fabric-tools/install-fabric.sh
./network/fabric-tools/install-fabric.sh --fabric-version 2.5.16 docker samples binary
```

Sampel akan tersedia di `fabric-samples/` pada root repository. Jalankan wrapper dengan lokasi tersebut:

```bash
cd ../..
bash network/fabric/test-network.sh up
```

Versi `2.5.16` mengikuti versi default yang dicantumkan dokumentasi instalasi Fabric saat setup ini ditulis. Test-network adalah lingkungan edukasi/pengembangan, bukan konfigurasi produksi. Test-network saat ini sudah dijalankan dan channel `halaltrace` sudah dibuat pada mesin pengembangan ini.

Untuk menghentikan container jaringan:

```bash
bash network/fabric/test-network.sh down
```

Wrapper menjalankan `network.sh up createChannel -ca` dengan channel `halaltrace`. Nama direktori sampel dan channel bisa diubah melalui `FABRIC_SAMPLES_DIR` serta `FABRIC_CHANNEL`.

## Rancangan target HalalTrace

Jaringan final harus punya empat peer organization dan identitas MSP yang dipakai chaincode:

| Organisasi | MSP ID | Tanggung jawab |
| --- | --- | --- |
| Rumah potong hewan | `RPHMSP` | Membuat batch dan mengirim ke distributor |
| Auditor | `AUDITORMSP` | Memeriksa dokumen dan mengesahkan batch |
| Distributor | `DISTRIBUTORMSP` | Menerima dan meneruskan batch |
| Ritel | `RETAILMSP` | Menerima batch akhir |

Konsumen hanya membaca halaman verifikasi publik melalui API. Endorsement policy, certificate authority, dan identitas pengguna aplikasi akan dibahas sebelum jaringan empat organisasi dijalankan. CA diperlukan untuk mengelola identitas organisasi dan koneksi aplikasi; sertifikat test-network hanya untuk pengembangan.
