import React, { useEffect, useState } from 'react';
import {
  ShieldAlert,
  ShieldCheck,
  RefreshCw,
  AlertCircle,
  Unlock,
  Fingerprint,
} from 'lucide-react';
import { api, extractErrorMessage } from '../../lib/api';
import { formatDateTime } from '../../lib/format';
import { PastelBadge } from '../../components/VeylixBadges';
import type { ApiEnvelope, FraudLogItem } from '../../types/api';

const EVENT_LABELS: Record<string, string> = {
  duplicate_nik_attempt: 'Percobaan NIK Ganda',
  device_limit_exceeded: 'Batas Perangkat Terlampaui',
};

export const FraudMonitorPage: React.FC = () => {
  const [logs, setLogs] = useState<FraudLogItem[]>([]);
  const [loading, setLoading] = useState(false);
  const [unblockingId, setUnblockingId] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [successMsg, setSuccessMsg] = useState<string | null>(null);

  const loadFraudLogs = async () => {
    setLoading(true);
    setError(null);
    try {
      const res = await api.get<
        ApiEnvelope<FraudLogItem[] | { items: FraudLogItem[] }>
      >('/admin/fraud-logs');
      const payload = res.data.data;
      if (Array.isArray(payload)) {
        setLogs(payload);
      } else if (payload && Array.isArray(payload.items)) {
        setLogs(payload.items);
      } else {
        setLogs([]);
      }
    } catch (err) {
      setError(extractErrorMessage(err, 'Gagal memuat log deteksi kecurangan'));
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadFraudLogs();
  }, []);

  const handleUnblock = async (id: string) => {
    setUnblockingId(id);
    setError(null);
    setSuccessMsg(null);
    try {
      await api.post(`/admin/fraud-logs/${id}/unblock`);
      setLogs((prev) =>
        prev.map((item) =>
          item.id === id ? { ...item, status: 'Resolved' } : item
        )
      );
      setSuccessMsg('Perangkat / akun berhasil dibuka blokirnya (Resolved).');
    } catch (err) {
      setError(extractErrorMessage(err, 'Gagal membuka blokir fraud log'));
    } finally {
      setUnblockingId(null);
    }
  };

  const blockedCount = logs.filter(
    (l) => l.status.toLowerCase() === 'blocked'
  ).length;
  const resolvedCount = logs.filter(
    (l) => l.status.toLowerCase() === 'resolved'
  ).length;

  return (
    <div className="space-y-6">
      <section className="veylix-card p-6">
        <div className="flex flex-wrap items-center justify-between gap-4">
          <div>
            <PastelBadge tone="peach">
              <ShieldAlert className="h-3.5 w-3.5" />
              <span>Keamanan &amp; Anti-Fraud</span>
            </PastelBadge>
            <h1 className="mt-2 text-2xl font-extrabold text-[#2A261E]">
              Fraud Control Monitor
            </h1>
            <p className="mt-1 text-sm text-[#6F685A]">
              Pemantauan anomali Device Fingerprint, percobaan NIK ganda, dan kontrol buka blokir khusus Super Admin.
            </p>
          </div>

          <button
            type="button"
            onClick={loadFraudLogs}
            disabled={loading}
            className="inline-flex items-center gap-1.5 rounded-full border border-[#E4DEC9] bg-white px-4 py-2 text-xs font-bold text-[#2A261E]"
          >
            <RefreshCw className={`h-3.5 w-3.5 ${loading ? 'animate-spin' : ''}`} />
            Segarkan
          </button>
        </div>

        {/* Summary KPI Pills */}
        <div className="mt-5 grid grid-cols-1 gap-3 sm:grid-cols-3">
          <div className="rounded-2xl border border-[#E4DEC9] bg-white p-4">
            <p className="text-xs font-semibold text-[#6F685A]">Total Log Anomali</p>
            <p className="mt-1 text-2xl font-extrabold text-[#2A261E]">{logs.length}</p>
          </div>
          <div className="rounded-2xl border border-[#F6CCB9] bg-[#FCE8DF]/60 p-4">
            <p className="text-xs font-semibold text-[#9E4221]">Status Blocked</p>
            <p className="mt-1 text-2xl font-extrabold text-[#9E4221]">{blockedCount}</p>
          </div>
          <div className="rounded-2xl border border-[#BCEAD3] bg-[#DFF5EA]/60 p-4">
            <p className="text-xs font-semibold text-[#0F6B46]">Status Resolved</p>
            <p className="mt-1 text-2xl font-extrabold text-[#0F6B46]">{resolvedCount}</p>
          </div>
        </div>

        {error && (
          <div className="mt-4 flex items-center gap-2 rounded-2xl border border-[#F6CCB9] bg-[#FCE8DF] p-3.5 text-xs font-medium text-[#9E4221]">
            <AlertCircle className="h-4 w-4 shrink-0" />
            <span>{error}</span>
          </div>
        )}

        {successMsg && (
          <div className="mt-4 flex items-center gap-2 rounded-2xl border border-[#BCEAD3] bg-[#DFF5EA] p-3.5 text-xs font-medium text-[#0F6B46]">
            <ShieldCheck className="h-4 w-4 shrink-0" />
            <span>{successMsg}</span>
          </div>
        )}
      </section>

      <section className="veylix-card p-6">
        <div className="overflow-x-auto">
          <table className="w-full text-left text-xs">
            <thead>
              <tr className="border-b border-[#E4DEC9] text-[#6F685A]">
                <th className="pb-3 font-semibold">Device Fingerprint</th>
                <th className="pb-3 font-semibold">IP Address</th>
                <th className="pb-3 font-semibold">NIK Percobaan</th>
                <th className="pb-3 font-semibold">Event Type</th>
                <th className="pb-3 font-semibold">Risk Score</th>
                <th className="pb-3 font-semibold">Status</th>
                <th className="pb-3 font-semibold">Waktu</th>
                <th className="pb-3 text-right font-semibold">Aksi</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-[#E4DEC9]/60">
              {logs.length === 0 ? (
                <tr>
                  <td colSpan={8} className="py-8 text-center text-[#6F685A]">
                    <Fingerprint className="mx-auto mb-1.5 h-6 w-6 text-[#8A6100]" />
                    Tidak ada log kecurangan yang terdeteksi.
                  </td>
                </tr>
              ) : (
                logs.map((log) => {
                  const isBlocked = log.status.toLowerCase() === 'blocked';
                  return (
                    <tr key={log.id}>
                      <td className="py-3.5 font-mono font-semibold text-[#2A261E]">
                        {log.device_fingerprint}
                      </td>
                      <td className="py-3.5 font-mono text-[#5A5346]">
                        {log.ip_address}
                      </td>
                      <td className="py-3.5 font-mono text-[#2A261E]">
                        {log.attempted_nik}
                      </td>
                      <td className="py-3.5">
                        <PastelBadge tone="lavender">
                          {EVENT_LABELS[log.event_type] ?? log.event_type}
                        </PastelBadge>
                      </td>
                      <td className="py-3.5">
                        <span
                          className={`font-mono font-extrabold ${
                            log.risk_score >= 80
                              ? 'text-[#9E4221]'
                              : log.risk_score >= 50
                                ? 'text-[#8A6100]'
                                : 'text-[#0F6B46]'
                          }`}
                        >
                          {log.risk_score}
                        </span>
                      </td>
                      <td className="py-3.5">
                        <PastelBadge tone={isBlocked ? 'peach' : 'mint'}>
                          {isBlocked ? 'Blocked' : 'Resolved'}
                        </PastelBadge>
                      </td>
                      <td className="py-3.5 text-[#6F685A]">
                        {formatDateTime(log.created_at)}
                      </td>
                      <td className="py-3.5 text-right">
                        {isBlocked ? (
                          <button
                            type="button"
                            onClick={() => handleUnblock(log.id)}
                            disabled={unblockingId === log.id}
                            className="inline-flex items-center gap-1.5 rounded-full bg-[#FDE896] px-3.5 py-1.5 text-xs font-bold text-[#2A261E] hover:bg-[#F5DF8A] disabled:opacity-60 transition-colors"
                          >
                            <Unlock className="h-3.5 w-3.5" />
                            {unblockingId === log.id ? 'Memproses...' : 'Buka Blokir (Unblock)'}
                          </button>
                        ) : (
                          <span className="text-[11px] font-semibold text-[#0F6B46]">
                            Selesai
                          </span>
                        )}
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
