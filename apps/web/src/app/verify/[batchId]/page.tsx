import Link from "next/link";
import { notFound } from "next/navigation";

const timeline = [
  { title: "Penyembelihan & pendaftaran", actor: "RPH Al-Barokah", date: "08 Des 2026 · 06.30" },
  { title: "Pemeriksaan dokumen", actor: "Auditor", date: "08 Des 2026 · 09.15" },
  { title: "Diterima distributor", actor: "CV Sejuk Sentosa", date: "09 Des 2026 · 07.50" },
  { title: "Diterima titik ritel", actor: "Pasar Tani Jaya", date: "09 Des 2026 · 10.42" },
];

export default async function VerifyBatch({ params }: { params: Promise<{ batchId: string }> }) {
  const { batchId } = await params;
  if (batchId !== "BTH-26-0148") notFound();
  return (
    <main className="verify-page">
      <header className="verify-header"><Link href="/" className="brand"><span className="brand-mark">H</span><span>HalalTrace</span></Link><span>HASIL PEMINDAIAN QR</span></header>
      <div className="verify-content">
        <div className="verify-heading"><p className="eyebrow">INFORMASI PRODUK</p><h1>Perjalanan produk</h1><p>Asal dan perpindahan batch yang tercatat.</p></div>
        <section className="verify-summary">
          <p className="eyebrow">DAGING SAPI SEGAR</p><h2>{batchId}</h2>
          <span className="status status-green">Dokumen cocok</span>
          <div className="summary-stats"><div><small>Berat batch</small><strong>245 kg</strong></div><div><small>Terakhir diperbarui</small><strong>09 Des 2026 · 10.42</strong></div></div>
        </section>
        <section className="verify-timeline"><h2>Riwayat rantai pasok</h2><p>Peristiwa yang dicatat oleh organisasi terkait.</p>
          <ol>{timeline.map((event, index) => <li key={event.title} className={index === timeline.length - 1 ? "current" : ""}><span className="timeline-marker"/><div><strong>{event.title}</strong><span>{event.actor} · {event.date}</span></div></li>)}</ol>
        </section>
        <section className="public-note"><strong>Tentang informasi ini</strong><p>Halaman ini menampilkan catatan yang disimpan oleh pelaku rantai pasok. Periksa sertifikat kepada penerbit yang berwenang.</p></section>
      </div>
    </main>
  );
}

