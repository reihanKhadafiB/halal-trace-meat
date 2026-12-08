import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "HalalTrace — Traceability Rantai Pasok",
  description: "Pencatatan dan verifikasi perjalanan batch daging halal.",
};

export default function RootLayout({ children }: Readonly<{ children: React.ReactNode }>) {
  return <html lang="id"><body>{children}</body></html>;
}

