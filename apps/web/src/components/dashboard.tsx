"use client";

import Link from "next/link";
import { FormEvent, useCallback, useEffect, useMemo, useState, useSyncExternalStore } from "react";
import { API_BASE, MeatBatch, actorName, formatDate, formatWeight, roleNames, statusNames } from "@/lib/halaltrace";

const roleChoices = ["rph", "auditor", "distributor", "retail"];

export default function Dashboard() {
  const [batches, setBatches] = useState<MeatBatch[]>([]);
  const role = useSyncExternalStore(subscribeRole, readStoredRole, () => "rph");
  const token = useSyncExternalStore(subscribeToken, () => readStoredToken(role), () => "");
  const [search, setSearch] = useState("");
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const [busy, setBusy] = useState(false);
  const [showCreate, setShowCreate] = useState(false);

  const loadBatches = useCallback(async () => {
    setLoading(true);
    try {
      const data = await queryBatches();
      setBatches(data);
      setError("");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Data ledger tidak dapat dimuat.");
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    let active = true;
    queryBatches().then((data) => {
      if (active) { setBatches(data); setError(""); }
    }).catch((err: unknown) => {
      if (active) setError(err instanceof Error ? err.message : "Data ledger tidak dapat dimuat.");
    }).finally(() => {
      if (active) setLoading(false);
    });
    return () => { active = false; };
  }, []);

  const filtered = useMemo(() => {
    const needle = search.trim().toLowerCase();
    return [...batches]
      .sort((a, b) => b.updatedAt.localeCompare(a.updatedAt))
      .filter((batch) => !needle || `${batch.id} ${batch.productName} ${batch.status}`.toLowerCase().includes(needle));
  }, [batches, search]);

  const count = (status: string) => batches.filter((batch) => batch.status === status).length;

  function changeRole(nextRole: string) {
    sessionStorage.setItem("halaltrace.role", nextRole);
    window.dispatchEvent(new Event("halaltrace-role-change"));
    setNotice("");
  }

  function saveToken(value: string) {
    if (value) sessionStorage.setItem(`halaltrace.token.${role}`, value);
    else sessionStorage.removeItem(`halaltrace.token.${role}`);
    window.dispatchEvent(new Event("halaltrace-token-change"));
  }

  async function post(path: string, body?: unknown, file?: File) {
    if (!token) throw new Error("Masukkan token API untuk peran yang dipilih.");
    let response: Response;
    if (file) {
      const form = new FormData();
      form.append("file", file);
      response = await fetch(`${API_BASE}${path}`, { method: "POST", headers: { Authorization: `Bearer ${token}` }, body: form });
    } else {
      response = await fetch(`${API_BASE}${path}`, {
        method: "POST",
        headers: { Authorization: `Bearer ${token}`, "Content-Type": "application/json" },
        body: JSON.stringify(body ?? {}),
      });
    }
    const payload = await response.json().catch(() => ({}));
    if (!response.ok) throw new Error(payload.error || `Permintaan gagal (${response.status}).`);
    return payload;
  }

  async function createBatch(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setBusy(true); setError(""); setNotice("");
    const form = new FormData(event.currentTarget);
    try {
      const certificate = form.get("certificate") as File;
      if (!certificate || certificate.size === 0) throw new Error("Pilih berkas sertifikat halal.");
      const uploaded = await post("/api/v1/documents", undefined, certificate);
      const localDate = String(form.get("slaughteredAt"));
      const expiryDate = String(form.get("certificateExpiresAt"));
      const payload = {
        id: String(form.get("id")), productName: String(form.get("productName")), species: String(form.get("species")),
        weightGrams: Math.round(Number(form.get("weightKg")) * 1000), slaughteredAt: new Date(localDate).toISOString(),
        slaughterhouseId: String(form.get("slaughterhouseId")), halalCertificateId: String(form.get("halalCertificateId")),
        certificateExpiresAt: new Date(expiryDate).toISOString(), certificateCid: uploaded.cid,
      };
      await post("/api/v1/batches", payload);
      setNotice("Batch berhasil dikirim ke ledger. Status awal menunggu audit.");
      setShowCreate(false);
      await loadBatches();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Batch tidak dapat dibuat.");
    } finally { setBusy(false); }
  }

  async function performAction(batch: MeatBatch, action: "approve" | "transfer" | "accept") {
    let body: Record<string, string> = {};
    if (action === "approve") body = { note: window.prompt("Catatan pemeriksaan (opsional):") || "" };
    if (action === "transfer") {
      const shipmentId = window.prompt("Masukkan nomor pengiriman:");
      if (!shipmentId) return;
      body = { shipmentId };
    }
    setBusy(true); setError(""); setNotice("");
    try {
      const suffix = action === "transfer" ? "transfer" : action;
      await post(`/api/v1/batches/${encodeURIComponent(batch.id)}/${suffix}`, body);
      setNotice(`Aksi ${action} berhasil dikirim untuk ${batch.id}.`);
      await loadBatches();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Transaksi tidak berhasil.");
    } finally { setBusy(false); }
  }

  function actionFor(batch: MeatBatch) {
    if (role === "auditor" && batch.status === "PENDING_AUDIT") return <button className="small-action" disabled={busy} onClick={() => void performAction(batch, "approve")}>Setujui audit</button>;
    if (role === "rph" && batch.currentOwnerMsp === "Org1MSP" && ["VERIFIED", "RECEIVED"].includes(batch.status)) return <button className="small-action" disabled={busy} onClick={() => void performAction(batch, "transfer")}>Kirim ke distributor</button>;
    if (role === "distributor" && batch.currentOwnerMsp === "Org3MSP" && ["VERIFIED", "RECEIVED"].includes(batch.status)) return <button className="small-action" disabled={busy} onClick={() => void performAction(batch, "transfer")}>Kirim ke ritel</button>;
    if (role === "distributor" && batch.pendingTransfer?.toMsp === "Org3MSP") return <button className="small-action" disabled={busy} onClick={() => void performAction(batch, "accept")}>Terima batch</button>;
    if (role === "retail" && batch.pendingTransfer?.toMsp === "Org4MSP") return <button className="small-action" disabled={busy} onClick={() => void performAction(batch, "accept")}>Terima batch</button>;
    return <span className="muted-copy">—</span>;
  }

  return <main className="dashboard-shell">
    <aside className="sidebar">
      <Link href="/" className="brand"><span className="brand-mark">H</span><span>HalalTrace</span></Link>
      <p className="side-caption">RANTAI PASOK TERLACAK</p><p className="side-label">MENU UTAMA</p>
      <nav><a className="nav-link active" href="#ringkasan">Ringkasan</a><a className="nav-link" href="#batch">Data batch</a><a className="nav-link" href="#batch">Aktivitas ledger</a><Link className="nav-link" href="/">Verifikasi publik</Link></nav>
      <div className="profile"><span className="avatar">{role.slice(0, 2).toUpperCase()}</span><div><strong>{roleNames[role]}</strong><small>Identitas simulasi · {role}</small></div></div>
    </aside>
    <section className="workspace">
      <header className="topbar"><div><strong>HalalTrace</strong><span className="environment">Jaringan pengembangan · halaltrace</span></div><div className="topbar-right"><button className="refresh-button" onClick={() => void loadBatches()}>Muat ulang</button></div></header>
      <div className="content" id="ringkasan">
        <div className="page-heading"><div><h1>Traceability batch</h1><p>Catat dan telusuri perjalanan batch dari RPH sampai ritel.</p></div>{role === "rph" && <button className="primary-button" onClick={() => setShowCreate((value) => !value)}>{showCreate ? "Tutup formulir" : "Buat batch ＋"}</button>}</div>
        <section className="role-bar"><div><label htmlFor="role-select">Simulasi peran</label><select id="role-select" value={role} onChange={(event) => changeRole(event.target.value)}>{roleChoices.map((item) => <option key={item} value={item}>{roleNames[item]}</option>)}</select></div><div className="token-field"><label htmlFor="api-token">Token API peran</label><input id="api-token" type="password" autoComplete="off" value={token} onChange={(event) => saveToken(event.target.value)} placeholder="Masukkan token dari apps/api/.env" /></div><small>Kredensial Fabric tetap di server; token hanya disimpan di tab browser ini.</small></section>
        {error && <div className="alert alert-error" role="alert">{error}</div>}{notice && <div className="alert alert-success" role="status">{notice}</div>}
        {showCreate && role === "rph" && <section className="panel create-panel"><div className="panel-heading"><div><h2>Daftarkan batch baru</h2><p>Sertifikat diunggah ke IPFS; CID dicatat pada ledger.</p></div></div><form className="batch-form" onSubmit={createBatch}>
          <label>ID batch<input name="id" required placeholder="HT-2026-0001" /></label><label>Nama produk<input name="productName" required placeholder="Daging sapi segar" /></label><label>Spesies<input name="species" required defaultValue="Sapi" /></label><label>Berat (kg)<input name="weightKg" type="number" min="0.001" step="0.001" required /></label><label>Waktu penyembelihan<input name="slaughteredAt" type="datetime-local" required /></label><label>ID RPH<input name="slaughterhouseId" required placeholder="RPH-001" /></label><label>Nomor sertifikat halal<input name="halalCertificateId" required /></label><label>Berlaku sampai<input name="certificateExpiresAt" type="datetime-local" required /></label><label className="file-field">Berkas sertifikat (PDF/JPG/PNG)<input name="certificate" type="file" accept="application/pdf,image/jpeg,image/png" required /></label><div className="form-actions"><button className="primary-button" disabled={busy}>{busy ? "Mengirim…" : "Unggah & catat batch"}</button></div>
        </form></section>}
        <section className="metrics" aria-label="Ringkasan batch"><Metric label="Total batch" value={String(batches.length)} note="Data terkini dari ledger" /><Metric label="Menunggu audit" value={String(count("PENDING_AUDIT"))} note="Perlu pemeriksaan auditor" /><Metric label="Dalam pengiriman" value={String(count("IN_TRANSIT"))} note="Menunggu penerimaan tujuan" /><Metric label="Tiba di ritel" value={String(count("RETAIL"))} note="Dapat diverifikasi publik" /></section>
        <section className="overview-grid"><article className="panel flow-panel"><div className="panel-heading"><div><h2>Status siklus batch</h2><p>Jumlah berdasarkan status yang tercatat</p></div><span className="period">Ledger langsung</span></div><div className="flow-grid">{[["Menunggu audit", count("PENDING_AUDIT")], ["Terverifikasi", count("VERIFIED")], ["Dalam pengiriman", count("IN_TRANSIT")], ["Di ritel", count("RETAIL")]].map(([label, value]) => <Flow key={String(label)} label={String(label)} value={String(value)} max={Math.max(1, batches.length)} />)}</div></article><article className="panel certificate-panel"><h2>Alur peran</h2><p className="role-flow">RPH membuat batch → auditor mengesahkan → pemilik mengirim → organisasi tujuan menerima.</p><Status tone="blue">Setiap aksi ditandatangani identitas organisasi</Status><p className="role-hint">Token dan sertifikat tiap peran dikonfigurasi di backend. Chaincode tetap memvalidasi MSP dan urutan status.</p></article></section>
        <section className="panel table-panel" id="batch"><div className="panel-heading"><div><h2>Daftar batch</h2><p>{loading ? "Memuat data dari ledger…" : `${filtered.length} batch ditemukan`}</p></div><input className="search-input" aria-label="Cari batch" value={search} onChange={(event) => setSearch(event.target.value)} placeholder="Cari ID / nama produk" /></div><div className="table-wrap"><table><thead><tr><th>ID batch</th><th>Produk</th><th>Pemilik</th><th>Diperbarui</th><th>Status</th><th>Berat</th><th>Aksi</th></tr></thead><tbody>{filtered.map((batch) => <tr key={batch.id}><td className="batch-id"><Link href={`/verify/${encodeURIComponent(batch.id)}`}>{batch.id}</Link></td><td>{batch.productName}</td><td>{actorName(batch.currentOwnerMsp)}</td><td>{formatDate(batch.updatedAt)}</td><td><Status tone={toneFor(batch.status)}>{statusNames[batch.status] || batch.status}</Status></td><td>{formatWeight(batch.weightGrams)}</td><td className="actions-cell">{actionFor(batch)} <Link className="text-link" href={`/verify/${encodeURIComponent(batch.id)}`}>QR / detail</Link></td></tr>)}</tbody></table>{!loading && filtered.length === 0 && <p className="empty-state">{error ? "Sambungkan API dan jaringan Fabric untuk melihat batch." : "Belum ada batch pada ledger."}</p>}</div></section>
        <p className="prototype-note">Lingkungan pengembangan lokal. Data yang tampil berasal dari ledger Fabric; berkas sertifikat berada di IPFS.</p>
      </div>
    </section>
  </main>;
}

function subscribeRole(callback: () => void) {
  window.addEventListener("halaltrace-role-change", callback);
  return () => window.removeEventListener("halaltrace-role-change", callback);
}
function subscribeToken(callback: () => void) {
  window.addEventListener("halaltrace-token-change", callback);
  return () => window.removeEventListener("halaltrace-token-change", callback);
}
async function queryBatches(): Promise<MeatBatch[]> {
  const response = await fetch(`${API_BASE}/api/v1/batches`, { cache: "no-store" });
  if (!response.ok) throw new Error(`API ledger merespons ${response.status}`);
  return await response.json() as MeatBatch[];
}
function readStoredRole() {
  const storedRole = window.sessionStorage.getItem("halaltrace.role");
  return storedRole && roleChoices.includes(storedRole) ? storedRole : "rph";
}
function readStoredToken(role: string) {
  return window.sessionStorage.getItem(`halaltrace.token.${role}`) || "";
}
function Metric({ label, value, note }: { label: string; value: string; note: string }) { return <article className="metric-card"><p className="eyebrow">{label}</p><strong>{value}</strong><span>{note}</span></article>; }
function Status({ children, tone = "green" }: { children: React.ReactNode; tone?: string }) { return <span className={`status status-${tone}`}>{children}</span>; }
function toneFor(status: string) { return status === "PENDING_AUDIT" ? "amber" : status === "IN_TRANSIT" ? "blue" : "green"; }
function Flow({ label, value, max }: { label: string; value: string; max: number }) { const width = `${Math.min(100, (Number(value) / max) * 100)}%`; return <div className="flow-item"><div className="flow-label"><span>{label}</span><strong>{value}</strong></div><div className="flow-track"><span style={{ width }} /></div></div>; }
