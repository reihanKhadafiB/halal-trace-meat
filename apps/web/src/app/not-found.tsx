import Link from "next/link";

export default function NotFound() {
  return <main className="not-found"><span className="brand-mark">H</span><h1>Halaman tidak ditemukan</h1><p>Periksa kembali alamat atau ID batch.</p><Link href="/">Kembali ke dashboard</Link></main>;
}

