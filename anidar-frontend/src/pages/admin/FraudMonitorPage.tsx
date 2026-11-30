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
import { pickLocale, useLangStore } from '../../store/langStore';
import type { ApiEnvelope, FraudLogItem } from '../../types/api';

const EVENT_LABELS: Record<string, { id: string; en: string; ar: string }> = {
  duplicate_nik_attempt: {
    id: 'Percobaan NIK Ganda',
    en: 'Duplicate ID Attempt',
    ar: 'محاولة تكرار رقم الهوية',
  },
  device_limit_exceeded: {
    id: 'Batas Perangkat Terlampaui',
    en: 'Device Limit Exceeded',
    ar: 'تجاوز حد الأجهزة المسموح',
  },
};

function isFraudBlocked(log: FraudLogItem): boolean {
  if (typeof log.is_blocked === 'boolean') return log.is_blocked;
  return (log.status ?? '').toLowerCase() === 'blocked';
}

function isFraudResolved(log: FraudLogItem): boolean {
  if (typeof log.is_blocked === 'boolean') return !log.is_blocked;
  return (log.status ?? '').toLowerCase() === 'resolved';
}

export const FraudMonitorPage: React.FC = () => {
  const { locale } = useLangStore();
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
      setError(
        extractErrorMessage(
          err,
          pickLocale(
            locale,
            'Gagal memuat log deteksi kecurangan',
            'Failed to load fraud detection logs',
            'فشل تحميل سجلات كشف الاحتيال'
          )
        )
      );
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
          item.id === id ? { ...item, is_blocked: false, status: 'Resolved' } : item
        )
      );
      setSuccessMsg(
        pickLocale(
          locale,
          'Perangkat / akun berhasil dibuka blokirnya (Resolved).',
          'Device / account has been unblocked (Resolved).',
          'تم رفع الحظر عن الجهاز / الحساب بنجاح (تم الحل).'
        )
      );
    } catch (err) {
      setError(
        extractErrorMessage(
          err,
          pickLocale(
            locale,
            'Gagal membuka blokir fraud log',
            'Failed to unblock fraud log',
            'فشل رفع الحظر عن سجل الاحتيال'
          )
        )
      );
    } finally {
      setUnblockingId(null);
    }
  };

  const blockedCount = logs.filter(isFraudBlocked).length;
  const resolvedCount = logs.filter(isFraudResolved).length;

  return (
    <div className="space-y-6">
      <section className="veylix-card p-6">
        <div className="flex flex-wrap items-center justify-between gap-4">
          <div>
            <PastelBadge tone="peach">
              <ShieldAlert className="h-3.5 w-3.5" />
              <span>
                {pickLocale(locale, 'Keamanan & Anti-Fraud', 'Security & Anti-Fraud', 'الأمان ومكافحة الاحتيال')}
              </span>
            </PastelBadge>
            <h1 className="mt-2 text-2xl font-extrabold text-[#2A261E]">
              {pickLocale(locale, 'Fraud Control Monitor', 'Fraud Control Monitor', 'مراقبة ومكافحة الاحتيال')}
            </h1>
            <p className="mt-1 text-sm text-[#6F685A]">
              {pickLocale(
                locale,
                'Pemantauan anomali Device Fingerprint, percobaan NIK ganda, dan kontrol buka blokir khusus Super Admin.',
                'Monitor Device Fingerprint anomalies, duplicate ID attempts, and Super Admin unblock controls.',
                'مراقبة شذوذ بصمة الجهاز ومحاولات تكرار الهوية والتحكم في رفع الحظر للمشرف العام.'
              )}
            </p>
          </div>

          <button
            type="button"
            onClick={loadFraudLogs}
            disabled={loading}
            className="inline-flex items-center gap-1.5 rounded-full border border-[#E4DEC9] bg-white px-4 py-2 text-xs font-bold text-[#2A261E]"
          >
            <RefreshCw className={`h-3.5 w-3.5 ${loading ? 'animate-spin' : ''}`} />
            {pickLocale(locale, 'Segarkan', 'Refresh', 'تحديث')}
          </button>
        </div>

        {/* Summary KPI Pills */}
        <div className="mt-5 grid grid-cols-1 gap-3 sm:grid-cols-3">
          <div className="rounded-2xl border border-[#E4DEC9] bg-white p-4">
            <p className="text-xs font-semibold text-[#6F685A]">
              {pickLocale(locale, 'Total Log Anomali', 'Total Anomaly Logs', 'إجمالي سجلات الشذوذ')}
            </p>
            <p className="mt-1 text-2xl font-extrabold text-[#2A261E]">{logs.length}</p>
          </div>
          <div className="rounded-2xl border border-[#F6CCB9] bg-[#FCE8DF]/60 p-4">
            <p className="text-xs font-semibold text-[#9E4221]">
              {pickLocale(locale, 'Status Blocked', 'Blocked Status', 'الحالة: محظور')}
            </p>
            <p className="mt-1 text-2xl font-extrabold text-[#9E4221]">{blockedCount}</p>
          </div>
          <div className="rounded-2xl border border-[#BCEAD3] bg-[#DFF5EA]/60 p-4">
            <p className="text-xs font-semibold text-[#0F6B46]">
              {pickLocale(locale, 'Status Resolved', 'Resolved Status', 'الحالة: تم الحل')}
            </p>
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
                <th className="pb-3 font-semibold">{pickLocale(locale, 'Device Fingerprint', 'Device Fingerprint', 'بصمة الجهاز')}</th>
                <th className="pb-3 font-semibold">{pickLocale(locale, 'IP Address', 'IP Address', 'عنوان IP')}</th>
                <th className="pb-3 font-semibold">{pickLocale(locale, 'NIK Percobaan', 'Attempted ID', 'رقم الهوية المحاول')}</th>
                <th className="pb-3 font-semibold">{pickLocale(locale, 'Event Type', 'Event Type', 'نوع الحدث')}</th>
                <th className="pb-3 font-semibold">{pickLocale(locale, 'Risk Score', 'Risk Score', 'درجة المخاطرة')}</th>
                <th className="pb-3 font-semibold">{pickLocale(locale, 'Status', 'Status', 'الحالة')}</th>
                <th className="pb-3 font-semibold">{pickLocale(locale, 'Waktu', 'Time', 'الوقت')}</th>
                <th className="pb-3 text-end font-semibold">{pickLocale(locale, 'Aksi', 'Action', 'الإجراء')}</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-[#E4DEC9]/60">
              {logs.length === 0 ? (
                <tr>
                  <td colSpan={8} className="py-8 text-center text-[#6F685A]">
                    <Fingerprint className="mx-auto mb-1.5 h-6 w-6 text-[#8A6100]" />
                    {pickLocale(
                      locale,
                      'Tidak ada log kecurangan yang terdeteksi.',
                      'No fraud logs detected.',
                      'لم يتم رصد أي سجلات احتيال.'
                    )}
                  </td>
                </tr>
              ) : (
                logs.map((log) => {
                  const isBlocked = isFraudBlocked(log);
                  const nikValue = log.nik ?? log.attempted_nik ?? '-';
                  const riskScore = log.risk_score ?? 0;
                  return (
                    <tr key={log.id}>
                      <td className="py-3.5 font-mono font-semibold text-[#2A261E]">
                        {log.device_fingerprint || '-'}
                      </td>
                      <td className="py-3.5 font-mono text-[#5A5346]">
                        {log.ip_address || '-'}
                      </td>
                      <td className="py-3.5 font-mono text-[#2A261E]">
                        {nikValue}
                      </td>
                      <td className="py-3.5">
                        <PastelBadge tone="lavender">
                          {EVENT_LABELS[log.event_type]
                            ? pickLocale(
                                locale,
                                EVENT_LABELS[log.event_type].id,
                                EVENT_LABELS[log.event_type].en,
                                EVENT_LABELS[log.event_type].ar
                              )
                            : log.event_type ?? '-'}
                        </PastelBadge>
                      </td>
                      <td className="py-3.5">
                        <span
                          className={`font-mono font-extrabold ${
                            riskScore >= 80
                              ? 'text-[#9E4221]'
                              : riskScore >= 50
                                ? 'text-[#8A6100]'
                                : 'text-[#0F6B46]'
                          }`}
                        >
                          {riskScore}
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
                            {unblockingId === log.id
                              ? pickLocale(locale, 'Memproses...', 'Processing...', 'جارٍ المعالجة...')
                              : pickLocale(locale, 'Buka Blokir (Unblock)', 'Unblock', 'رفع الحظر')}
                          </button>
                        ) : (
                          <span className="text-[11px] font-semibold text-[#0F6B46]">
                            {pickLocale(locale, 'Selesai', 'Resolved', 'تم الحل')}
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
