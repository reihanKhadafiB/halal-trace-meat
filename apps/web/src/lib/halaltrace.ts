export type BatchEvent = {
  type: string;
  actorMsp: string;
  timestamp: string;
  note?: string;
};

export type BatchHistoryRecord = {
  transactionId: string;
  timestamp: string;
  status: string;
  ownerMsp: string;
  event?: BatchEvent;
};

export type MeatBatch = {
  id: string;
  productName: string;
  species: string;
  weightGrams: number;
  slaughteredAt: string;
  slaughterhouseId: string;
  halalCertificateId: string;
  certificateExpiresAt: string;
  certificateCid: string;
  status: string;
  currentOwnerMsp: string;
  pendingTransfer?: { toMsp: string; shipmentId: string; proposedAt: string };
  createdAt: string;
  updatedAt: string;
  events: BatchEvent[];
};

export const API_BASE = (process.env.NEXT_PUBLIC_API_BASE_URL || "http://localhost:8080").replace(/\/$/, "");

export const roleNames: Record<string, string> = {
  rph: "Rumah Potong Hewan",
  auditor: "Auditor halal",
  distributor: "Distributor",
  retail: "Ritel",
};

export const statusNames: Record<string, string> = {
  PENDING_AUDIT: "Menunggu audit",
  VERIFIED: "Terverifikasi",
  IN_TRANSIT: "Dalam pengiriman",
  RECEIVED: "Diterima distributor",
  RETAIL: "Diterima ritel",
};

export function formatDate(value?: string) {
  if (!value) return "—";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return new Intl.DateTimeFormat("id-ID", {
    dateStyle: "medium",
    timeStyle: "short",
    timeZone: "Asia/Jakarta",
  }).format(date);
}

export function formatWeight(grams: number) {
  return new Intl.NumberFormat("id-ID", { maximumFractionDigits: 2 }).format(grams / 1000) + " kg";
}

export function actorName(msp: string) {
  return ({ Org1MSP: "RPH", Org2MSP: "Auditor", Org3MSP: "Distributor", Org4MSP: "Ritel" } as Record<string, string>)[msp] || msp;
}
