export function formatIDR(amount: number | undefined | null): string {
  const safe = Number.isFinite(amount) ? Number(amount) : 0;
  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    maximumFractionDigits: 0,
  }).format(safe);
}

export function formatDateTime(iso?: string | null): string {
  if (!iso) return '-';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return new Intl.DateTimeFormat('id-ID', {
    dateStyle: 'medium',
    timeStyle: 'short',
  }).format(d);
}

export function calculateDisbursementFee(bankCode: string): number {
  const normalized = bankCode.trim().toUpperCase();
  if (
    normalized === 'BSI' ||
    normalized.includes('BSI') ||
    normalized.includes('BANK SYARIAH INDONESIA')
  ) {
    return 0;
  }
  return 6500;
}

export const RANK_LABELS: Record<string, string> = {
  CNPB: 'Calon Nasabah / Mitra Baru',
  PB: 'Pensyiar Baitullah',
  KD: 'Koordinator Desa',
  M: 'Manajer',
  ME: 'Manajer Eksekutif',
  GM: 'General Manager',
};

export const ROLE_LABELS: Record<string, string> = {
  super_admin: 'Super Admin',
  admin_it: 'Admin IT & Security',
  finance: 'Finance Syariah',
  logistics: 'Logistik & Koper',
  agent: 'Mitra Syiar',
  jamaah: 'Jamaah Umroh',
};
