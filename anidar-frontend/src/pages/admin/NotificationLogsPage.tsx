import React, { useEffect, useState } from 'react';
import { Bell, Mail, MessageSquare, RefreshCw, AlertCircle, Send, CheckCircle2 } from 'lucide-react';
import { api, extractErrorMessage } from '../../lib/api';
import { formatDateTime } from '../../lib/format';
import { PastelBadge } from '../../components/VeylixBadges';
import type { ApiEnvelope, NotificationLogItem } from '../../types/api';

interface NotificationListResponse {
  items: NotificationLogItem[];
  count: number;
}

export const NotificationLogsPage: React.FC = () => {
  const [logs, setLogs] = useState<NotificationLogItem[]>([]);
  const [channelFilter, setChannelFilter] = useState('');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [testEmail, setTestEmail] = useState('artikel.jakarta@gmail.com');
  const [sendingTest, setSendingTest] = useState(false);
  const [testMsg, setTestMsg] = useState<string | null>(null);

  const handleSendTestEmail = async (e: React.FormEvent) => {
    e.preventDefault();
    setSendingTest(true);
    setError(null);
    setTestMsg(null);
    try {
      const targetEmail = testEmail.trim() || 'artikel.jakarta@gmail.com';
      await api.post('/admin/notifications/test', {
        channel: 'email',
        recipient: targetEmail,
        recipient_name: 'Tester Anidar',
        event_type: 'auth.welcome',
      });
      setTestMsg(`Test email sambutan CS berhasil dijadwalkan ke ${targetEmail}.`);
      window.setTimeout(() => loadLogs(), 500);
    } catch (err) {
      setError(extractErrorMessage(err, 'Gagal mengirim test email'));
    } finally {
      setSendingTest(false);
    }
  };

  const loadLogs = async (channel = channelFilter) => {
    setLoading(true);
    setError(null);
    try {
      const query = channel ? `?channel=${encodeURIComponent(channel)}` : '';
      const res = await api.get<ApiEnvelope<NotificationListResponse>>(
        `/admin/notifications${query}`
      );
      setLogs(res.data.data?.items ?? []);
    } catch (err) {
      setError(extractErrorMessage(err, 'Gagal memuat log notifikasi'));
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadLogs();
  }, []);

  return (
    <div className="space-y-6">
      <section className="veylix-card p-6">
        <div className="flex flex-wrap items-center justify-between gap-4">
          <div>
            <PastelBadge tone="ice">Audit Trail Notifikasi</PastelBadge>
            <h1 className="mt-2 text-2xl font-extrabold text-[#2A261E]">
              Log WhatsApp Transactional & Email e-Kwitansi
            </h1>
            <p className="mt-1 text-sm text-[#6F685A]">
              Rekam jejak pengiriman notifikasi pendaftaran, invoice DP, e-Kwitansi, dan pencairan ujroh.
            </p>
          </div>

          <div className="flex items-center gap-2">
            <select
              value={channelFilter}
              onChange={(e) => {
                setChannelFilter(e.target.value);
                loadLogs(e.target.value);
              }}
              className="veylix-input px-3.5 py-2 text-xs font-semibold"
            >
              <option value="">Semua Kanal</option>
              <option value="whatsapp">WhatsApp</option>
              <option value="email">Email e-Kwitansi</option>
            </select>
            <button
              type="button"
              onClick={() => loadLogs()}
              disabled={loading}
              className="inline-flex items-center gap-1.5 rounded-full border border-[#E4DEC9] bg-white px-4 py-2 text-xs font-bold text-[#2A261E]"
            >
              <RefreshCw className={`h-3.5 w-3.5 ${loading ? 'animate-spin' : ''}`} />
              Segarkan
            </button>
          </div>
        </div>

        {error && (
          <div className="mt-4 flex items-center gap-2 rounded-2xl border border-[#F6CCB9] bg-[#FCE8DF] p-3.5 text-xs font-medium text-[#9E4221]">
            <AlertCircle className="h-4 w-4 shrink-0" />
            <span>{error}</span>
          </div>
        )}

        {testMsg && (
          <div className="mt-4 flex items-center gap-2 rounded-2xl border border-[#BCEAD3] bg-[#DFF5EA] p-3.5 text-xs font-medium text-[#0F6B46]">
            <CheckCircle2 className="h-4 w-4 shrink-0" />
            <span>{testMsg}</span>
          </div>
        )}

        <form onSubmit={handleSendTestEmail} className="mt-4 flex flex-wrap items-center gap-2 border-t border-[#E4DEC9]/70 pt-4">
          <span className="text-xs font-bold text-[#2A261E]">Test Email CS (Default Tester):</span>
          <input
            type="email"
            value={testEmail}
            onChange={(e) => setTestEmail(e.target.value)}
            placeholder="artikel.jakarta@gmail.com"
            className="veylix-input w-64 px-3.5 py-2 text-xs"
          />
          <button
            type="submit"
            disabled={sendingTest}
            className="inline-flex items-center gap-1.5 rounded-full bg-[#2A261E] px-4 py-2 text-xs font-bold text-[#FDE896] hover:bg-[#3c372c] disabled:opacity-60"
          >
            <Send className="h-3.5 w-3.5" />
            {sendingTest ? 'Mengirim...' : 'Kirim Test Email'}
          </button>
        </form>
      </section>

      <section className="veylix-card p-6">
        <div className="overflow-x-auto">
          <table className="w-full text-left text-xs">
            <thead>
              <tr className="border-b border-[#E4DEC9] text-[#6F685A]">
                <th className="pb-3 font-semibold">Kanal</th>
                <th className="pb-3 font-semibold">Penerima</th>
                <th className="pb-3 font-semibold">Event</th>
                <th className="pb-3 font-semibold">Status</th>
                <th className="pb-3 font-semibold">Waktu</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-[#E4DEC9]/60">
              {logs.length === 0 ? (
                <tr>
                  <td colSpan={5} className="py-8 text-center text-[#6F685A]">
                    <Bell className="mx-auto mb-1.5 h-5 w-5 text-[#8A6100]" />
                    Belum ada log notifikasi yang tercatat.
                  </td>
                </tr>
              ) : (
                logs.map((log) => (
                  <tr key={log.id}>
                    <td className="py-3.5">
                      <PastelBadge tone={log.channel === 'whatsapp' ? 'mint' : 'ice'}>
                        {log.channel === 'whatsapp' ? (
                          <MessageSquare className="h-3 w-3" />
                        ) : (
                          <Mail className="h-3 w-3" />
                        )}
                        <span className="uppercase">{log.channel}</span>
                      </PastelBadge>
                    </td>
                    <td className="py-3.5 font-mono font-semibold text-[#2A261E]">
                      {log.recipient}
                    </td>
                    <td className="py-3.5 font-semibold">{log.event_type}</td>
                    <td className="py-3.5">
                      <PastelBadge
                        tone={
                          log.status === 'sent'
                            ? 'mint'
                            : log.status === 'queued'
                              ? 'amber'
                              : 'peach'
                        }
                      >
                        {log.status}
                      </PastelBadge>
                    </td>
                    <td className="py-3.5 text-[#6F685A]">{formatDateTime(log.created_at)}</td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      </section>
    </div>
  );
};
