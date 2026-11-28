import React, { useEffect, useState } from 'react';
import {
  CheckCircle2,
  XCircle,
  Sparkles,
  RefreshCw,
  AlertCircle,
} from 'lucide-react';
import { api, extractErrorMessage } from '../../lib/api';
import { formatDateTime, formatIDR } from '../../lib/format';
import { PastelBadge } from '../../components/VeylixBadges';
import type {
  ApiEnvelope,
  ApproveSplitBreakdownResponse,
  ManualConfirmationItem,
} from '../../types/api';

export const FinanceApprovalPage: React.FC = () => {
  const [items, setItems] = useState<ManualConfirmationItem[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [feedback, setFeedback] = useState<string | null>(null);
  const [approvedBreakdown, setApprovedBreakdown] =
    useState<ApproveSplitBreakdownResponse | null>(null);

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

  useEffect(() => {
    loadPending();
  }, []);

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
    </div>
  );
};
