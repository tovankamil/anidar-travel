import React, { useEffect, useState } from 'react';
import {
  Lock,
  Unlock,
  PiggyBank,
  ArrowRight,
  Wallet,
  AlertCircle,
  CheckCircle2,
  Clock,
  RefreshCw,
  ShieldCheck,
  XCircle,
  FileDown,
  Calendar,
  ChevronLeft,
  ChevronRight,
} from 'lucide-react';
import { jsPDF } from 'jspdf';
import { api, extractErrorMessage } from '../../lib/api';
import { useAuthStore } from '../../store/authStore';
import { pickLocale, useLangStore } from '../../store/langStore';
import { KabahBadge, PastelBadge } from '../../components/VeylixBadges';
import { calculateDisbursementFee, formatDateTime, formatIDR } from '../../lib/format';
import type { ApiEnvelope, ConvertSavingsResponse, WithdrawalItem } from '../../types/api';

const BANKS = ['BSI', 'BCA', 'MANDIRI', 'BRI', 'BNI'];

const filterByDateRange = (
  items: WithdrawalItem[],
  startDate: string,
  endDate: string
): WithdrawalItem[] => {
  if (!startDate && !endDate) return items;
  const startMs = startDate ? new Date(`${startDate}T00:00:00`).getTime() : -Infinity;
  const endMs = endDate ? new Date(`${endDate}T23:59:59.999`).getTime() : Infinity;
  return items.filter((item) => {
    const t = new Date(item.created_at).getTime();
    return t >= startMs && t <= endMs;
  });
};

const exportWithdrawalsPDF = (
  rows: WithdrawalItem[],
  title: string,
  filename: string,
  startDate: string,
  endDate: string,
  includeAgent: boolean
) => {
  const doc = new jsPDF({ orientation: 'landscape', unit: 'mm', format: 'a4' });
  const pageW = 297;

  // Header Banner
  doc.setFillColor(42, 38, 30);
  doc.rect(0, 0, pageW, 28, 'F');
  doc.setTextColor(251, 249, 244);
  doc.setFont('helvetica', 'bold');
  doc.setFontSize(14);
  doc.text('ANIDAR TRAVEL SMART ECOSYSTEM', 14, 12);
  doc.setFont('helvetica', 'normal');
  doc.setFontSize(10);
  doc.text(title, 14, 20);
  doc.text(`Dicetak: ${formatDateTime(new Date().toISOString())}`, pageW - 14, 20, {
    align: 'right',
  });

  // Period info
  const periodText =
    startDate || endDate
      ? `Periode: ${startDate || 'Awal'} s/d ${endDate || 'Sekarang'}`
      : 'Periode: Semua Waktu';
  doc.setTextColor(42, 38, 30);
  doc.setFontSize(9.5);
  doc.text(periodText, 14, 36);

  const totalNominal = rows.reduce((acc, r) => acc + (r.amount || 0), 0);
  const totalNet = rows.reduce((acc, r) => acc + (r.net_amount || 0), 0);
  doc.setFont('helvetica', 'bold');
  doc.text(
    `Total Transaksi: ${rows.length}   |   Total Nominal: ${formatIDR(totalNominal)}   |   Total Diterima: ${formatIDR(totalNet)}`,
    pageW - 14,
    36,
    { align: 'right' }
  );

  // Table Header
  let y = 44;
  const drawHeader = () => {
    doc.setFillColor(239, 236, 227);
    doc.rect(14, y, pageW - 28, 8, 'F');
    doc.setFont('helvetica', 'bold');
    doc.setFontSize(8.5);
    doc.setTextColor(42, 38, 30);
    doc.text('No. Referensi', 16, y + 5.5);
    if (includeAgent) {
      doc.text('Mitra / Agent', 58, y + 5.5);
      doc.text('Bank & Rekening', 105, y + 5.5);
      doc.text('Nominal', 165, y + 5.5, { align: 'right' });
      doc.text('Admin', 188, y + 5.5, { align: 'right' });
      doc.text('Diterima', 214, y + 5.5, { align: 'right' });
      doc.text('Status', 224, y + 5.5);
      doc.text('Waktu', 248, y + 5.5);
    } else {
      doc.text('Bank', 62, y + 5.5);
      doc.text('Nominal', 122, y + 5.5, { align: 'right' });
      doc.text('Biaya Admin', 156, y + 5.5, { align: 'right' });
      doc.text('Diterima', 190, y + 5.5, { align: 'right' });
      doc.text('Status', 204, y + 5.5);
      doc.text('Waktu', 234, y + 5.5);
    }
    y += 11;
  };

  drawHeader();

  doc.setFont('helvetica', 'normal');
  doc.setFontSize(8.5);
  rows.forEach((w) => {
    if (y > 190) {
      doc.addPage();
      y = 18;
      drawHeader();
      doc.setFont('helvetica', 'normal');
      doc.setFontSize(8.5);
    }
    doc.setTextColor(42, 38, 30);
    doc.text(w.withdrawal_no, 16, y);
    if (includeAgent) {
      const agentLabel = (w.agent_name || w.account_name || '-').slice(0, 24);
      const bankLabel = `${w.bank_code} (${w.account_number})`.slice(0, 28);
      doc.text(agentLabel, 58, y);
      doc.text(bankLabel, 105, y);
      doc.text(formatIDR(w.amount), 165, y, { align: 'right' });
      doc.text(formatIDR(w.disbursement_fee), 188, y, { align: 'right' });
      doc.text(formatIDR(w.net_amount), 214, y, { align: 'right' });
      doc.text(w.status, 224, y);
      doc.text(formatDateTime(w.created_at), 248, y);
    } else {
      doc.text(w.bank_code, 62, y);
      doc.text(formatIDR(w.amount), 122, y, { align: 'right' });
      doc.text(formatIDR(w.disbursement_fee), 156, y, { align: 'right' });
      doc.text(formatIDR(w.net_amount), 190, y, { align: 'right' });
      doc.text(w.status, 204, y);
      doc.text(formatDateTime(w.created_at), 234, y);
    }
    doc.setDrawColor(228, 222, 201);
    doc.line(14, y + 2.5, pageW - 14, y + 2.5);
    y += 7;
  });

  doc.save(filename);
};

export const DisbursementPage: React.FC = () => {
  const { user, agent, fetchProfile } = useAuthStore();
  const locale = useLangStore((s) => s.locale);
  const isAdminOrFinance = user?.role === 'super_admin' || user?.role === 'finance';
  const hasCompletedUmrah = agent?.has_completed_umrah ?? false;
  const walletBalance = agent?.wallet_balance ?? 0;

  // Withdraw state
  const [withdrawAmount, setWithdrawAmount] = useState('100000');
  const [bankCode, setBankCode] = useState(agent?.bank_name || 'BSI');
  const [accountNumber, setAccountNumber] = useState(agent?.bank_account_number || '');
  const [accountName, setAccountName] = useState(agent?.bank_account_holder || '');

  // Convert savings state
  const [convertAmount, setConvertAmount] = useState('50000');

  const [history, setHistory] = useState<WithdrawalItem[]>([]);
  const [historyStartDate, setHistoryStartDate] = useState('');
  const [historyEndDate, setHistoryEndDate] = useState('');
  const [adminWithdrawals, setAdminWithdrawals] = useState<WithdrawalItem[]>([]);
  const [adminStatusFilter, setAdminStatusFilter] = useState<string>('all');
  const [adminStartDate, setAdminStartDate] = useState('');
  const [adminEndDate, setAdminEndDate] = useState('');
  const [adminPage, setAdminPage] = useState(1);
  const [adminPageInput, setAdminPageInput] = useState('1');
  const [adminPageSize, setAdminPageSize] = useState(20);
  const [adminLoading, setAdminLoading] = useState(false);
  const [processingNo, setProcessingNo] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [successMsg, setSuccessMsg] = useState<string | null>(null);

  const parsedWithdraw = Number(withdrawAmount) || 0;
  const adminFee = calculateDisbursementFee(bankCode);
  const netDisbursement = Math.max(0, parsedWithdraw - adminFee);
  const filteredAdminWithdrawals = filterByDateRange(
    adminWithdrawals,
    adminStartDate,
    adminEndDate
  );
  const adminTotalPages = Math.max(1, Math.ceil(filteredAdminWithdrawals.length / adminPageSize));
  const safeAdminPage = Math.min(adminPage, adminTotalPages);
  const adminStartIdx = (safeAdminPage - 1) * adminPageSize;
  const paginatedAdminWithdrawals = filteredAdminWithdrawals.slice(
    adminStartIdx,
    adminStartIdx + adminPageSize
  );
  const filteredHistory = filterByDateRange(history, historyStartDate, historyEndDate);

  const loadHistory = () => {
    api
      .get<ApiEnvelope<WithdrawalItem[]>>('/disbursements/history')
      .then((res) => {
        if (Array.isArray(res.data.data)) {
          setHistory(res.data.data);
        }
      })
      .catch(() => {});
  };

  const loadAdminWithdrawals = (statusFilter = adminStatusFilter) => {
    if (!isAdminOrFinance) return;
    setAdminLoading(true);
    const params = new URLSearchParams({ limit: '500', offset: '0' });
    if (statusFilter !== 'all') params.set('status', statusFilter);
    api
      .get<ApiEnvelope<WithdrawalItem[]>>(`/admin/disbursements?${params.toString()}`)
      .then((res) => {
        if (Array.isArray(res.data.data)) {
          setAdminWithdrawals(res.data.data);
        }
      })
      .catch(() => {})
      .finally(() => setAdminLoading(false));
  };

  useEffect(() => {
    loadHistory();
  }, []);

  useEffect(() => {
    if (isAdminOrFinance) {
      setAdminPage(1);
      loadAdminWithdrawals(adminStatusFilter);
    }
  }, [isAdminOrFinance, adminStatusFilter]);

  useEffect(() => {
    setAdminPage(1);
  }, [adminStartDate, adminEndDate, adminPageSize]);

  useEffect(() => {
    setAdminPageInput(String(safeAdminPage));
  }, [safeAdminPage]);

  const commitAdminPageInput = () => {
    const parsed = parseInt(adminPageInput, 10);
    if (Number.isNaN(parsed)) {
      setAdminPageInput(String(safeAdminPage));
      return;
    }
    const clamped = Math.max(1, Math.min(adminTotalPages, parsed));
    setAdminPage(clamped);
    setAdminPageInput(String(clamped));
  };

  const handleAdminProcessWithdrawal = async (
    withdrawalNo: string,
    newStatus: 'success' | 'rejected'
  ) => {
    setProcessingNo(withdrawalNo);
    setError(null);
    setSuccessMsg(null);
    try {
      await api.patch(`/admin/disbursements/${withdrawalNo}/status`, { status: newStatus });
      setSuccessMsg(
        newStatus === 'success'
          ? `Pencairan ${withdrawalNo} berhasil diselesaikan (transfer dikonfirmasi).`
          : `Pencairan ${withdrawalNo} ditolak dan saldo dompet mitra telah dikembalikan.`
      );
      loadAdminWithdrawals(adminStatusFilter);
      loadHistory();
    } catch (err) {
      setError(extractErrorMessage(err, `Gagal memproses pencairan ${withdrawalNo}`));
    } finally {
      setProcessingNo(null);
    }
  };

  const handleWithdraw = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    setError(null);
    setSuccessMsg(null);
    try {
      await api.post('/disbursements/withdraw', {
        amount: parsedWithdraw,
        bank_code: bankCode,
        account_number: accountNumber,
        account_name: accountName,
      });
      setSuccessMsg('Permintaan pencairan 24/7 berhasil diproses!');
      await fetchProfile();
      loadHistory();
    } catch (err) {
      setError(extractErrorMessage(err, 'Gagal memproses pencairan dana'));
    } finally {
      setLoading(false);
    }
  };

  const handleConvertSavings = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    setError(null);
    setSuccessMsg(null);
    try {
      const res = await api.post<ApiEnvelope<ConvertSavingsResponse>>(
        '/disbursements/convert-to-savings',
        { amount: Number(convertAmount) || 0 }
      );
      const d = res.data.data;
      setSuccessMsg(
        `Berhasil konversi ${formatIDR(d?.converted_amount ?? Number(convertAmount))} ke Tabungan Umroh!`
      );
      await fetchProfile();
    } catch (err) {
      setError(extractErrorMessage(err, 'Gagal konversi ke Tabungan Umroh'));
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="space-y-6">
      {/* Header & Gate Status */}
      <section className="veylix-card p-6">
        <div className="flex flex-wrap items-center justify-between gap-4">
          <div>
            {isAdminOrFinance ? (
              <>
                <PastelBadge tone="lavender">
                  <ShieldCheck className="h-3 w-3" />
                  Finance & Super Admin
                </PastelBadge>
                <h1 className="mt-2.5 text-2xl font-extrabold text-[#2A261E]">
                  {pickLocale(locale, 'Monitor Pencairan Ujroh Mitra', 'Partner Ujroh Disbursement Monitor', 'مراقبة صرف أجرة الشركاء')}
                </h1>
                <p className="mt-1 text-sm text-[#6F685A]">
                  {pickLocale(
                    locale,
                    'Pantau, verifikasi, filter waktu, dan ekspor PDF pengajuan pencairan seluruh mitra.',
                    'Monitor, verify, filter by date, and export PDF of all partner disbursement requests.',
                    'راقب وتحقق وفلتر حسب التاريخ وصدّر ملف PDF لجميع طلبات صرف الشركاء.'
                  )}
                </p>
              </>
            ) : (
              <>
                <KabahBadge hasCompletedUmrah={hasCompletedUmrah} />
                <h1 className="mt-2.5 text-2xl font-extrabold text-[#2A261E]">
                  {pickLocale(locale, 'Pencairan Ujroh 24/7 & Tabungan Umroh', '24/7 Ujroh Disbursement & Umrah Savings', 'صرف الأجرة 24/7 ومدخرات العمرة')}
                </h1>
                <p className="mt-1 text-sm text-[#6F685A]">
                  {pickLocale(locale, 'Saldo Dompet Ujroh Anda:', 'Your Ujroh Wallet Balance:', 'رصيد محفظة الأجرة الخاص بك:')}{' '}
                  <strong className="text-[#2A261E]">{formatIDR(walletBalance)}</strong>
                </p>
              </>
            )}
          </div>
          <div className="rounded-2xl border border-[#E4DEC9] bg-white px-4 py-3 text-right">
            <p className="text-[11px] font-semibold uppercase text-[#6F685A]">
              Kebijakan Biaya Transfer
            </p>
            <p className="text-xs font-bold text-[#0F6B46]">BSI Syariah: Rp 0 (Gratis)</p>
            <p className="text-xs font-medium text-[#6F685A]">Bank Lain: Rp 6.500</p>
          </div>
        </div>

        {error && (
          <div className="mt-4 flex items-center gap-2 rounded-2xl border border-[#F6CCB9] bg-[#FCE8DF] p-3.5 text-xs font-medium text-[#9E4221]">
            <AlertCircle className="h-4 w-4 shrink-0" />
            <span>{error}</span>
          </div>
        )}

        {successMsg && (
          <div className="mt-4 flex items-center gap-2 rounded-2xl border border-[#BCEAD3] bg-[#DFF5EA] p-3.5 text-xs font-semibold text-[#0F6B46]">
            <CheckCircle2 className="h-4 w-4 shrink-0" />
            <span>{successMsg}</span>
          </div>
        )}
      </section>

      {/* Gate Split: Locked vs Unlocked (Mitra/Agent only) */}
      {!isAdminOrFinance && (!hasCompletedUmrah ? (
        <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
          {/* Locked Withdraw Card */}
          <section
            data-testid="withdraw-locked-panel"
            className="veylix-card relative overflow-hidden p-6 opacity-90"
          >
            <div className="flex items-center gap-3">
              <div className="flex h-11 w-11 items-center justify-center rounded-2xl bg-[#FCE8DF] text-[#9E4221]">
                <Lock className="h-5 w-5" />
              </div>
              <div>
                <h2 className="text-base font-bold text-[#2A261E]">
                  Tarik Tunai Terkunci (Syariah Gate)
                </h2>
                <p className="text-xs text-[#6F685A]">
                  Khusus Mitra Alumni Umroh (Badge Ka&apos;bah Emas)
                </p>
              </div>
            </div>

            <div className="mt-4 rounded-2xl border border-[#F6CCB9] bg-[#FCE8DF]/60 p-4 text-xs leading-relaxed text-[#9E4221]">
              Sesuai prinsip akad Syariah Anidar Travel, mitra yang belum menunaikan ibadah Umroh belum dapat mencairkan ujroh secara tunai. Gunakan saldo ujroh Anda untuk mempercepat keberangkatan melalui{' '}
              <strong>Konversi ke Tabungan Umroh</strong>.
            </div>

            <button
              type="button"
              disabled
              className="mt-5 flex w-full cursor-not-allowed items-center justify-center gap-2 rounded-2xl bg-[#EAE4D6] px-5 py-3 text-xs font-bold text-[#6F685A]"
            >
              <Lock className="h-4 w-4" />
              <span>Tarik Tunai Terkunci</span>
            </button>
          </section>

          {/* Active Convert to Savings Form */}
          <section className="veylix-card p-6">
            <div className="flex items-center gap-3">
              <div className="flex h-11 w-11 items-center justify-center rounded-2xl bg-[#DFF5EA] text-[#0F6B46]">
                <PiggyBank className="h-5 w-5" />
              </div>
              <div>
                <h2 className="text-base font-bold text-[#2A261E]">
                  Konversi Ujroh ke Tabungan Umroh
                </h2>
                <p className="text-xs text-[#6F685A]">
                  Bebas biaya admin • Langsung menambah saldo tabungan Umroh
                </p>
              </div>
            </div>

            <form onSubmit={handleConvertSavings} className="mt-5 space-y-4">
              <div>
                <label className="mb-1.5 block text-xs font-semibold text-[#2A261E]">
                  Nominal Konversi (Min. Rp 10.000)
                </label>
                <input
                  type="number"
                  min={10000}
                  required
                  value={convertAmount}
                  onChange={(e) => setConvertAmount(e.target.value)}
                  className="veylix-input w-full px-4 py-2.5 font-mono text-sm"
                />
              </div>

              <button
                type="submit"
                disabled={loading}
                className="flex w-full items-center justify-center gap-2 rounded-2xl bg-[#2A261E] px-5 py-3 text-xs font-bold text-[#FDE896] hover:scale-[1.01] transition-transform disabled:opacity-60"
              >
                <span>{pickLocale(locale, 'Konversi ke Tabungan Umroh', 'Convert to Umrah Savings', 'تحويل إلى مدخرات العمرة')}</span>
                <ArrowRight className="h-4 w-4" />
              </button>
            </form>
          </section>
        </div>
      ) : (
        /* Unlocked 24/7 Automated Disbursement Form */
        <section data-testid="withdraw-unlocked-panel" className="veylix-card p-6">
          <div className="flex items-center gap-3">
            <div className="flex h-11 w-11 items-center justify-center rounded-2xl bg-[#DFF5EA] text-[#0F6B46]">
              <Unlock className="h-5 w-5" />
            </div>
            <div>
              <h2 className="text-base font-bold text-[#2A261E]">
                Pencairan Otomatis 24/7 (Terbuka)
              </h2>
              <p className="text-xs text-[#6F685A]">
                Badge Ka&apos;bah Emas aktif. Dana ditransfer instan ke rekening bank Anda.
              </p>
            </div>
          </div>

          <form onSubmit={handleWithdraw} className="mt-5 grid grid-cols-1 gap-4 sm:grid-cols-2">
            <div>
              <label className="mb-1 block text-xs font-semibold">Nominal Penarikan (Rp)</label>
              <input
                type="number"
                min={50000}
                required
                aria-label="Nominal Penarikan"
                value={withdrawAmount}
                onChange={(e) => setWithdrawAmount(e.target.value)}
                className="veylix-input w-full px-3.5 py-2.5 font-mono text-sm"
              />
            </div>

            <div>
              <label className="mb-1 block text-xs font-semibold">Bank Tujuan</label>
              <select
                aria-label="Bank Tujuan"
                value={bankCode}
                onChange={(e) => setBankCode(e.target.value)}
                className="veylix-input w-full px-3.5 py-2.5 text-sm"
              >
                {BANKS.map((b) => (
                  <option key={b} value={b}>
                    {b} {b === 'BSI' ? '(Gratis Admin Rp 0)' : '(Biaya Admin Rp 6.500)'}
                  </option>
                ))}
              </select>
            </div>

            <div>
              <label className="mb-1 block text-xs font-semibold">Nomor Rekening</label>
              <input
                type="text"
                required
                value={accountNumber}
                onChange={(e) => setAccountNumber(e.target.value)}
                placeholder="7001234567"
                className="veylix-input w-full px-3.5 py-2.5 font-mono text-sm"
              />
            </div>

            <div>
              <label className="mb-1 block text-xs font-semibold">Nama Pemilik Rekening</label>
              <input
                type="text"
                required
                value={accountName}
                onChange={(e) => setAccountName(e.target.value)}
                placeholder="AHMAD FAUZI"
                className="veylix-input w-full px-3.5 py-2.5 text-sm uppercase"
              />
            </div>

            {/* Real-time Fee Calculator */}
            <div className="sm:col-span-2 rounded-2xl border border-[#E4DEC9] bg-white p-4">
              <div className="flex flex-wrap items-center justify-between gap-3 text-xs">
                <div>
                  <span className="text-[#6F685A]">Biaya Admin ({bankCode}):</span>
                  <p
                    data-testid="disbursement-admin-fee"
                    className={`mt-0.5 text-sm font-extrabold ${
                      adminFee === 0 ? 'text-[#0F6B46]' : 'text-[#9E4221]'
                    }`}
                  >
                    {formatIDR(adminFee)}
                  </p>
                </div>
                <div className="text-right">
                  <span className="text-[#6F685A]">Dana Bersih Diterima:</span>
                  <p data-testid="disbursement-net-amount" className="mt-0.5 text-base font-extrabold text-[#2A261E]">
                    {formatIDR(netDisbursement)}
                  </p>
                </div>
              </div>
            </div>

            <div className="sm:col-span-2">
              <button
                type="submit"
                disabled={loading}
                className="flex w-full items-center justify-center gap-2 rounded-2xl bg-[#2A261E] px-5 py-3 text-xs font-bold text-[#FDE896] hover:scale-[1.01] transition-transform disabled:opacity-60"
              >
                <Wallet className="h-4 w-4" />
                <span>{pickLocale(locale, 'Ajukan Pencairan Otomatis 24/7', 'Submit 24/7 Auto Disbursement', 'تقديم طلب صرف تلقائي 24/7')}</span>
              </button>
            </div>
          </form>
        </section>
      ))}

      {/* Admin / Finance All-Agent Disbursement Ledger */}
      {isAdminOrFinance && (
        <section className="veylix-card p-6">
          <div className="flex flex-wrap items-center justify-between gap-3">
            <div>
              <div className="inline-flex items-center gap-1.5 text-xs font-bold text-[#5A3A99]">
                <ShieldCheck className="h-4 w-4" />
                <span>Monitor Pencairan Seluruh Mitra (Finance & Super Admin)</span>
              </div>
              <h2 className="mt-0.5 text-base font-bold text-[#2A261E]">
                Daftar Pengajuan Pencairan Ujroh Mitra
              </h2>
            </div>

            <div className="flex flex-wrap items-center gap-2">
              {(['all', 'processing', 'success', 'rejected'] as const).map((st) => (
                <button
                  key={st}
                  type="button"
                  onClick={() => setAdminStatusFilter(st)}
                  className={`rounded-full px-3 py-1.5 text-xs font-semibold transition ${
                    adminStatusFilter === st
                      ? 'bg-[#2A261E] text-[#FBF9F4]'
                      : 'border border-[#E4DEC9] bg-white text-[#6F685A] hover:bg-[#EFECE3]'
                  }`}
                >
                  {st === 'all' ? 'Semua' : st}
                </button>
              ))}
              <button
                type="button"
                onClick={() => loadAdminWithdrawals(adminStatusFilter)}
                className="inline-flex items-center gap-1.5 rounded-full border border-[#E4DEC9] bg-white px-3 py-1.5 text-xs font-semibold text-[#2A261E] hover:bg-[#EFECE3]"
              >
                <RefreshCw className={`h-3.5 w-3.5 ${adminLoading ? 'animate-spin' : ''}`} />
                <span>Muat Ulang</span>
              </button>
              <button
                type="button"
                disabled={filteredAdminWithdrawals.length === 0}
                onClick={() =>
                  exportWithdrawalsPDF(
                    filteredAdminWithdrawals,
                    'Laporan Pencairan Ujroh Seluruh Mitra',
                    `Laporan-Pencairan-Mitra-${new Date().toISOString().slice(0, 10)}.pdf`,
                    adminStartDate,
                    adminEndDate,
                    true
                  )
                }
                className="inline-flex items-center gap-1.5 rounded-full bg-[#2A261E] px-3.5 py-1.5 text-xs font-semibold text-[#FBF9F4] hover:bg-[#1e1b15] disabled:opacity-50"
              >
                <FileDown className="h-3.5 w-3.5" />
                <span>Export PDF</span>
              </button>
            </div>
          </div>

          <div className="mt-3 flex flex-wrap items-center gap-2 rounded-2xl border border-[#E4DEC9] bg-[#FBF9F4] p-3 text-xs">
            <Calendar className="h-4 w-4 text-[#6F685A]" />
            <span className="font-semibold text-[#6F685A]">Filter Waktu:</span>
            <input
              type="date"
              aria-label="Admin Dari Tanggal"
              value={adminStartDate}
              onChange={(e) => setAdminStartDate(e.target.value)}
              className="rounded-lg border border-[#E4DEC9] bg-white px-2.5 py-1 text-xs text-[#2A261E]"
            />
            <span className="text-[#6F685A]">s/d</span>
            <input
              type="date"
              aria-label="Admin Sampai Tanggal"
              value={adminEndDate}
              onChange={(e) => setAdminEndDate(e.target.value)}
              className="rounded-lg border border-[#E4DEC9] bg-white px-2.5 py-1 text-xs text-[#2A261E]"
            />
            {(adminStartDate || adminEndDate) && (
              <button
                type="button"
                onClick={() => {
                  setAdminStartDate('');
                  setAdminEndDate('');
                }}
                className="rounded-full border border-[#E4DEC9] bg-white px-2.5 py-1 text-[11px] font-semibold text-[#6F685A] hover:bg-[#EFECE3]"
              >
                Reset
              </button>
            )}
          </div>

          <div className="mt-4 overflow-x-auto">
            <table className="w-full text-left text-xs">
              <thead>
                <tr className="border-b border-[#E4DEC9] text-[#6F685A]">
                  <th className="pb-3 font-semibold">No. Referensi</th>
                  <th className="pb-3 font-semibold">Mitra / Agent</th>
                  <th className="pb-3 font-semibold">Bank & Rekening</th>
                  <th className="pb-3 font-semibold">Nominal</th>
                  <th className="pb-3 font-semibold">Diterima</th>
                  <th className="pb-3 font-semibold">Status</th>
                  <th className="pb-3 font-semibold">Waktu</th>
                  <th className="pb-3 text-right font-semibold">Aksi Admin</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-[#E4DEC9]/60">
                {filteredAdminWithdrawals.length === 0 ? (
                  <tr>
                    <td colSpan={8} className="py-6 text-center text-[#6F685A]">
                      <Clock className="mx-auto mb-1.5 h-5 w-5 text-[#8A6100]" />
                      {adminLoading
                        ? 'Memuat daftar pencairan mitra...'
                        : 'Belum ada pengajuan pencairan dari mitra pada rentang waktu ini.'}
                    </td>
                  </tr>
                ) : (
                  paginatedAdminWithdrawals.map((w) => (
                    <tr key={w.id}>
                      <td className="py-3 font-mono font-semibold text-[#2A261E]">
                        {w.withdrawal_no}
                      </td>
                      <td className="py-3">
                        <p className="font-bold text-[#2A261E]">
                          {w.agent_name || w.account_name}
                        </p>
                        {w.referral_code && (
                          <p className="font-mono text-[11px] text-[#6F685A]">
                            {w.referral_code}
                          </p>
                        )}
                      </td>
                      <td className="py-3">
                        <p className="font-semibold text-[#2A261E]">{w.bank_code}</p>
                        <p className="text-[11px] text-[#6F685A]">
                          {w.account_number} • {w.account_name}
                        </p>
                      </td>
                      <td className="py-3">{formatIDR(w.amount)}</td>
                      <td className="py-3 font-bold text-[#0F6B46]">
                        {formatIDR(w.net_amount)}
                      </td>
                      <td className="py-3">
                        <PastelBadge
                          tone={
                            w.status === 'success'
                              ? 'mint'
                              : w.status === 'processing'
                                ? 'amber'
                                : 'peach'
                          }
                        >
                          {w.status}
                        </PastelBadge>
                      </td>
                      <td className="py-3 text-[#6F685A]">{formatDateTime(w.created_at)}</td>
                      <td className="py-3 text-right">
                        {w.status === 'processing' ? (
                          <div className="inline-flex items-center gap-1.5">
                            <button
                              type="button"
                              disabled={processingNo === w.withdrawal_no}
                              onClick={() =>
                                handleAdminProcessWithdrawal(w.withdrawal_no, 'success')
                              }
                              className="inline-flex items-center gap-1 rounded-full bg-[#0F6B46] px-2.5 py-1 text-[11px] font-semibold text-white hover:opacity-90 disabled:opacity-50"
                            >
                              <CheckCircle2 className="h-3 w-3" />
                              <span>Selesaikan</span>
                            </button>
                            <button
                              type="button"
                              disabled={processingNo === w.withdrawal_no}
                              onClick={() =>
                                handleAdminProcessWithdrawal(w.withdrawal_no, 'rejected')
                              }
                              className="inline-flex items-center gap-1 rounded-full border border-[#F5C6BD] bg-[#FDECEA] px-2.5 py-1 text-[11px] font-semibold text-[#9C2B1B] hover:bg-[#fbdad5] disabled:opacity-50"
                            >
                              <XCircle className="h-3 w-3" />
                              <span>Tolak</span>
                            </button>
                          </div>
                        ) : (
                          <span className="text-[11px] text-[#6F685A]">Selesai diproses</span>
                        )}
                      </td>
                    </tr>
                  ))
                )}
              </tbody>
            </table>
          </div>

          <div className="mt-4 flex flex-wrap items-center justify-between gap-3 border-t border-[#E4DEC9] pt-4 text-xs text-[#6F685A]">
            <div className="flex flex-wrap items-center gap-2">
              <span>Tampilkan</span>
              <select
                aria-label="Jumlah data per halaman"
                value={adminPageSize}
                onChange={(e) => setAdminPageSize(Number(e.target.value))}
                className="rounded-lg border border-[#E4DEC9] bg-white px-2.5 py-1 text-xs font-semibold text-[#2A261E]"
              >
                <option value={10}>10</option>
                <option value={20}>20</option>
                <option value={50}>50</option>
                <option value={100}>100</option>
              </select>
              <span>
                data • Menampilkan{' '}
                <strong className="text-[#2A261E]">
                  {filteredAdminWithdrawals.length === 0 ? 0 : adminStartIdx + 1}–
                  {Math.min(adminStartIdx + adminPageSize, filteredAdminWithdrawals.length)}
                </strong>{' '}
                dari <strong className="text-[#2A261E]">{filteredAdminWithdrawals.length}</strong> data
              </span>
            </div>

            <div className="flex items-center gap-2">
              <button
                type="button"
                disabled={safeAdminPage <= 1}
                onClick={() => setAdminPage((p) => Math.max(1, p - 1))}
                className="inline-flex items-center gap-1 rounded-full border border-[#E4DEC9] bg-white px-3 py-1 font-semibold text-[#2A261E] hover:bg-[#EFECE3] disabled:opacity-40"
              >
                <ChevronLeft className="h-3.5 w-3.5" />
                <span>Sebelumnya</span>
              </button>
              <span className="inline-flex items-center gap-1.5 font-semibold text-[#2A261E]">
                <span>Hal</span>
                <input
                  type="number"
                  min={1}
                  max={adminTotalPages}
                  aria-label="Nomor halaman"
                  value={adminPageInput}
                  onChange={(e) => {
                    const val = e.target.value;
                    setAdminPageInput(val);
                    const parsed = parseInt(val, 10);
                    if (!Number.isNaN(parsed) && parsed >= 1 && parsed <= adminTotalPages) {
                      setAdminPage(parsed);
                    }
                  }}
                  onBlur={commitAdminPageInput}
                  onKeyDown={(e) => {
                    if (e.key === 'Enter') {
                      e.preventDefault();
                      commitAdminPageInput();
                    }
                  }}
                  className="w-12 rounded-lg border border-[#E4DEC9] bg-white px-2 py-0.5 text-center text-xs font-bold text-[#2A261E] focus:border-[#D9A404] focus:outline-none"
                />
                <span>/ {adminTotalPages}</span>
              </span>
              <button
                type="button"
                disabled={safeAdminPage >= adminTotalPages}
                onClick={() => setAdminPage((p) => Math.min(adminTotalPages, p + 1))}
                className="inline-flex items-center gap-1 rounded-full border border-[#E4DEC9] bg-white px-3 py-1 font-semibold text-[#2A261E] hover:bg-[#EFECE3] disabled:opacity-40"
              >
                <span>Berikutnya</span>
                <ChevronRight className="h-3.5 w-3.5" />
              </button>
            </div>
          </div>
        </section>
      )}

      {/* Disbursement History Table (Mitra/Agent only) */}
      {!isAdminOrFinance && (
      <section className="veylix-card p-6">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <h2 className="text-base font-bold text-[#2A261E]">Riwayat Pencairan Dana</h2>
          <div className="flex flex-wrap items-center gap-2">
            <div className="flex items-center gap-1.5 text-xs">
              <Calendar className="h-3.5 w-3.5 text-[#6F685A]" />
              <input
                type="date"
                aria-label="Riwayat Dari Tanggal"
                value={historyStartDate}
                onChange={(e) => setHistoryStartDate(e.target.value)}
                className="rounded-lg border border-[#E4DEC9] bg-white px-2.5 py-1 text-xs text-[#2A261E]"
              />
              <span className="text-[#6F685A]">s/d</span>
              <input
                type="date"
                aria-label="Riwayat Sampai Tanggal"
                value={historyEndDate}
                onChange={(e) => setHistoryEndDate(e.target.value)}
                className="rounded-lg border border-[#E4DEC9] bg-white px-2.5 py-1 text-xs text-[#2A261E]"
              />
              {(historyStartDate || historyEndDate) && (
                <button
                  type="button"
                  onClick={() => {
                    setHistoryStartDate('');
                    setHistoryEndDate('');
                  }}
                  className="rounded-full border border-[#E4DEC9] bg-white px-2.5 py-1 text-[11px] font-semibold text-[#6F685A] hover:bg-[#EFECE3]"
                >
                  Reset
                </button>
              )}
            </div>
            <button
              type="button"
              disabled={filteredHistory.length === 0}
              onClick={() =>
                exportWithdrawalsPDF(
                  filteredHistory,
                  'Riwayat Pencairan Dana Ujroh',
                  `Riwayat-Pencairan-${new Date().toISOString().slice(0, 10)}.pdf`,
                  historyStartDate,
                  historyEndDate,
                  false
                )
              }
              className="inline-flex items-center gap-1.5 rounded-full bg-[#2A261E] px-3.5 py-1.5 text-xs font-semibold text-[#FBF9F4] hover:bg-[#1e1b15] disabled:opacity-50"
            >
              <FileDown className="h-3.5 w-3.5" />
              <span>Export PDF</span>
            </button>
          </div>
        </div>
        <div className="mt-4 overflow-x-auto">
          <table className="w-full text-left text-xs">
            <thead>
              <tr className="border-b border-[#E4DEC9] text-[#6F685A]">
                <th className="pb-3 font-semibold">No. Referensi</th>
                <th className="pb-3 font-semibold">Bank</th>
                <th className="pb-3 font-semibold">Nominal</th>
                <th className="pb-3 font-semibold">Biaya Admin</th>
                <th className="pb-3 font-semibold">Diterima</th>
                <th className="pb-3 font-semibold">Status</th>
                <th className="pb-3 font-semibold">Waktu</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-[#E4DEC9]/60">
              {filteredHistory.length === 0 ? (
                <tr>
                  <td colSpan={7} className="py-6 text-center text-[#6F685A]">
                    <Clock className="mx-auto mb-1.5 h-5 w-5 text-[#8A6100]" />
                    {historyStartDate || historyEndDate
                      ? 'Tidak ada riwayat pencairan pada rentang waktu yang dipilih.'
                      : 'Belum ada riwayat pencairan.'}
                  </td>
                </tr>
              ) : (
                filteredHistory.map((w) => (
                  <tr key={w.id}>
                    <td className="py-3 font-mono font-semibold text-[#2A261E]">
                      {w.withdrawal_no}
                    </td>
                    <td className="py-3 font-semibold">{w.bank_code}</td>
                    <td className="py-3">{formatIDR(w.amount)}</td>
                    <td className="py-3">{formatIDR(w.disbursement_fee)}</td>
                    <td className="py-3 font-bold text-[#0F6B46]">{formatIDR(w.net_amount)}</td>
                    <td className="py-3">
                      <PastelBadge
                        tone={
                          w.status === 'success'
                            ? 'mint'
                            : w.status === 'processing'
                              ? 'amber'
                              : 'peach'
                        }
                      >
                        {w.status}
                      </PastelBadge>
                    </td>
                    <td className="py-3 text-[#6F685A]">{formatDateTime(w.created_at)}</td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      </section>
      )}
    </div>
  );
};
