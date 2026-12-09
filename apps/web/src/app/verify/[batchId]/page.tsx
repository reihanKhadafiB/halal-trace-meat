import Link from "next/link";
import { notFound } from "next/navigation";
import ShareQR from "@/components/share-qr";
import { API_BASE, BatchHistoryRecord, MeatBatch, actorName, formatDate, formatWeight, statusNames } from "@/lib/halaltrace";

async function fetchJSON<T>(path: string): Promise<{ data?: T; status: number }> {
  try {
    const response = await fetch(`${API_BASE}${path}`, { cache: "no-store" });
    if (!response.ok) return { status: response.status };
    return { data: await response.json() as T, status: response.status };
  } catch {
    return { status: 503 };
  }
}

export default async function VerifyBatch({ params }: { params: Promise<{ batchId: string }> }) {
  const { batchId } = await params;
  const encodedID = encodeURIComponent(batchId);
  const batchResult = await fetchJSON<MeatBatch>(`/api/v1/batches/${encodedID}`);
  if (batchResult.status === 404) notFound();
  if (!batchResult.data) {
    return <main className="verify-page"><VerifyHeader /><div className="verify-content"><section className="panel connection-error"><span className="status status-amber">Data belum tersedia</span><h1>Belum dapat memuat batch</h1><p>API atau jaringan Fabric tidak dapat dijangkau. Coba muat ulang setelah layanan aktif.</p><a className="primary-button" href={`/verify/${encodedID}`}>Coba lagi</a></section></div></main>;
  }
  const batch = batchResult.data;
  const historyResult = await fetchJSON<BatchHistoryRecord[]>(`/api/v1/batches/${encodedID}/history`);
  const history = historyResult.data || [];
  const gateway = process.env.NEXT_PUBLIC_IPFS_GATEWAY_URL || "http://localhost:8081";
  return <main className="verify-page">
    <VerifyHeader />
    <div className="verify-content">
      <div className="verify-heading"><p className="eyebrow">INFORMASI PRODUK</p><h1>Perjalanan produk</h1><p>Catatan asal dan perpindahan yang direkam pelaku rantai pasok.</p></div>
      <section className="verify-summary">
        <p className="eyebrow">{batch.productName.toLocaleUpperCase("id-ID")}</p><h2>{batch.id}</h2>
        <span className={`status ${batch.status === "PENDING_AUDIT" ? "status-amber" : "status-green"}`}>{statusNames[batch.status] || batch.status}</span>
        <div className="summary-stats"><div><small>Berat batch</small><strong>{formatWeight(batch.weightGrams)}</strong></div><div><small>Spesies</small><strong>{batch.species}</strong></div><div><small>Pemilik saat ini</small><strong>{actorName(batch.currentOwnerMsp)}</strong></div></div>
        <div className="summary-stats"><div><small>RPH</small><strong>{batch.slaughterhouseId}</strong></div><div><small>Waktu penyembelihan</small><strong>{formatDate(batch.slaughteredAt)}</strong></div><div><small>Diperbarui</small><strong>{formatDate(batch.updatedAt)}</strong></div></div>
      </section>
      <section className="verify-timeline"><h2>Riwayat rantai pasok</h2><p>Peristiwa dari transaksi yang tercatat di ledger Fabric.</p>
        {history.length > 0 ? <ol>{history.map((record, index) => <li key={record.transactionId || `${record.timestamp}-${index}`}><span className="timeline-marker"/><div><strong>{eventTitle(record)}</strong><span>{actorName(record.event?.actorMsp || record.ownerMsp)} · {formatDate(record.timestamp)}</span>{record.event?.note && <span>Catatan: {record.event.note}</span>}<small className="transaction-id">Tx {record.transactionId}</small></div></li>)}</ol> : <p className="empty-state">Riwayat belum tersedia dari peer.</p>}
      </section>
      <section className="certificate-card"><div><p className="eyebrow">SERTIFIKAT HALAL</p><strong>{batch.halalCertificateId}</strong><span>Berlaku sampai {formatDate(batch.certificateExpiresAt)}</span></div><a className="secondary-button" href={`${gateway.replace(/\/$/, "")}/ipfs/${encodeURIComponent(batch.certificateCid)}`} target="_blank" rel="noreferrer">Buka dokumen ↗</a></section>
      <ShareQR />
      <section className="public-note"><strong>Catatan verifikasi</strong><p>Informasi ini menunjukkan catatan yang disimpan organisasi di jaringan. QR dan ledger tidak dengan sendirinya membuktikan kondisi fisik produk atau keabsahan sertifikat dari penerbit.</p></section>
    </div>
  </main>;
}

function VerifyHeader() { return <header className="verify-header"><Link href="/" className="brand"><span className="brand-mark">H</span><span>HalalTrace</span></Link><span>VERIFIKASI PUBLIK</span></header>; }

function eventTitle(record: BatchHistoryRecord) {
  const event = record.event?.type || record.status;
  return ({ BATCH_CREATED: "Batch didaftarkan oleh RPH", BATCH_VERIFIED: "Dokumen dan batch disetujui auditor", TRANSFER_INITIATED: "Pengiriman dimulai", TRANSFER_ACCEPTED: "Batch diterima organisasi tujuan" } as Record<string, string>)[event] || statusNames[record.status] || event;
}
