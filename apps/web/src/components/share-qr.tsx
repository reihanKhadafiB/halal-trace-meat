"use client";

import { useSyncExternalStore } from "react";
import { QRCodeSVG } from "qrcode.react";

export default function ShareQR() {
  const url = useSyncExternalStore(() => () => {}, () => window.location.href, () => "");
  return <section className="qr-panel"><div><p className="eyebrow">QR VERIFIKASI PUBLIK</p><h2>Bagikan halaman batch</h2><p>Pindai kode ini untuk membuka informasi dan riwayat batch.</p><button className="secondary-button" onClick={() => window.print()}>Cetak halaman</button></div><div className="qr-code">{url ? <QRCodeSVG value={url} size={156} level="M" includeMargin aria-label="Kode QR halaman verifikasi batch" /> : <span>Menyiapkan QR…</span>}</div></section>;
}
