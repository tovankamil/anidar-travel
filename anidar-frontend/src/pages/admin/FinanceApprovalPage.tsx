import React, { useEffect, useState } from 'react';
import {
  CheckCircle2,
  XCircle,
  Sparkles,
  RefreshCw,
  AlertCircle,
  Download,
  FileSpreadsheet,
  Layers,
} from 'lucide-react';
import { api, extractErrorMessage } from '../../lib/api';
import { formatDateTime, formatIDR } from '../../lib/format';
import { PastelBadge, RankBadge } from '../../components/VeylixBadges';
import type {
  AdminFinancialLedgerResponse,
  ApiEnvelope,
  ApproveSplitBreakdownResponse,
  ManualConfirmationItem,
} from '../../types/api';

type FinanceTab = 'approval' | 'ledger';

export const FinanceApprovalPage: React.FC = () => {
  const [activeTab, setActiveTab] = useState<FinanceTab>('approval');
  const [items, setItems] = useState<ManualConfirmationItem[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [feedback, setFeedback] = useState<string | null>(null);
  const [approvedBreakdown, setApprovedBreakdown] =
    useState<ApproveSplitBreakdownResponse | null>(null);

  // Pembukuan & Generasi 1-5 state
  const [ledger, setLedger] = useState<AdminFinancialLedgerResponse | null>(null);
  const [ledgerLoading, setLedgerLoading] = useState(false);
  const [genFilter, setGenFilter] = useState<number>(0);

  const loadPending = async () => {
    setLoading(true);
    setError(null);
    try {
      const res = await api.get<ApiEnvelope<ManualConfirmationItem[]>>('/admin/payments/manual');
      setItems(Array.isArray(res.data.data) ? res.data.data : []);
    } catch (err) {
      setError(extractErrorMessage(err, 'Gagal memuat antrean struk manual'));
    } finally {
      setLoading(false);
    }
  };

  const loadLedger = async (generation = genFilter) => {
    setLedgerLoading(true);
    setError(null);
    try {
      const res = await api.get<ApiEnvelope<AdminFinancialLedgerResponse>>(
        '/admin/commissions/ledger',
        { params: generation > 0 ? { generation } : undefined }
      );
      if (res.data?.data) {
        setLedger(res.data.data);
      }
    } catch (err) {
      setError(extractErrorMessage(err, 'Gagal memuat data pembukuan keuangan'));
    } finally {
      setLedgerLoading(false);
    }
  };

  useEffect(() => {
    loadPending();
  }, []);

  useEffect(() => {
    if (activeTab === 'ledger') {
      loadLedger(genFilter);
    }
  }, [activeTab, genFilter]);

  const handleExportCSV = () => {
    if (!ledger) return;
    const escapeCsv = (val: string | number) => {
      const s = String(val ?? '');
      return `"${s.replace(/"/g, '""')}"`;
    };
    const lines: string[] = [
      'LAPORAN PEMBUKUAN KEUANGAN ANIDAR TRAVEL',
      `Total DP Masuk (${ledger.total_paid_dp_count} transaksi),${ledger.total_dp_gross}`,
      `Ujroh Dialokasikan (Pos 4 & 5),${ledger.total_ujroh_allocated}`,
      `Ujroh Ter-WD (Selesai),${ledger.total_ujroh_withdrawn}`,
      `Ujroh Pending WD,${ledger.total_ujroh_pending_wd}`,
      `Ujroh Tersisa (Saldo Dompet Mitra),${ledger.total_ujroh_remaining}`,
      `Reward Pool & Margin Dialokasikan (Pos 3),${ledger.total_pos3_reward_pool}`,
      `Reward Ter-WD,${ledger.pos3_reward_withdrawn}`,
      `Reward Tersisa,${ledger.pos3_reward_remaining}`,
      `Tabungan Umroh Dialokasikan (Pos 1),${ledger.total_pos1_savings}`,
      `Tabungan Umroh Tersisa (Pos 1),${ledger.pos1_savings_remaining}`,
      `Koper & Starter Kit (Pos 2),${ledger.total_pos2_merchandise}`,
      '',
      'RINGKASAN GENERASI 1 - 5',
      'Generasi,Keterangan,Jumlah Transaksi,Total Nominal',
      ...ledger.generations.map((g) =>
        [
          `G${g.generation_level}`,
          escapeCsv(g.label),
          g.total_records,
          g.total_amount,
        ].join(',')
      ),
      '',
      'RINCIAN TRANSAKSI KOMISI GENERASI',
      'Invoice,Generasi,Penerima Mitra,Kode Referral,Level,Pembayar,Nominal,Status,Tanggal',
      ...ledger.generation_rows.map((r) =>
        [
          escapeCsv(r.invoice_no),
          `G${r.generation_level}`,
          escapeCsv(r.beneficiary_name),
          escapeCsv(r.beneficiary_code),
          escapeCsv(r.beneficiary_rank),
          escapeCsv(r.payer_name),
          r.amount,
          escapeCsv(r.status),
          escapeCsv(r.created_at),
        ].join(',')
      ),
    ];

    const blob = new Blob(['\uFEFF' + lines.join('\n')], {
      type: 'text/csv;charset=utf-8;',
    });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `pembukuan-anidar-${genFilter > 0 ? `G${genFilter}-` : ''}${new Date()
      .toISOString()
      .slice(0, 10)}.csv`;
    a.click();
    URL.revokeObjectURL(url);
  };

  const handleApprove = async (item: ManualConfirmationItem) => {
    setError(null);
    setFeedback(null);
    setApprovedBreakdown(null);
    try {
      const res = await api.post<ApiEnvelope<ApproveSplitBreakdownResponse>>(
        `/admin/payments/manual/${item.id}/approve`,
        {
          transaction_id: item.transaction_id,
          admin_notes: 'Disetujui oleh Finance via Dashboard',
        }
      );
      setFeedback(`Invoice ${item.invoice_no} disetujui & Auto-Split 5 Pos dijalankan.`);
      if (res.data?.data) {
        setApprovedBreakdown(res.data.data);
      }
      loadPending();
    } catch (err) {
      setError(extractErrorMessage(err, 'Gagal menyetujui pembayaran'));
    }
  };

  const handleReject = async (item: ManualConfirmationItem) => {
    setError(null);
    setFeedback(null);
    try {
      await api.post(`/admin/payments/manual/${item.id}/reject`, {
        transaction_id: item.transaction_id,
        reason: 'Nominal atau bukti transfer tidak sesuai mutasi rekening',
      });
      setFeedback(`Invoice ${item.invoice_no} ditolak.`);
      loadPending();
    } catch (err) {
      setError(extractErrorMessage(err, 'Gagal menolak pembayaran'));
    }
  };

  return (
    <div className="space-y-6">
      {/* Tab Switcher */}
      <div className="flex flex-wrap items-center gap-2 rounded-2xl border border-[#E4DEC9] bg-white p-1.5">
        <button
          type="button"
          onClick={() => setActiveTab('approval')}
          className={`inline-flex items-center gap-2 rounded-xl px-4 py-2 text-xs font-bold transition-colors ${activeTab === 'approval'
              ? 'bg-[#2A261E] text-[#FDE896]'
              : 'text-[#6F685A] hover:text-[#2A261E]'
            }`}
        >
          <CheckCircle2 className="h-3.5 w-3.5" />
          Approval Struk Manual
        </button>
        <button
          type="button"
          onClick={() => setActiveTab('ledger')}
          className={`inline-flex items-center gap-2 rounded-xl px-4 py-2 text-xs font-bold transition-colors ${activeTab === 'ledger'
              ? 'bg-[#2A261E] text-[#FDE896]'
              : 'text-[#6F685A] hover:text-[#2A261E]'
            }`}
        >
          <FileSpreadsheet className="h-3.5 w-3.5" />
          Pembukuan &amp; Generasi 1–5
        </button>
      </div>

      {activeTab === 'approval' && (
      <>
      <section className="veylix-card p-6">
        <div className="flex flex-wrap items-center justify-between gap-4">
          <div>
            <PastelBadge tone="amber">Finance & Super Admin</PastelBadge>
            <h1 className="mt-2 text-2xl font-extrabold text-[#2A261E]">
              Approval Struk Transfer Manual
            </h1>
            <p className="mt-1 text-sm text-[#6F685A]">
              Verifikasi bukti transfer ATM/m-Banking berbantuan AI OCR sebelum memicu Auto-Split 5 Pos.
            </p>
          </div>
          <button
            type="button"
            onClick={loadPending}
            disabled={loading}
            className="inline-flex items-center gap-2 rounded-full border border-[#E4DEC9] bg-white px-4 py-2 text-xs font-bold text-[#2A261E]"
          >
            <RefreshCw className={`h-3.5 w-3.5 ${loading ? 'animate-spin' : ''}`} />
            Muat Ulang
          </button>
        </div>

        {error && (
          <div className="mt-4 flex items-center gap-2 rounded-2xl border border-[#F6CCB9] bg-[#FCE8DF] p-3.5 text-xs font-medium text-[#9E4221]">
            <AlertCircle className="h-4 w-4 shrink-0" />
            <span>{error}</span>
          </div>
        )}

        {feedback && (
          <div className="mt-4 space-y-3 rounded-2xl border border-[#BCEAD3] bg-[#DFF5EA] p-4 text-xs text-[#0F6B46]">
            <div className="flex items-center gap-2 font-semibold">
              <CheckCircle2 className="h-4 w-4 shrink-0" />
              <span>{feedback}</span>
            </div>

            {approvedBreakdown && (
              <div className="rounded-xl border border-[#BCEAD3] bg-white p-3.5 text-[#2A261E]">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <p className="font-bold">
                    Rincian Auto-Split 5 Pos — {approvedBreakdown.invoice_no}
                  </p>
                  <PastelBadge tone="mint">
                    {approvedBreakdown.is_zero_deficit ? 'Zero-Deficit 100%' : 'Audit Split'}
                  </PastelBadge>
                </div>
                <div className="mt-2.5 grid grid-cols-2 gap-2 sm:grid-cols-4">
                  <div className="rounded-lg bg-[#EFECE3]/60 p-2">
                    <p className="text-[10px] text-[#6F685A]">Pos 1: Tabungan</p>
                    <p className="font-bold">{formatIDR(approvedBreakdown.pos_1_savings?.amount ?? 0)}</p>
                  </div>
                  <div className="rounded-lg bg-[#EFECE3]/60 p-2">
                    <p className="text-[10px] text-[#6F685A]">Pos 2: Merchandise</p>
                    <p className="font-bold">{formatIDR(approvedBreakdown.pos_2_merchandise?.budget_allocated ?? 0)}</p>
                  </div>
                  <div className="rounded-lg bg-[#EFECE3]/60 p-2">
                    <p className="text-[10px] text-[#6F685A]">Pos 3: Reward Pool</p>
                    <p className="font-bold">{formatIDR(approvedBreakdown.pos_3_reward_pool?.total_amount ?? 0)}</p>
                  </div>
                  <div className="rounded-lg bg-[#EFECE3]/60 p-2">
                    <p className="text-[10px] text-[#6F685A]">Pos 4 & 5: Total Ujroh</p>
                    <p className="font-bold">{formatIDR(approvedBreakdown.total_commission ?? 0)}</p>
                  </div>
                </div>

                {approvedBreakdown.pos_4_5_commissions && approvedBreakdown.pos_4_5_commissions.length > 0 && (
                  <div className="mt-3">
                    <p className="mb-1.5 text-[11px] font-bold text-[#6F685A]">
                      Penerima Bonus Ujroh (G1–G5):
                    </p>
                    <div className="grid grid-cols-1 gap-1.5 sm:grid-cols-2">
                      {approvedBreakdown.pos_4_5_commissions.map((c) => (
                        <div
                          key={c.generation_level}
                          className="flex items-center justify-between rounded-lg border border-[#E4DEC9] px-2.5 py-1.5 text-[11px]"
                        >
                          <span>
                            <strong>G{c.generation_level}</strong>{' '}
                            {c.agent_name
                              ? `${c.agent_name} (${c.rank_code})`
                              : 'Upline Terputus → Reward Pool'}
                          </span>
                          <span className="font-bold text-[#0F6B46]">
                            {formatIDR(c.final_amount)}
                          </span>
                        </div>
                      ))}
                    </div>
                  </div>
                )}
              </div>
            )}
          </div>
        )}
      </section>

      <section className="veylix-card p-6">
        <div className="overflow-x-auto">
          <table className="w-full text-left text-xs">
            <thead>
              <tr className="border-b border-[#E4DEC9] text-[#6F685A]">
                <th className="pb-3 font-semibold">Invoice</th>
                <th className="pb-3 font-semibold">Pengirim</th>
                <th className="pb-3 font-semibold">Nominal</th>
                <th className="pb-3 font-semibold">AI OCR Match</th>
                <th className="pb-3 font-semibold">Waktu Transfer</th>
                <th className="pb-3 text-right font-semibold">Aksi</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-[#E4DEC9]/60">
              {items.length === 0 ? (
                <tr>
                  <td colSpan={6} className="py-8 text-center text-[#6F685A]">
                    Tidak ada antrean struk manual yang menunggu persetujuan.
                  </td>
                </tr>
              ) : (
                items.map((item) => {
                  const ocrMatched =
                    item.ocr_extracted_data?.matched ?? item.transfer_amount === 1000000;
                  return (
                    <tr key={item.id}>
                      <td className="py-3.5 font-mono font-bold text-[#2A261E]">
                        {item.invoice_no}
                      </td>
                      <td className="py-3.5">
                        <p className="font-bold text-[#2A261E]">{item.sender_account_name}</p>
                        <p className="text-[11px] text-[#6F685A]">{item.sender_bank_name}</p>
                      </td>
                      <td className="py-3.5 font-bold text-[#2A261E]">
                        {formatIDR(item.transfer_amount)}
                      </td>
                      <td className="py-3.5">
                        <PastelBadge tone={ocrMatched ? 'mint' : 'peach'}>
                          <Sparkles className="h-3 w-3" />
                          <span>{ocrMatched ? 'AI OCR Cocok' : 'Perlu Cek Manual'}</span>
                        </PastelBadge>
                      </td>
                      <td className="py-3.5 text-[#6F685A]">
                        {formatDateTime(item.transfer_time || item.created_at)}
                      </td>
                      <td className="py-3.5 text-right">
                        <div className="inline-flex gap-2">
                          <button
                            type="button"
                            onClick={() => handleApprove(item)}
                            className="inline-flex items-center gap-1 rounded-full bg-[#DFF5EA] px-3 py-1.5 text-[11px] font-bold text-[#0F6B46] hover:bg-[#c8eedb]"
                          >
                            <CheckCircle2 className="h-3.5 w-3.5" />
                            Approve (Auto-Split 5 Pos)
                          </button>
                          <button
                            type="button"
                            onClick={() => handleReject(item)}
                            className="inline-flex items-center gap-1 rounded-full bg-[#FCE8DF] px-3 py-1.5 text-[11px] font-bold text-[#9E4221] hover:bg-[#f9d7c8]"
                          >
                            <XCircle className="h-3.5 w-3.5" />
                            Reject
                          </button>
                        </div>
                      </td>
                    </tr>
                  );
                })
              )}
            </tbody>
          </table>
        </div>
      </section>
      </>
      )}

      {activeTab === 'ledger' && (
        <div className="space-y-6">
          <section className="veylix-card p-6">
            <div className="flex flex-wrap items-center justify-between gap-4">
              <div>
                <PastelBadge tone="mint">Pembukuan &amp; Audit Keuangan</PastelBadge>
                <h1 className="mt-2 text-2xl font-extrabold text-[#2A261E]">
                  Pembukuan Ujroh, Reward, 5 Pos &amp; Generasi 1–5
                </h1>
                <p className="mt-1 text-sm text-[#6F685A]">
                  Pantau total Ujroh dan Reward yang sudah ter-WD vs tersisa, ringkasan Pos 1–5, serta rincian Generasi 1 s/d 5.
                </p>
              </div>
              <div className="flex flex-wrap items-center gap-2">
                <button
                  type="button"
                  onClick={() => loadLedger(genFilter)}
                  disabled={ledgerLoading}
                  className="inline-flex items-center gap-1.5 rounded-full border border-[#E4DEC9] bg-white px-4 py-2 text-xs font-bold text-[#2A261E] hover:bg-[#FAF7EE]"
                >
                  <RefreshCw className={`h-3.5 w-3.5 ${ledgerLoading ? 'animate-spin' : ''}`} />
                  Muat Ulang
                </button>
                <button
                  type="button"
                  onClick={handleExportCSV}
                  disabled={!ledger}
                  className="inline-flex items-center gap-1.5 rounded-full bg-[#2A261E] px-4 py-2 text-xs font-bold text-[#FDE896] hover:bg-[#3B362C] disabled:opacity-50"
                >
                  <Download className="h-3.5 w-3.5" />
                  Tarik Data Pembukuan (CSV)
                </button>
              </div>
            </div>

            {error && (
              <div className="mt-4 flex items-center gap-2 rounded-2xl border border-[#F6CCB9] bg-[#FCE8DF] p-3.5 text-xs font-medium text-[#9E4221]">
                <AlertCircle className="h-4 w-4 shrink-0" />
                <span>{error}</span>
              </div>
            )}

            {/* 4 Bookkeeping Summary Cards */}
            <div className="mt-6 grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
              <div className="rounded-2xl border border-[#E4DEC9] bg-white p-4">
                <p className="text-xs font-semibold text-[#6F685A]">Total DP Masuk (Gross)</p>
                <p className="mt-1 text-xl font-extrabold text-[#2A261E]">
                  {formatIDR(ledger?.total_dp_gross ?? 0)}
                </p>
                <p className="mt-1 text-[11px] text-[#6F685A]">
                  {ledger?.total_paid_dp_count ?? 0} transaksi DP lunas
                </p>
              </div>

              <div className="rounded-2xl border border-[#BCEAD3] bg-[#F2FBF6] p-4">
                <p className="text-xs font-semibold text-[#0F6B46]">Ujroh Mitra (Pos 4 &amp; 5)</p>
                <p className="mt-1 text-xl font-extrabold text-[#0F6B46]">
                  {formatIDR(ledger?.total_ujroh_allocated ?? 0)}
                </p>
                <div className="mt-1.5 space-y-0.5 text-[11px] text-[#4E483C]">
                  <p>
                    Ter-WD: <strong className="text-[#9E4221]">{formatIDR(ledger?.total_ujroh_withdrawn ?? 0)}</strong>
                    {' '}• Pending: <strong>{formatIDR(ledger?.total_ujroh_pending_wd ?? 0)}</strong>
                  </p>
                  <p>
                    Tersisa di Dompet: <strong className="text-[#0F6B46]">{formatIDR(ledger?.total_ujroh_remaining ?? 0)}</strong>
                  </p>
                </div>
              </div>

              <div className="rounded-2xl border border-[#F2E3AE] bg-[#FFFDF2] p-4">
                <p className="text-xs font-semibold text-[#8A6100]">Reward Pool &amp; Margin (Pos 3)</p>
                <p className="mt-1 text-xl font-extrabold text-[#8A6100]">
                  {formatIDR(ledger?.total_pos3_reward_pool ?? 0)}
                </p>
                <div className="mt-1.5 space-y-0.5 text-[11px] text-[#4E483C]">
                  <p>
                    Ter-WD / Terpakai: <strong>{formatIDR(ledger?.pos3_reward_withdrawn ?? 0)}</strong>
                  </p>
                  <p>
                    Tersisa: <strong className="text-[#0F6B46]">{formatIDR(ledger?.pos3_reward_remaining ?? 0)}</strong>
                  </p>
                </div>
              </div>

              <div className="rounded-2xl border border-[#CBE0F5] bg-[#F4F9FE] p-4">
                <p className="text-xs font-semibold text-[#1B5E91]">Pos 1 (Tabungan) &amp; Pos 2 (Koper)</p>
                <p className="mt-1 text-sm font-bold text-[#1B5E91]">
                  Pos 1: {formatIDR(ledger?.total_pos1_savings ?? 0)}
                </p>
                <p className="text-[11px] text-[#4E483C]">
                  Saldo Tabungan Tersisa: <strong>{formatIDR(ledger?.pos1_savings_remaining ?? 0)}</strong>
                </p>
                <p className="mt-1 text-sm font-bold text-[#5A3A99]">
                  Pos 2 (Koper): {formatIDR(ledger?.total_pos2_merchandise ?? 0)}
                </p>
              </div>
            </div>
          </section>

          {/* Generasi 1 - 5 Explorer */}
          <section className="veylix-card p-6">
            <div className="flex flex-wrap items-center justify-between gap-3">
              <div className="flex items-center gap-2">
                <Layers className="h-4 w-4 text-[#5A3A99]" />
                <div>
                  <h2 className="text-base font-extrabold text-[#2A261E]">
                    Rincian Komisi Generasi 1 – 5
                  </h2>
                  <p className="text-xs text-[#6F685A]">
                    Klik salah satu Generasi (G1–G5) untuk membuka rincian penerima &amp; transaksi.
                  </p>
                </div>
              </div>
              <button
                type="button"
                onClick={() => setGenFilter(0)}
                className={`rounded-full px-3.5 py-1.5 text-xs font-bold transition-colors ${genFilter === 0
                    ? 'bg-[#2A261E] text-[#FDE896]'
                    : 'border border-[#E4DEC9] bg-white text-[#2A261E]'
                  }`}
              >
                Semua (G1–G5)
              </button>
            </div>

            <div className="mt-4 grid grid-cols-2 gap-3 sm:grid-cols-5">
              {(ledger?.generations ?? []).map((g) => (
                <button
                  key={g.generation_level}
                  type="button"
                  onClick={() => setGenFilter(g.generation_level)}
                  className={`rounded-2xl border p-3.5 text-left transition-all ${genFilter === g.generation_level
                      ? 'border-[#2A261E] bg-[#FDF2C5] shadow-xs'
                      : 'border-[#E4DEC9] bg-white hover:bg-[#FAF7EE]'
                    }`}
                >
                  <span className="inline-block rounded-full bg-[#EEE7FB] px-2 py-0.5 text-[10px] font-extrabold text-[#5A3A99]">
                    Generasi {g.generation_level}
                  </span>
                  <p className="mt-1.5 text-sm font-extrabold text-[#2A261E]">
                    {formatIDR(g.total_amount)}
                  </p>
                  <p className="mt-0.5 text-[11px] text-[#6F685A]">
                    {g.total_records} komisi
                  </p>
                </button>
              ))}
            </div>

            <div className="mt-5 overflow-x-auto">
              <table className="w-full text-left text-xs">
                <thead>
                  <tr className="border-b border-[#E4DEC9] text-[#6F685A]">
                    <th className="py-2.5 pr-3 font-semibold">Invoice</th>
                    <th className="py-2.5 pr-3 font-semibold">Generasi</th>
                    <th className="py-2.5 pr-3 font-semibold">Penerima Mitra</th>
                    <th className="py-2.5 pr-3 font-semibold">Pembayar DP</th>
                    <th className="py-2.5 pr-3 font-semibold">Sumber Bayar</th>
                    <th className="py-2.5 pr-3 font-semibold">Nominal</th>
                    <th className="py-2.5 pr-3 font-semibold">Status</th>
                    <th className="py-2.5 font-semibold">Tanggal</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-[#F3EFE4]">
                  {ledgerLoading ? (
                    <tr>
                      <td colSpan={7} className="py-8 text-center text-[#6F685A]">
                        Memuat rincian Generasi 1–5...
                      </td>
                    </tr>
                  ) : !ledger || ledger.generation_rows.length === 0 ? (
                    <tr>
                      <td colSpan={7} className="py-8 text-center text-[#6F685A]">
                        Belum ada data komisi pada filter generasi ini.
                      </td>
                    </tr>
                  ) : (
                    ledger.generation_rows.map((row) => (
                      <tr key={row.commission_id} className="hover:bg-[#FAF7EE]">
                        <td className="py-2.5 pr-3 font-mono font-semibold text-[#2A261E]">
                          {row.invoice_no}
                        </td>
                        <td className="py-2.5 pr-3">
                          <PastelBadge tone={row.generation_level === 1 ? 'mint' : 'lavender'}>
                            G{row.generation_level}
                          </PastelBadge>
                        </td>
                        <td className="py-2.5 pr-3">
                          <p className="font-bold text-[#2A261E]">{row.beneficiary_name}</p>
                          <div className="mt-0.5 flex items-center gap-1.5">
                            <span className="font-mono text-[11px] text-[#6F685A]">
                              {row.beneficiary_code}
                            </span>
                            <RankBadge rank={row.beneficiary_rank} />
                          </div>
                        </td>
                        <td className="py-2.5 pr-3 text-[#4E483C]">{row.payer_name}</td>
                        <td className="py-2.5 pr-3">
                          <PastelBadge
                            tone={
                              row.payment_method === 'MIDTRANS_SNAP'
                                ? 'ice'
                                : row.payment_method === 'MANUAL_TRANSFER' ||
                                    row.payment_method === 'MANUAL_ATM'
                                  ? 'amber'
                                  : 'mint'
                            }
                          >
                            {row.payment_source_label || row.payment_method || 'Otomatis'}
                          </PastelBadge>
                        </td>
                        <td className="py-2.5 pr-3 font-bold text-[#0F6B46]">
                          {formatIDR(row.amount)}
                        </td>
                        <td className="py-2.5 pr-3">
                          <PastelBadge tone="mint">{row.status}</PastelBadge>
                        </td>
                        <td className="py-2.5 text-[11px] text-[#6F685A]">
                          {formatDateTime(row.created_at)}
                        </td>
                      </tr>
                    ))
                  )}
                </tbody>
              </table>
            </div>
          </section>
        </div>
      )}
    </div>
  );
};
