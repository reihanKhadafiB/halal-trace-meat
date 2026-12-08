import Link from "next/link";

const batches = [
  { id: "BTH-26-0148", product: "Daging sapi segar", actor: "RPH Al-Barokah", date: "09 Des 2026", status: "Terverifikasi", weight: "245 kg", tone: "green" },
  { id: "BTH-26-0147", product: "Karkas sapi", actor: "CV Sejuk Sentosa", date: "09 Des 2026", status: "Dalam kirim", weight: "180 kg", tone: "blue" },
  { id: "BTH-26-0146", product: "Daging sapi segar", actor: "RPH Al-Barokah", date: "08 Des 2026", status: "Menunggu audit", weight: "320 kg", tone: "amber" },
  { id: "BTH-26-0145", product: "Daging sapi segar", actor: "Pasar Tani Jaya", date: "08 Des 2026", status: "Terverifikasi", weight: "210 kg", tone: "green" },
];

const navigation = ["Ringkasan", "Data Batch", "Perpindahan", "Verifikasi Auditor", "Dokumen", "Analitik"];

function Status({ children, tone = "green" }: { children: React.ReactNode; tone?: string }) {
  return <span className={`status status-${tone}`}>{children}</span>;
}

function Metric({ label, value, note }: { label: string; value: string; note: string }) {
  return <article className="metric-card"><p className="eyebrow">{label}</p><strong>{value}</strong><span>{note}</span></article>;
}

export default function Dashboard() {
  return (
    <main className="dashboard-shell">
      <aside className="sidebar">
        <div className="brand"><span className="brand-mark">H</span><span>HalalTrace</span></div>
        <p className="side-caption">RANTAI PASOK TERLACAK</p>
        <p className="side-label">MENU UTAMA</p>
        <nav>{navigation.map((item, i) => <a key={item} className={i === 0 ? "nav-link active" : "nav-link"} href="#">{item}</a>)}</nav>
        <div className="profile"><span className="avatar">RK</span><div><strong>Reihan Khadafi</strong><small>Administrator RPH</small></div></div>
      </aside>

      <section className="workspace">
        <header className="topbar">
          <div><strong>RPH Al-Barokah</strong><span className="environment">Lingkungan simulasi</span></div>
          <div className="topbar-right"><div className="search-box">Cari batch atau dokumen</div><span className="notification">Notifikasi</span><span className="avatar">RK</span></div>
        </header>

        <div className="content">
          <div className="page-heading">
            <div><h1>Selamat pagi, Reihan</h1><p>Pantau batch, sertifikat, dan aktivitas rantai pasok.</p></div>
            <button className="primary-button">Buat batch <span aria-hidden="true">＋</span></button>
          </div>

          <section className="metrics" aria-label="Ringkasan batch">
            <Metric label="Batch aktif" value="128" note="+ 12 dari minggu lalu" />
            <Metric label="Menunggu verifikasi" value="08" note="3 perlu ditinjau hari ini" />
            <Metric label="Dalam pengiriman" value="24" note="Di 6 titik distribusi" />
            <Metric label="Dokumen valid" value="96%" note="2 sertifikat akan berakhir" />
          </section>

          <section className="overview-grid">
            <article className="panel flow-panel">
              <div className="panel-heading"><div><h2>Alur batch minggu ini</h2><p>Jumlah batch pada setiap tahap</p></div><span className="period">7 hari terakhir</span></div>
              <div className="flow-grid">
                <Flow label="RPH" value="64" width="100%" />
                <Flow label="Ritel" value="35" width="68%" />
                <Flow label="Distributor" value="48" width="78%" />
                <Flow label="Selesai" value="29" width="55%" />
              </div>
            </article>
            <article className="panel certificate-panel">
              <h2>Status sertifikat RPH</h2>
              <Status>Aktif · sampai 18 Mar 2027</Status>
              <div className="certificate-meta"><small>Nomor sertifikat</small><strong>ID33110000081234567</strong></div>
              <p className="verified-copy"><span className="check-dot">✓</span>Berkas cocok dengan catatan digital</p>
            </article>
          </section>

          <section className="panel table-panel">
            <div className="panel-heading"><div><h2>Batch terbaru</h2><p>Aktivitas terbaru dari jaringan rantai pasok</p></div><a className="text-link" href="#">Lihat semua batch <span aria-hidden="true">→</span></a></div>
            <div className="table-wrap"><table><thead><tr><th>ID Batch</th><th>Produk</th><th>Aktor terakhir</th><th>Tanggal</th><th>Status</th><th>Berat</th></tr></thead><tbody>
              {batches.map(batch => <tr key={batch.id}><td className="batch-id"><Link href={`/verify/${batch.id}`}>{batch.id}</Link></td><td>{batch.product}</td><td>{batch.actor}</td><td>{batch.date}</td><td><Status tone={batch.tone}>{batch.status}</Status></td><td>{batch.weight}</td></tr>)}
            </tbody></table></div>
          </section>
          <p className="prototype-note">Data pada dashboard ini adalah data simulasi untuk purwarupa.</p>
        </div>
      </section>
    </main>
  );
}

function Flow({ label, value, width }: { label: string; value: string; width: string }) {
  return <div className="flow-item"><div className="flow-label"><span>{label}</span><strong>{value}</strong></div><div className="flow-track"><span style={{ width }} /></div></div>;
}

