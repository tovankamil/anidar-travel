import React, { useCallback, useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import {
  Wallet,
  PiggyBank,
  Copy,
  Check,
  ShieldCheck,
  ArrowUpRight,
  Layers,
  CreditCard,
  CheckSquare,
  GitFork,
  Bell,
  Search,
  Eye,
  X,
  ChevronLeft,
  ChevronRight,
  Award,
  Clock,
  RefreshCw,
  Users,
} from 'lucide-react';
import { api } from '../../lib/api';
import { useAuthStore } from '../../store/authStore';
import { pickLocale, useLangStore, type AppLocale } from '../../store/langStore';
import { KabahBadge, PastelBadge, RankBadge } from '../../components/VeylixBadges';
import { AnimatedIDR } from '../../components/VeylixMotion';
import { formatDateTime, formatIDR, RANK_LABELS } from '../../lib/format';
import type {
  AdminDPBonusHistoryResponse,
  AgentBonusHistoryResponse,
  AgentDashboardData,
  ApiEnvelope,
  DPBonusHistoryItem,
  OnlineUsersResponse,
} from '../../types/api';

const WorldTimeBanner: React.FC<{ locale: AppLocale }> = ({ locale }) => {
  const [now, setNow] = useState(() => new Date());

  useEffect(() => {
    const timer = setInterval(() => setNow(new Date()), 1000);
    return () => clearInterval(timer);
  }, []);

  const dateLocale = pickLocale(locale, 'id-ID', 'en-GB', 'ar-SA');

  const formatZone = (tz: string) => {
    const time = new Intl.DateTimeFormat('en-GB', {
      timeZone: tz,
      hour: '2-digit',
      minute: '2-digit',
      second: '2-digit',
      hour12: false,
    }).format(now);
    const date = new Intl.DateTimeFormat(dateLocale, {
      timeZone: tz,
      weekday: 'short',
      day: '2-digit',
      month: 'short',
      year: 'numeric',
    }).format(now);
    return { time, date };
  };

  const jkt = formatZone('Asia/Jakarta');
  const makkah = formatZone('Asia/Riyadh');
  const madinah = formatZone('Asia/Riyadh');

  const zones = [
    {
      city: pickLocale(locale, 'Jakarta (WIB)', 'Jakarta (WIB)', 'جاكرتا (WIB)'),
      sub: pickLocale(locale, 'UTC+7 • Indonesia', 'UTC+7 • Indonesia', 'UTC+7 • إندونيسيا'),
      time: jkt.time,
      date: jkt.date,
      tone: 'bg-[#E3F0FB] text-[#1B5E91] border-[#C5E0F6]',
    },
    {
      city: pickLocale(locale, 'Mekkah Al-Mukarramah', 'Makkah Al-Mukarramah', 'مكة المكرمة'),
      sub: pickLocale(locale, 'UTC+3 • Saudi Arabia', 'UTC+3 • Saudi Arabia', 'UTC+3 • المملكة العربية السعودية'),
      time: makkah.time,
      date: makkah.date,
      tone: 'bg-[#FDF2C5] text-[#8A6100] border-[#F5DF8A]',
    },
    {
      city: pickLocale(locale, 'Madinah Al-Munawwarah', 'Madinah Al-Munawwarah', 'المدينة المنورة'),
      sub: pickLocale(locale, 'UTC+3 • Saudi Arabia', 'UTC+3 • Saudi Arabia', 'UTC+3 • المملكة العربية السعودية'),
      time: madinah.time,
      date: madinah.date,
      tone: 'bg-[#DFF5EA] text-[#0F6B46] border-[#BCEAD3]',
    },
  ];

  return (
    <section
      aria-label="Waktu Jakarta Mekkah Madinah"
      className="grid grid-cols-1 gap-3 sm:grid-cols-3"
    >
      {zones.map((z) => (
        <div
          key={z.city}
          className="veylix-card flex items-center justify-between gap-3 px-4 py-3.5"
        >
          <div className="min-w-0">
            <span
              className={`inline-flex items-center gap-1 rounded-full border px-2.5 py-0.5 text-[10px] font-bold ${z.tone}`}
            >
              <Clock className="h-3 w-3" />
              {z.city}
            </span>
            <p className="mt-1.5 truncate text-[11px] font-medium text-[#6F685A]">
              {z.date} • {z.sub}
            </p>
          </div>
          <p className="font-mono text-lg font-extrabold tracking-tight text-[#2A261E]">
            {z.time}
          </p>
        </div>
      ))}
    </section>
  );
};

const FIVE_POS_RULES = [
  {
    pos: 'Pos 1',
    label: 'Tabungan Umroh Jamaah',
    labelEn: 'Pilgrim Umrah Savings',
    labelAr: 'مدخرات العمرة للمعتمر',
    amountText: 'Rp 100.000',
    note: 'Tetap per DP (Masuk tabungan virtual)',
    noteEn: 'Fixed per DP (Virtual savings account)',
    noteAr: 'مبلغ ثابت لكل عربون (في حساب الادخار الافتراضي)',
    tone: 'mint' as const,
  },
  {
    pos: 'Pos 2',
    label: 'Merchandise Starter Kit',
    labelEn: 'Starter Kit Merchandise',
    labelAr: 'حقيبة المستلزمات الترحيبية',
    amountText: 'Rp 200.000 – Rp 350.000',
    note: 'Dinamis (tergantung upgrade G3–G5)',
    noteEn: 'Dynamic (depends on G3–G5 rank upgrade)',
    noteAr: 'متغير (حسب ترقية الأجيال G3–G5)',
    tone: 'ice' as const,
  },
  {
    pos: 'Pos 3',
    label: 'Cadangan Reward Pool',
    labelEn: 'Reward Pool Reserve',
    labelAr: 'احتياطي صندوق المكافآت',
    amountText: 'Rp 50.000',
    note: 'Tetap + buffer bila upline terputus',
    noteEn: 'Fixed + buffer when upline is unlinked',
    noteAr: 'مبلغ ثابت + احتياطي عند انقطاع الراعي الأعلى',
    tone: 'lavender' as const,
  },
  {
    pos: 'Pos 4',
    label: 'Ujroh Sponsor Langsung (G1)',
    labelEn: 'Direct Sponsor Ujroh (G1)',
    labelAr: 'أجرة الراعي المباشر (G1)',
    amountText: 'Rp 250.000',
    note: 'Tetap untuk pengajak langsung',
    noteEn: 'Fixed for direct referrer',
    noteAr: 'ثابت للمُحيل المباشر',
    tone: 'amber' as const,
  },
  {
    pos: 'Pos 5',
    label: 'Royalti Upline (G2–G5)',
    labelEn: 'Upline Royalty (G2–G5)',
    labelAr: 'مكافأة الأجيال العليا (G2–G5)',
    amountText: 'Rp 250.000 – Rp 400.000',
    note: 'G2 100k; G3–G5 50k (100k jika ≥ KD/M/ME)',
    noteEn: 'G2 100k; G3–G5 50k (100k if ≥ KD/M/ME)',
    noteAr: 'G2: 100k؛ G3–G5: 50k (100k إذا كان ≥ KD/M/ME)',
    tone: 'peach' as const,
  },
];

export const OverviewPage: React.FC = () => {
  const { user, agent } = useAuthStore();
  const locale = useLangStore((s) => s.locale);
  const isEn = locale === 'en';
  const [dashboard, setDashboard] = useState<AgentDashboardData | null>(null);
  const [copied, setCopied] = useState(false);

  // Admin/Finance DP Bonus History State
  const [adminHistory, setAdminHistory] = useState<AdminDPBonusHistoryResponse | null>(null);
  const [adminLoading, setAdminLoading] = useState(false);
  const [adminPage, setAdminPage] = useState(1);
  const [searchInput, setSearchInput] = useState('');
  const [searchQuery, setSearchQuery] = useState('');
  const [selectedTx, setSelectedTx] = useState<DPBonusHistoryItem | null>(null);

  // Agent Bonus History State
  const [agentHistory, setAgentHistory] = useState<AgentBonusHistoryResponse | null>(null);
  const [agentLoading, setAgentLoading] = useState(false);
  const [agentPage, setAgentPage] = useState(1);

  // Super Admin Online Mitra State
  const [onlineUsers, setOnlineUsers] = useState<OnlineUsersResponse | null>(null);
  const [onlineLoading, setOnlineLoading] = useState(false);

  const isAdminView = user?.role === 'super_admin' || user?.role === 'finance';
  const isSuperAdmin = user?.role === 'super_admin';
  const isAdminIt = user?.role === 'admin_it';
  const PAGE_LIMIT = 10;

  const fetchOnlineUsers = useCallback(async () => {
    if (!isSuperAdmin) return;
    setOnlineLoading(true);
    try {
      const res = await api.get<ApiEnvelope<OnlineUsersResponse>>('/admin/online-users');
      if (res.data?.data) {
        setOnlineUsers(res.data.data);
      }
    } catch {
      // Keep graceful empty state
    } finally {
      setOnlineLoading(false);
    }
  }, [isSuperAdmin]);

  const fetchAdminHistory = useCallback(async (page: number, search: string) => {
    setAdminLoading(true);
    try {
      const res = await api.get<ApiEnvelope<AdminDPBonusHistoryResponse>>(
        '/admin/commissions/history',
        { params: { page, limit: PAGE_LIMIT, search: search || undefined } }
      );
      if (res.data?.data) {
        setAdminHistory(res.data.data);
      }
    } catch {
      // Keep graceful empty state
    } finally {
      setAdminLoading(false);
    }
  }, []);

  const fetchAgentHistory = useCallback(async (page: number) => {
    setAgentLoading(true);
    try {
      const res = await api.get<ApiEnvelope<AgentBonusHistoryResponse>>(
        '/agents/commissions/history',
        { params: { page, limit: PAGE_LIMIT } }
      );
      if (res.data?.data) {
        setAgentHistory(res.data.data);
      }
    } catch {
      // Keep graceful empty state
    } finally {
      setAgentLoading(false);
    }
  }, []);

  useEffect(() => {
    if (!isAdminView && !isAdminIt) {
      api
        .get<ApiEnvelope<AgentDashboardData>>('/agents/dashboard')
        .then((res) => {
          if (res.data.data) setDashboard(res.data.data);
        })
        .catch(() => {
          // Fallback to store profile if offline/unseeded
        });
    }
  }, [isAdminView, isAdminIt]);

  useEffect(() => {
    if (isAdminIt) return;
    if (isAdminView) {
      fetchAdminHistory(adminPage, searchQuery);
    } else {
      fetchAgentHistory(agentPage);
    }
  }, [isAdminView, isAdminIt, adminPage, searchQuery, agentPage, fetchAdminHistory, fetchAgentHistory]);

  useEffect(() => {
    if (isSuperAdmin) {
      fetchOnlineUsers();
    }
  }, [isSuperAdmin, fetchOnlineUsers]);

  const referralCode = dashboard?.referral_code ?? agent?.referral_code ?? 'ANIDAR-NEW';
  const walletBalance = dashboard?.wallet_balance ?? agent?.wallet_balance ?? 0;
  const savingsBalance = dashboard?.savings_balance ?? agent?.savings_balance ?? 0;
  const hasCompletedUmrah =
    dashboard?.has_completed_umrah ?? agent?.has_completed_umrah ?? false;
  const rankCode = dashboard?.rank_code ?? agent?.rank_code ?? 'CNPB';
  const totalDirect = dashboard?.total_direct_syiar ?? 0;

  const handleCopyReferral = async () => {
    const shareText = dashboard?.referral_link || referralCode;
    try {
      await navigator.clipboard.writeText(shareText);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    } catch {
      setCopied(false);
    }
  };

  if (isAdminIt) {
    return (
      <div className="space-y-6">
        <WorldTimeBanner locale={locale} />
        <section className="veylix-card p-6 sm:p-8">
          <div className="flex flex-wrap items-center justify-between gap-4">
            <div>
              <PastelBadge tone="ice">
                <ShieldCheck className="h-3.5 w-3.5" />
                <span>IT Infrastructure • ADMIN_IT</span>
              </PastelBadge>
              <h1 className="mt-3 text-2xl font-extrabold tracking-tight text-[#2A261E]">
                {pickLocale(
                  locale,
                  'Pusat Kendali IT, WAF & Database',
                  'IT, WAF & Database Command Center',
                  'مركز قيادة تقنية المعلومات وجدار الحماية وقاعدة البيانات'
                )}
              </h1>
              <p className="mt-1 text-sm text-[#6F685A]">
                {pickLocale(
                  locale,
                  'Pantau telemetri server real-time, ancaman WAF/DDoS, log aktivitas pengguna, dan CRUD PostgreSQL.',
                  'Monitor real-time server telemetry, WAF/DDoS threats, user activity logs, and PostgreSQL CRUD.',
                  'راقب قياسات الخادم الفورية، وتهديدات WAF/DDoS، وسجلات نشاط المستخدمين، وإدارة PostgreSQL.'
                )}
              </p>
            </div>
            <Link
              to="/admin/it"
              className="inline-flex items-center gap-2 rounded-2xl bg-[#2A261E] px-5 py-3 text-xs font-bold text-[#FDE896] hover:scale-[1.01] transition-transform"
            >
              <span>
                {pickLocale(locale, 'Buka Pusat Admin IT', 'Open Admin IT Center', 'فتح مركز تقنية المعلومات')}
              </span>
              <ArrowUpRight className="h-4 w-4" />
            </Link>
          </div>
        </section>
      </div>
    );
  }

  if (isAdminView) {
    return (
      <div className="space-y-6">
        <WorldTimeBanner locale={locale} />
        {/* Admin Hero */}
        <section className="veylix-card p-6 sm:p-8">
          <div className="flex flex-wrap items-center justify-between gap-4">
            <div>
              <PastelBadge tone="ice">
                <ShieldCheck className="h-3.5 w-3.5" />
                <span>Command Center • {user?.role?.toUpperCase()}</span>
              </PastelBadge>
              <h1 className="mt-3 text-2xl font-extrabold tracking-tight text-[#2A261E]">
                {pickLocale(
                  locale,
                  'Ringkasan Ekosistem Anidar Travel',
                  'Anidar Travel Ecosystem Overview',
                  'نظرة عامة على منظومة أنيدار ترافل'
                )}
              </h1>
              <p className="mt-1 text-sm text-[#6F685A]">
                {pickLocale(
                  locale,
                  'Pantau arus DP masuk, distribusi 5 Pos Zero-Deficit, dan persetujuan keuangan Syariah.',
                  'Monitor incoming DP flow, 5-Post Zero-Deficit distribution, and Syariah finance approvals.',
                  'راقب تدفق العربون الوارد وتوزيع البنود الخمسة دون عجز واعتمادات المالية الشرعية.'
                )}
              </p>
            </div>
            <Link
              to="/admin/finance"
              className="inline-flex items-center gap-2 rounded-2xl bg-[#2A261E] px-5 py-3 text-xs font-bold text-[#FDE896] hover:scale-[1.01] transition-transform"
            >
              <span>
                {pickLocale(locale, 'Buka Antrean Finance', 'Open Finance Queue', 'فتح قائمة المالية')}
              </span>
              <ArrowUpRight className="h-4 w-4" />
            </Link>
          </div>

          {/* Quick Actions Ribbon */}
          <div className="mt-6 flex flex-wrap gap-2.5">
            <Link
              to="/admin/finance"
              className="inline-flex items-center gap-2 rounded-full border border-[#E4DEC9] bg-[#FDF2C5] px-4 py-2 text-xs font-bold text-[#8A6100]"
            >
              <CheckSquare className="h-3.5 w-3.5" />
              Approval Struk Manual
            </Link>
            {user?.role === 'super_admin' && (
              <Link
                to="/admin/genealogy"
                className="inline-flex items-center gap-2 rounded-full border border-[#E4DEC9] bg-[#DFF5EA] px-4 py-2 text-xs font-bold text-[#0F6B46]"
              >
                <GitFork className="h-3.5 w-3.5" />
                Verifikasi Badge Ka&apos;bah
              </Link>
            )}
            <Link
              to="/admin/notifications"
              className="inline-flex items-center gap-2 rounded-full border border-[#E4DEC9] bg-[#E3F0FB] px-4 py-2 text-xs font-bold text-[#1B5E91]"
            >
              <Bell className="h-3.5 w-3.5" />
              Log WA & e-Kwitansi
            </Link>
          </div>
        </section>

        {/* Super Admin: Online Mitra & Users (Live) */}
        {isSuperAdmin && (
          <section className="veylix-card p-6">
            <div className="flex flex-wrap items-center justify-between gap-3">
              <div className="flex items-center gap-2.5">
                <div className="flex h-9 w-9 items-center justify-center rounded-xl bg-[#DFF5EA] text-[#0F6B46]">
                  <Users className="h-4 w-4" />
                </div>
                <div>
                  <h2 className="text-base font-bold text-[#2A261E]">
                    {pickLocale(
                      locale,
                      'Mitra Sedang Online (Live)',
                      'Online Partners (Live)',
                      'الشركاء المتصلون الآن'
                    )}
                  </h2>
                  <p className="text-xs text-[#6F685A]">
                    {pickLocale(
                      locale,
                      'Daftar Mitra & user yang aktif dalam 5 menit terakhir.',
                      'Partners & users active within the last 5 minutes.',
                      'قائمة الشركاء والمستخدمين النشطين خلال آخر 5 دقائق.'
                    )}
                  </p>
                </div>
              </div>
              <div className="flex flex-wrap items-center gap-2">
                <PastelBadge tone="mint">
                  {onlineUsers?.mitra_online ?? 0} {isEn ? 'Online Partners' : 'Mitra Online'}
                </PastelBadge>
                <PastelBadge tone="ice">
                  {onlineUsers?.total_online ?? 0} {isEn ? 'Total Active' : 'Total Aktif'}
                </PastelBadge>
                <button
                  type="button"
                  onClick={fetchOnlineUsers}
                  disabled={onlineLoading}
                  className="inline-flex items-center gap-1.5 rounded-xl border border-[#E4DEC9] bg-white px-3 py-1.5 text-xs font-semibold text-[#2A261E] hover:bg-[#FAF7EE] disabled:opacity-50"
                >
                  <RefreshCw className={`h-3.5 w-3.5 ${onlineLoading ? 'animate-spin' : ''}`} />
                  <span>{isEn ? 'Refresh' : 'Muat Ulang'}</span>
                </button>
              </div>
            </div>

            {!Array.isArray(onlineUsers?.users) || onlineUsers.users.length === 0 ? (
              <p className="mt-4 text-xs text-[#6F685A]">
                {isEn
                  ? 'No active user sessions recorded in the last 5 minutes.'
                  : 'Belum ada sesi aktif dalam 5 menit terakhir.'}
              </p>
            ) : (
              <div className="mt-4 overflow-x-auto">
                <table className="w-full text-left text-xs">
                  <thead>
                    <tr className="border-b border-[#E4DEC9] text-[#6F685A]">
                      <th className="py-2 pr-3 font-semibold">{isEn ? 'Name / Email' : 'Nama / Email'}</th>
                      <th className="py-2 pr-3 font-semibold">Role</th>
                      <th className="py-2 pr-3 font-semibold">IP & {isEn ? 'Location' : 'Lokasi'}</th>
                      <th className="py-2 pr-3 font-semibold">{isEn ? 'Last Endpoint' : 'Endpoint Terakhir'}</th>
                      <th className="py-2 font-semibold">{isEn ? 'Last Seen' : 'Terakhir Aktif'}</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-[#F3EFE4]">
                    {onlineUsers.users.map((u) => (
                      <tr key={u.user_id} className="hover:bg-[#FAF7EE]">
                        <td className="py-2.5 pr-3">
                          <div className="flex items-center gap-2">
                            <span className="h-2 w-2 shrink-0 rounded-full bg-[#16A34A]" />
                            <div>
                              <p className="font-bold text-[#2A261E]">{u.name || '-'}</p>
                              <p className="text-[11px] text-[#6F685A]">{u.email || u.user_id}</p>
                            </div>
                          </div>
                        </td>
                        <td className="py-2.5 pr-3">
                          <PastelBadge tone={u.role === 'agent' || u.role === 'member' ? 'mint' : 'lavender'}>
                            {u.role}
                          </PastelBadge>
                        </td>
                        <td className="py-2.5 pr-3 font-mono text-[11px] text-[#4E483C]">
                          <div>{u.ip_address || '-'}</div>
                          {(u.city || u.country) && (
                            <div className="font-sans text-[10px] text-[#6F685A]">
                              {[u.city, u.country].filter(Boolean).join(', ')}
                            </div>
                          )}
                        </td>
                        <td className="py-2.5 pr-3 font-mono text-[11px] text-[#4E483C]">
                          {u.last_path || '-'}
                        </td>
                        <td className="py-2.5 text-[#6F685A]">{formatDateTime(u.last_seen_at)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </section>
        )}

        {/* Pipeline DP -> Verif -> Auto-Split -> Koper */}
        <section className="veylix-card p-6">
          <h2 className="text-base font-bold text-[#2A261E]">
            Pipeline Operasional Jamaah & Mitra
          </h2>
          <div className="mt-4 grid grid-cols-2 gap-3 sm:grid-cols-4">
            {[
              { step: '1. DP Masuk', desc: 'Invoice Rp 1.000.000', tone: 'bg-[#FDF2C5] text-[#8A6100]' },
              { step: '2. Verifikasi', desc: 'VA / QRIS / AI OCR', tone: 'bg-[#E3F0FB] text-[#1B5E91]' },
              { step: '3. Auto-Split', desc: '5 Pos Zero-Deficit', tone: 'bg-[#DFF5EA] text-[#0F6B46]' },
              { step: '4. Koper & Syiar', desc: 'Logistik & Aktivasi', tone: 'bg-[#EEE7FB] text-[#5A3A99]' },
            ].map((p) => (
              <div
                key={p.step}
                className="rounded-2xl border border-[#E4DEC9] bg-white p-4"
              >
                <span className={`inline-block rounded-full px-2.5 py-0.5 text-[11px] font-bold ${p.tone}`}>
                  {p.step}
                </span>
                <p className="mt-2 text-xs font-semibold text-[#6F685A]">{p.desc}</p>
              </div>
            ))}
          </div>
        </section>

        {/* 5 Pos Zero-Deficit Summary */}
        <section className="veylix-card p-6">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div>
              <h2 className="text-base font-bold text-[#2A261E]">
                {pickLocale(
                  locale,
                  'Ringkasan 5 Pos Zero-Deficit (Per DP Rp 1.000.000)',
                  '5-Post Zero-Deficit Summary (Per DP Rp 1,000,000)',
                  'ملخص البنود الخمسة دون عجز (لكل عربون 1,000,000 روبية)'
                )}
              </h2>
              <p className="mt-0.5 text-xs text-[#6F685A]">
                {pickLocale(
                  locale,
                  'Aturan resmi pemecahan Rp 1.000.000: total selalu tepat 100% tanpa defisit.',
                  'Official Rp 1,000,000 split rule: total is always exactly 100% with zero deficit.',
                  'القاعدة الرسمية لتوزيع 1,000,000 روبية: المجموع دائماً 100% بدقة دون أي عجز.'
                )}
              </p>
            </div>
            <PastelBadge tone="mint">
              {pickLocale(locale, '100% Seimbang (Rp 1.000.000)', '100% Balanced (Rp 1,000,000)', 'متوازن 100% (Rp 1,000,000)')}
            </PastelBadge>
          </div>
          <div className="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-5">
            {FIVE_POS_RULES.map((pos) => (
              <div
                key={pos.pos}
                className="rounded-2xl border border-[#E4DEC9] bg-white p-4"
              >
                <PastelBadge tone={pos.tone}>
                  {pos.pos}: {pickLocale(locale, pos.label, pos.labelEn, pos.labelAr)}
                </PastelBadge>
                <p className="mt-3 text-base font-extrabold text-[#2A261E]">
                  {pos.amountText}
                </p>
                <p className="mt-1 text-[11px] text-[#6F685A]">
                  {pickLocale(locale, pos.note, pos.noteEn, pos.noteAr)}
                </p>
              </div>
            ))}
          </div>

          {/* Total Akumulasi Real-Time dari Database */}
          {adminHistory?.summary && (
            <div className="mt-4 grid grid-cols-2 gap-3 rounded-2xl border border-[#E4DEC9] bg-[#EFECE3]/60 p-4 sm:grid-cols-3 lg:grid-cols-6">
              <div>
                <p className="text-[11px] font-semibold text-[#6F685A]">Total DP Lunas</p>
                <p className="mt-0.5 text-sm font-extrabold text-[#2A261E]">
                  {adminHistory.summary.total_paid_dp_count} Transaksi
                </p>
              </div>
              <div>
                <p className="text-[11px] font-semibold text-[#6F685A]">Akumulasi DP Masuk</p>
                <p className="mt-0.5 text-sm font-extrabold text-[#2A261E]">
                  {formatIDR(adminHistory.summary.total_dp_amount)}
                </p>
              </div>
              <div>
                <p className="text-[11px] font-semibold text-[#6F685A]">Total Pos 1 (Tabungan)</p>
                <p className="mt-0.5 text-sm font-extrabold text-[#0F6B46]">
                  {formatIDR(adminHistory.summary.total_pos1_savings)}
                </p>
              </div>
              <div>
                <p className="text-[11px] font-semibold text-[#6F685A]">Total Pos 2 (Merch)</p>
                <p className="mt-0.5 text-sm font-extrabold text-[#1B5E91]">
                  {formatIDR(adminHistory.summary.total_pos2_merchandise)}
                </p>
              </div>
              <div>
                <p className="text-[11px] font-semibold text-[#6F685A]">Total Pos 3 (Reward)</p>
                <p className="mt-0.5 text-sm font-extrabold text-[#5A3A99]">
                  {formatIDR(adminHistory.summary.total_pos3_reward_pool)}
                </p>
              </div>
              <div>
                <p className="text-[11px] font-semibold text-[#6F685A]">Total Pos 4–5 (Bonus)</p>
                <p className="mt-0.5 text-sm font-extrabold text-[#8A6100]">
                  {formatIDR(adminHistory.summary.total_pos45_commissions)}
                </p>
              </div>
            </div>
          )}
        </section>

        {/* Riwayat Pembayaran DP & Distribusi Bonus */}
        <section className="veylix-card p-6">
          <div className="flex flex-wrap items-center justify-between gap-3">
            <div>
              <h2 className="text-base font-bold text-[#2A261E]">
                Riwayat Pembayaran DP &amp; Distribusi Bonus
              </h2>
              <p className="mt-0.5 text-xs text-[#6F685A]">
                Audit lengkap setiap invoice DP lunas, pembayar, metode (Sistem Otomatis vs Manual Finance), dan penerima bonus G1–G5.
              </p>
            </div>
            <form
              onSubmit={(e) => {
                e.preventDefault();
                setAdminPage(1);
                setSearchQuery(searchInput);
              }}
              className="flex items-center gap-2"
            >
              <div className="relative">
                <Search className="pointer-events-none absolute left-3 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-[#6F685A]" />
                <input
                  type="text"
                  value={searchInput}
                  onChange={(e) => setSearchInput(e.target.value)}
                  placeholder="Cari invoice, nama, email..."
                  className="rounded-full border border-[#E4DEC9] bg-white py-1.5 pl-8 pr-3 text-xs text-[#2A261E] focus:border-[#2A261E] focus:outline-none"
                />
              </div>
              <button
                type="submit"
                className="rounded-full bg-[#2A261E] px-3.5 py-1.5 text-xs font-bold text-[#FDE896]"
              >
                Cari
              </button>
            </form>
          </div>

          <div className="mt-4 overflow-x-auto">
            <table className="w-full text-left text-xs">
              <thead>
                <tr className="border-b border-[#E4DEC9] text-[#6F685A]">
                  <th className="pb-3 font-semibold">Invoice No</th>
                  <th className="pb-3 font-semibold">Pembayar</th>
                  <th className="pb-3 font-semibold">Metode</th>
                  <th className="pb-3 font-semibold">Alokasi 5 Pos</th>
                  <th className="pb-3 font-semibold">Waktu Lunas</th>
                  <th className="pb-3 text-right font-semibold">Aksi</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-[#E4DEC9]/60">
                {adminLoading ? (
                  <tr>
                    <td colSpan={6} className="py-8 text-center text-[#6F685A]">
                      Memuat riwayat distribusi bonus...
                    </td>
                  </tr>
                ) : !adminHistory || adminHistory.items.length === 0 ? (
                  <tr>
                    <td colSpan={6} className="py-8 text-center text-[#6F685A]">
                      Belum ada transaksi DP lunas yang tercatat.
                    </td>
                  </tr>
                ) : (
                  adminHistory.items.map((item) => {
                    const isManual = item.payment_method === 'manual_atm';
                    return (
                      <tr key={item.transaction_id}>
                        <td className="py-3.5 font-mono font-bold text-[#2A261E]">
                          {item.invoice_no}
                        </td>
                        <td className="py-3.5">
                          <p className="font-bold text-[#2A261E]">{item.payer_name}</p>
                          <p className="text-[11px] text-[#6F685A]">
                            {item.payer_email} • {item.payer_phone}
                          </p>
                        </td>
                        <td className="py-3.5">
                          <PastelBadge tone={isManual ? 'amber' : 'mint'}>
                            {item.payment_source_label}
                          </PastelBadge>
                          {item.payment_channel && (
                            <p className="mt-1 text-[10px] text-[#6F685A]">
                              Channel: {item.payment_channel}
                            </p>
                          )}
                        </td>
                        <td className="py-3.5">
                          <div className="space-y-0.5 text-[11px]">
                            <p>Tabungan: <strong>{formatIDR(item.pos1_savings)}</strong></p>
                            <p>Merch: <strong>{formatIDR(item.pos2_merchandise)}</strong> • Reward: <strong>{formatIDR(item.pos3_reward_pool)}</strong></p>
                            <p className="text-[#0F6B46]">
                              Total Bonus: <strong>{formatIDR(item.total_commissions)}</strong>
                            </p>
                          </div>
                        </td>
                        <td className="py-3.5 text-[#6F685A]">
                          {item.paid_at ? formatDateTime(item.paid_at) : '-'}
                        </td>
                        <td className="py-3.5 text-right">
                          <button
                            type="button"
                            onClick={() => setSelectedTx(item)}
                            className="inline-flex items-center gap-1 rounded-full bg-[#E3F0FB] px-3 py-1.5 text-[11px] font-bold text-[#1B5E91] hover:bg-[#d1e7f9]"
                          >
                            <Eye className="h-3.5 w-3.5" />
                            Lihat Detail Bonus
                          </button>
                        </td>
                      </tr>
                    );
                  })
                )}
              </tbody>
            </table>
          </div>

          {adminHistory && adminHistory.total > PAGE_LIMIT && (
            <div className="mt-4 flex items-center justify-between border-t border-[#E4DEC9] pt-3 text-xs text-[#6F685A]">
              <span>
                Halaman {adminPage} dari {Math.ceil(adminHistory.total / PAGE_LIMIT)} ({adminHistory.total} data)
              </span>
              <div className="flex gap-2">
                <button
                  type="button"
                  disabled={adminPage <= 1}
                  onClick={() => setAdminPage((p) => Math.max(1, p - 1))}
                  className="inline-flex items-center gap-1 rounded-full border border-[#E4DEC9] bg-white px-3 py-1 font-bold text-[#2A261E] disabled:opacity-40"
                >
                  <ChevronLeft className="h-3.5 w-3.5" /> Prev
                </button>
                <button
                  type="button"
                  disabled={adminPage >= Math.ceil(adminHistory.total / PAGE_LIMIT)}
                  onClick={() => setAdminPage((p) => p + 1)}
                  className="inline-flex items-center gap-1 rounded-full border border-[#E4DEC9] bg-white px-3 py-1 font-bold text-[#2A261E] disabled:opacity-40"
                >
                  Next <ChevronRight className="h-3.5 w-3.5" />
                </button>
              </div>
            </div>
          )}
        </section>

        {/* Modal Detail Bonus G1-G5 */}
        {selectedTx && (
          <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4">
            <div className="w-full max-w-2xl rounded-3xl border border-[#E4DEC9] bg-[#FAF8F3] p-6 shadow-xl">
              <div className="flex items-start justify-between gap-4">
                <div>
                  <PastelBadge tone="ice">Detail Distribusi Bonus 5 Pos</PastelBadge>
                  <h3 className="mt-2 font-mono text-lg font-extrabold text-[#2A261E]">
                    {selectedTx.invoice_no}
                  </h3>
                  <p className="text-xs text-[#6F685A]">
                    Pembayar: <strong className="text-[#2A261E]">{selectedTx.payer_name}</strong> ({selectedTx.payer_email}) • {selectedTx.payment_source_label}
                  </p>
                </div>
                <button
                  type="button"
                  onClick={() => setSelectedTx(null)}
                  className="rounded-full bg-white p-2 text-[#6F685A] hover:text-[#2A261E]"
                  aria-label="Tutup Modal"
                >
                  <X className="h-4 w-4" />
                </button>
              </div>

              <div className="mt-4 grid grid-cols-2 gap-2.5 sm:grid-cols-4">
                <div className="rounded-2xl border border-[#E4DEC9] bg-white p-3">
                  <p className="text-[11px] text-[#6F685A]">Pos 1: Tabungan</p>
                  <p className="mt-1 text-sm font-extrabold text-[#0F6B46]">{formatIDR(selectedTx.pos1_savings)}</p>
                </div>
                <div className="rounded-2xl border border-[#E4DEC9] bg-white p-3">
                  <p className="text-[11px] text-[#6F685A]">Pos 2: Merchandise</p>
                  <p className="mt-1 text-sm font-extrabold text-[#1B5E91]">{formatIDR(selectedTx.pos2_merchandise)}</p>
                </div>
                <div className="rounded-2xl border border-[#E4DEC9] bg-white p-3">
                  <p className="text-[11px] text-[#6F685A]">Pos 3: Reward Pool</p>
                  <p className="mt-1 text-sm font-extrabold text-[#5A3A99]">{formatIDR(selectedTx.pos3_reward_pool)}</p>
                </div>
                <div className="rounded-2xl border border-[#E4DEC9] bg-white p-3">
                  <p className="text-[11px] text-[#6F685A]">Pos 4–5: Total Ujroh</p>
                  <p className="mt-1 text-sm font-extrabold text-[#8A6100]">{formatIDR(selectedTx.total_commissions)}</p>
                </div>
              </div>

              <div className="mt-4">
                <h4 className="text-xs font-bold uppercase tracking-wider text-[#6F685A]">
                  Penerima Bonus Ujroh (G1–G5)
                </h4>
                <div className="mt-2 max-h-60 space-y-2 overflow-y-auto">
                  {selectedTx.commissions.length === 0 ? (
                    <p className="rounded-2xl border border-dashed border-[#E4DEC9] bg-white p-4 text-center text-xs text-[#6F685A]">
                      Tidak ada penerima bonus (seluruh alokasi upline masuk ke Reward Pool).
                    </p>
                  ) : (
                    selectedTx.commissions.map((comm) => (
                      <div
                        key={`${comm.beneficiary_agent_id}-${comm.generation_level}`}
                        className="flex items-center justify-between rounded-2xl border border-[#E4DEC9] bg-white px-4 py-2.5 text-xs"
                      >
                        <div>
                          <div className="flex items-center gap-2">
                            <PastelBadge tone={comm.generation_level === 1 ? 'amber' : 'lavender'}>
                              G{comm.generation_level}
                            </PastelBadge>
                            <span className="font-bold text-[#2A261E]">{comm.beneficiary_name}</span>
                            <span className="font-mono text-[11px] text-[#6F685A]">
                              ({comm.beneficiary_referral_code})
                            </span>
                          </div>
                          <p className="mt-1 text-[11px] text-[#6F685A]">
                            Peringkat: <strong>{comm.rank_code}</strong>
                            {comm.is_rank_upgraded && ' • Bonus Upgrade Karir (+Rp 50.000)'}
                          </p>
                        </div>
                        <span className="text-sm font-extrabold text-[#0F6B46]">
                          {formatIDR(comm.amount)}
                        </span>
                      </div>
                    ))
                  )}
                </div>
              </div>
            </div>
          </div>
        )}
      </div>
    );
  }

  // Member / Agent / Jamaah View
  return (
    <div className="space-y-6">
      <WorldTimeBanner locale={locale} />
      {/* Greeting + Badges */}
      <section className="veylix-card p-6 sm:p-7">
        <div className="flex flex-wrap items-start justify-between gap-4">
          <div>
            <p className="text-xs font-semibold uppercase tracking-wider text-[#6F685A]">
              {pickLocale(locale, "Assalamu'alaikum,", "Assalamu'alaikum,", 'السلام عليكم،')}
            </p>
            <h1 className="mt-1 text-2xl font-extrabold tracking-tight text-[#2A261E]">
              {dashboard?.name ?? user?.name ?? 'Mitra Anidar'}
            </h1>
            <div className="mt-3 flex flex-wrap items-center gap-2">
              <KabahBadge hasCompletedUmrah={hasCompletedUmrah} />
              <RankBadge rank={`${rankCode} • ${RANK_LABELS[rankCode] ?? rankCode}`} />
            </div>
          </div>

          <div className="flex flex-wrap gap-2">
            <Link
              to="/payment"
              className="inline-flex items-center gap-1.5 rounded-full bg-[#FDE896] px-4 py-2 text-xs font-bold text-[#2A261E] shadow-xs hover:bg-[#f9df75]"
            >
              <CreditCard className="h-3.5 w-3.5" />
              {pickLocale(locale, 'Bayar DP Umroh', 'Pay Umrah DP', 'دفع عربون العمرة')}
            </Link>
            <Link
              to="/disbursement"
              className="inline-flex items-center gap-1.5 rounded-full bg-[#2A261E] px-4 py-2 text-xs font-bold text-[#FDE896]"
            >
              <Wallet className="h-3.5 w-3.5" />
              {hasCompletedUmrah
                ? pickLocale(locale, 'Tarik Ujroh 24/7', 'Withdraw Ujroh 24/7', 'سحب الأجرة 24/7')
                : pickLocale(locale, 'Konversi Tabungan', 'Convert to Savings', 'تحويل إلى الادخار')}
            </Link>
          </div>
        </div>
      </section>

      {/* Financial KPI Cards */}
      <section className="grid grid-cols-1 gap-4 md:grid-cols-3">
        <div className="veylix-card p-5">
          <div className="flex items-center justify-between">
            <span className="text-xs font-semibold text-[#6F685A]">
              {pickLocale(locale, 'Saldo Dompet Ujroh', 'Ujroh Wallet Balance', 'رصيد محفظة الأجرة')}
            </span>
            <div className="flex h-9 w-9 items-center justify-center rounded-xl bg-[#DFF5EA] text-[#0F6B46]">
              <Wallet className="h-4.5 w-4.5" />
            </div>
          </div>
          <p className="mt-3 text-2xl font-extrabold text-[#2A261E]">
            <AnimatedIDR value={walletBalance} />
          </p>
          <p className="mt-1 text-xs text-[#6F685A]">
            {hasCompletedUmrah
              ? pickLocale(
                  locale,
                  'Siap dicairkan 24/7 ke rekening terdaftar',
                  'Ready to withdraw 24/7 to registered bank',
                  'جاهز للسحب على مدار الساعة إلى حسابك البنكي'
                )
              : pickLocale(
                  locale,
                  'Dapat dikonversi ke Tabungan Umroh Anda',
                  'Can be converted to your Umrah Savings',
                  'يمكن تحويله إلى مدخرات العمرة الخاصة بك'
                )}
          </p>
        </div>

        <div className="veylix-card p-5">
          <div className="flex items-center justify-between">
            <span className="text-xs font-semibold text-[#6F685A]">
              {pickLocale(locale, 'Saldo Tabungan Umroh', 'Umrah Savings Balance', 'رصيد مدخرات العمرة')}
            </span>
            <div className="flex h-9 w-9 items-center justify-center rounded-xl bg-[#E3F0FB] text-[#1B5E91]">
              <PiggyBank className="h-4.5 w-4.5" />
            </div>
          </div>
          <p className="mt-3 text-2xl font-extrabold text-[#2A261E]">
            <AnimatedIDR value={savingsBalance} />
          </p>
          <p className="mt-1 text-xs text-[#6F685A]">
            {pickLocale(
              locale,
              'Akumulasi alokasi tabungan virtual & konversi ujroh',
              'Accumulated virtual savings allocation & ujroh conversion',
              'تراكم مخصصات الادخار الافتراضي وتحويلات الأجرة'
            )}
          </p>
        </div>

        <div className="veylix-card p-5">
          <div className="flex items-center justify-between">
            <span className="text-xs font-semibold text-[#6F685A]">
              {pickLocale(locale, 'Kode Referral Syiar', 'Syiar Referral Code', 'رمز إحالة الدعوة')}
            </span>
            <div className="flex h-9 w-9 items-center justify-center rounded-xl bg-[#FDF2C5] text-[#8A6100]">
              <Layers className="h-4.5 w-4.5" />
            </div>
          </div>
          <div className="mt-3 flex items-center justify-between gap-2 rounded-2xl border border-[#E4DEC9] bg-white px-3.5 py-2">
            <span className="font-mono text-sm font-bold text-[#2A261E]">
              {referralCode}
            </span>
            <button
              type="button"
              onClick={handleCopyReferral}
              className="inline-flex items-center gap-1 rounded-xl bg-[#EAE4D6] px-2.5 py-1 text-xs font-bold text-[#2A261E] hover:bg-[#FDE896]"
            >
              {copied ? <Check className="h-3.5 w-3.5 text-[#0F6B46]" /> : <Copy className="h-3.5 w-3.5" />}
              <span>
                {copied
                  ? pickLocale(locale, 'Tersalin', 'Copied', 'تم النسخ')
                  : pickLocale(locale, 'Salin', 'Copy', 'نسخ')}
              </span>
            </button>
          </div>
          <div className="mt-2 flex flex-wrap items-center justify-between gap-2 text-xs text-[#6F685A]">
            <p>
              {pickLocale(locale, 'Total Syiar Langsung:', 'Total Direct Referrals:', 'إجمالي الإحالات المباشرة:')}{' '}
              <span className="font-bold text-[#2A261E]">
                {totalDirect} {pickLocale(locale, 'Jamaah / Mitra', 'Pilgrims / Partners', 'معتمر / شريك')}
              </span>
            </p>
          </div>
        </div>
      </section>

      {/* Riwayat Bonus Ujroh Saya (Patuh Blind Tree Policy) */}
      <section className="veylix-card p-6">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div>
            <h2 className="text-base font-bold text-[#2A261E]">
              Riwayat Bonus Ujroh Saya
            </h2>
            <p className="mt-0.5 text-xs text-[#6F685A]">
              Transparansi setiap bonus yang masuk ke dompet Anda beserta nomor invoice dan sumber pembayarannya.
            </p>
          </div>
          <PastelBadge tone="mint">
            <Award className="h-3 w-3" />
            Total: {agentHistory?.total ?? 0} Bonus
          </PastelBadge>
        </div>

        <div className="mt-4 overflow-x-auto">
          <table className="w-full text-left text-xs">
            <thead>
              <tr className="border-b border-[#E4DEC9] text-[#6F685A]">
                <th className="pb-3 font-semibold">Dari Invoice</th>
                <th className="pb-3 font-semibold">Pembayar DP</th>
                <th className="pb-3 font-semibold">Sumber Bayar</th>
                <th className="pb-3 font-semibold">Generasi</th>
                <th className="pb-3 font-semibold">Nominal Bonus</th>
                <th className="pb-3 font-semibold">Waktu Masuk</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-[#E4DEC9]/60">
              {agentLoading ? (
                <tr>
                  <td colSpan={6} className="py-8 text-center text-[#6F685A]">
                    Memuat riwayat bonus ujroh...
                  </td>
                </tr>
              ) : !agentHistory || agentHistory.items.length === 0 ? (
                <tr>
                  <td colSpan={6} className="py-8 text-center text-[#6F685A]">
                    Belum ada riwayat bonus ujroh yang masuk.
                  </td>
                </tr>
              ) : (
                agentHistory.items.map((item) => (
                  <tr key={item.commission_id}>
                    <td className="py-3.5 font-mono font-bold text-[#2A261E]">
                      {item.invoice_no}
                    </td>
                    <td className="py-3.5">
                      <p className="font-bold text-[#2A261E]">{item.payer_name}</p>
                      <p className="text-[11px] text-[#6F685A]">{item.payer_phone}</p>
                    </td>
                    <td className="py-3.5">
                      <PastelBadge
                        tone={item.payment_method === 'manual_atm' ? 'amber' : 'mint'}
                      >
                        {item.payment_source_label}
                      </PastelBadge>
                    </td>
                    <td className="py-3.5">
                      <PastelBadge tone={item.generation_level === 1 ? 'amber' : 'lavender'}>
                        G{item.generation_level}
                        {item.is_rank_upgraded ? ' • Upgrade' : ''}
                      </PastelBadge>
                    </td>
                    <td className="py-3.5 font-extrabold text-[#0F6B46]">
                      {formatIDR(item.amount)}
                    </td>
                    <td className="py-3.5 text-[#6F685A]">
                      {formatDateTime(item.paid_at || item.created_at)}
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>

        {agentHistory && agentHistory.total > PAGE_LIMIT && (
          <div className="mt-4 flex items-center justify-between border-t border-[#E4DEC9] pt-3 text-xs text-[#6F685A]">
            <span>
              Halaman {agentPage} dari {Math.ceil(agentHistory.total / PAGE_LIMIT)}
            </span>
            <div className="flex gap-2">
              <button
                type="button"
                disabled={agentPage <= 1}
                onClick={() => setAgentPage((p) => Math.max(1, p - 1))}
                className="inline-flex items-center gap-1 rounded-full border border-[#E4DEC9] bg-white px-3 py-1 font-bold text-[#2A261E] disabled:opacity-40"
              >
                <ChevronLeft className="h-3.5 w-3.5" /> Prev
              </button>
              <button
                type="button"
                disabled={agentPage >= Math.ceil(agentHistory.total / PAGE_LIMIT)}
                onClick={() => setAgentPage((p) => p + 1)}
                className="inline-flex items-center gap-1 rounded-full border border-[#E4DEC9] bg-white px-3 py-1 font-bold text-[#2A261E] disabled:opacity-40"
              >
                Next <ChevronRight className="h-3.5 w-3.5" />
              </button>
            </div>
          </div>
        )}
      </section>
    </div>
  );
};
