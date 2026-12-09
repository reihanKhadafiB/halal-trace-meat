# Hyperledger Fabric lokal

## Baseline pengembangan

Fabric test-network resmi membantu menjalankan peer, orderer, CA, dan channel lokal dengan Docker. Upstream menyediakan dua organisasi; wrapper lokal menambahkan Org3 dan membuat helper Org4 mengikuti pola resmi.

Chaincode HalalTrace memeriksa identitas MSP organisasi. Pada test-network lokal, ID upstream dipetakan berdasarkan urutan: `Org1MSP` untuk RPH, `Org2MSP` untuk auditor, `Org3MSP` untuk distributor, dan `Org4MSP` untuk ritel. Mapping ini khusus lingkungan pengembangan; deployment di luar test-network perlu mengonfigurasi ID MSP organisasi sebenarnya.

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
bash network/fabric/test-network.sh up
bash network/fabric/test-network.sh add-org3
bash network/fabric/test-network.sh add-org4
bash network/fabric/test-network.sh deploy-chaincode
```

Versi `2.5.16` mengikuti versi default yang dicantumkan dokumentasi instalasi Fabric saat setup ini ditulis. Test-network adalah lingkungan edukasi/pengembangan, bukan konfigurasi produksi. Baseline jaringan pengembangan memakai empat peer pada channel `halaltrace`. Setelah perubahan chaincode, `deploy-chaincode.sh` mendeteksi definisi aktif dan menaikkan versi/sequence secara otomatis; untuk channel baru urutannya dimulai dari `1.0`/`1`.

Untuk menghentikan container jaringan:

```bash
bash network/fabric/test-network.sh down
```

Wrapper menjalankan `network.sh up createChannel -ca` dengan channel `halaltrace`. Nama direktori sampel dan channel bisa diubah melalui `FABRIC_SAMPLES_DIR` serta `FABRIC_CHANNEL`.

## Role mapping lokal

Test-network lokal memetakan empat organisasi upstream ke peran sistem:

| Organisasi | MSP ID | Tanggung jawab |
| --- | --- | --- |
| Rumah potong hewan | `Org1MSP` | Membuat batch dan mengirim ke distributor |
| Auditor | `Org2MSP` | Memeriksa dokumen dan mengesahkan batch |
| Distributor | `Org3MSP` | Menerima dan meneruskan batch |
| Ritel | `Org4MSP` | Menerima batch akhir |

Konsumen hanya membaca halaman verifikasi publik melalui API. CA test-network membuat identitas peer dan admin untuk pengembangan. Endorsement chaincode saat ini `OR` antar empat peer; kebijakan organisasi untuk deployment final perlu ditinjau terpisah.

Deploy ulang chaincode setelah perubahan dengan `bash network/fabric/test-network.sh deploy-chaincode`. Script menaikkan sequence dari definisi aktif; versi dan sequence tetap dapat ditetapkan eksplisit melalui `CHAINCODE_VERSION` dan `CHAINCODE_SEQUENCE`.

`fabric-contract-api-go/v2` versi `2.2.4` meminta Go `1.26.7`. Image builder Fabric yang terpasang berisi Go `1.26.4` dengan `GOTOOLCHAIN=auto`, sehingga build pertama dapat mengunduh toolchain `1.26.7` dari Go module proxy. Host pengembangan menggunakan Go `1.26.11`.

API Go memuat signing identity Org1 sampai Org4 secara terpisah untuk aksi organisasi. Endpoint peer/TLS dibagikan, sedangkan sertifikat, key directory, dan token dipetakan per role pada `apps/api/.env.example`. Path pengguna Org3/Org4 di test-network memakai nama file sertifikat `User1@orgN.example.com-cert.pem`.
