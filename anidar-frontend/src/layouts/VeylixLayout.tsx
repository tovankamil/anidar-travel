import React, { useEffect, useState } from 'react';
import { NavLink, Outlet, useLocation, useNavigate } from 'react-router-dom';
import { AnimatePresence, motion } from 'framer-motion';
import {
  LayoutDashboard,
  CreditCard,
  Wallet,
  CheckSquare,
  GitFork,
  Bell,
  LogOut,
  Search,
  Menu,
  X,
  Sparkles,
  ShieldCheck,
  Volume2,
  ScanLine,
  ShieldAlert,
  ShoppingBag,
  Truck,
  Plane,
  UserCog,
  Download,
  ServerCog,
  Trophy,
} from 'lucide-react';
import { useAuthStore } from '../store/authStore';
import { pickLocale, useLangStore } from '../store/langStore';
import { LanguageSwitcher } from '../components/LanguageSwitcher';
import { KabahBadge, RankBadge } from '../components/VeylixBadges';
import { formatIDR, ROLE_LABELS } from '../lib/format';
import type { UserRole } from '../types/api';

interface NavItem {
  menuKey: string;
  to: string;
  label: string;
  labelEn: string;
  labelAr: string;
  shortLabel: string;
  shortLabelEn: string;
  shortLabelAr: string;
  icon: React.FC<{ className?: string }>;
  roles?: UserRole[];
  hidden?: boolean;
}

const ROLE_LABELS_EN: Record<string, string> = {
  super_admin: 'Super Admin',
  admin_it: 'IT & Security Admin',
  finance: 'Syariah Finance',
  logistics: 'Logistics & Luggage',
  agent: 'Syariah Partner',
  jamaah: 'Umrah Pilgrim',
};

const ROLE_LABELS_AR: Record<string, string> = {
  super_admin: 'المشرف العام',
  admin_it: 'مسؤول تقنية المعلومات والأمن',
  finance: 'المالية الشرعية',
  logistics: 'اللوجستيات والأمتعة',
  agent: 'شريك شرعي',
  jamaah: 'معتمر',
};

const NAV_ITEMS: NavItem[] = [
  {
    menuKey: 'dashboard',
    to: '/dashboard',
    label: 'Ringkasan',
    labelEn: 'Overview',
    labelAr: 'نظرة عامة',
    shortLabel: 'Beranda',
    shortLabelEn: 'Home',
    shortLabelAr: 'الرئيسية',
    icon: LayoutDashboard,
  },
  {
    menuKey: 'admin_genealogy',
    to: '/leaderboard',
    label: 'Leader Board',
    labelEn: 'Leader Board',
    labelAr: 'لوحة الصدارة',
    shortLabel: 'Peringkat',
    shortLabelEn: 'Ranks',
    shortLabelAr: 'الصدارة',
    icon: Trophy,
    roles: ['super_admin'],
  },
  {
    menuKey: 'packages',
    to: '/packages',
    label: 'Paket Umroh',
    labelEn: 'Umrah Packages',
    labelAr: 'باقات العمرة',
    shortLabel: 'Paket',
    shortLabelEn: 'Packages',
    shortLabelAr: 'الباقات',
    icon: Plane,
    roles: ['agent', 'jamaah'],
  },
  {
    menuKey: 'payment',
    to: '/payment',
    label: 'Pembayaran DP',
    labelEn: 'DP Payment',
    labelAr: 'دفع العربون',
    shortLabel: 'Bayar DP',
    shortLabelEn: 'Pay DP',
    shortLabelAr: 'الدفع',
    icon: CreditCard,
    roles: ['agent', 'jamaah'],
  },
  {
    menuKey: 'disbursement',
    to: '/disbursement',
    label: 'Pencairan & Tabungan',
    labelEn: 'Disbursement & Savings',
    labelAr: 'الصرف والادخار',
    shortLabel: 'Dompet',
    shortLabelEn: 'Wallet',
    shortLabelAr: 'المحفظة',
    icon: Wallet,
    roles: ['agent', 'jamaah'],
  },
  {
    menuKey: 'voice_doa',
    to: '/voice-doa',
    label: "Voice Doa Ka'bah",
    labelEn: "Ka'bah Voice Dua",
    labelAr: 'أدعية الكعبة الصوتية',
    shortLabel: 'Voice Doa',
    shortLabelEn: 'Voice Dua',
    shortLabelAr: 'الأدعية',
    icon: Volume2,
    roles: ['agent', 'jamaah'],
  },
  {
    menuKey: 'passport_ocr',
    to: '/passport-ocr',
    label: 'AI OCR Paspor',
    labelEn: 'AI Passport OCR',
    labelAr: 'مسح الجواز بالذكاء الاصطناعي',
    shortLabel: 'Paspor',
    shortLabelEn: 'Passport',
    shortLabelAr: 'الجواز',
    icon: ScanLine,
    hidden: true,
  },
  {
    menuKey: 'shop',
    to: '/shop',
    label: 'Toko Ibadah',
    labelEn: 'Worship Shop',
    labelAr: 'متجر العبادة',
    shortLabel: 'Toko',
    shortLabelEn: 'Shop',
    shortLabelAr: 'المتجر',
    icon: ShoppingBag,
    roles: ['agent', 'jamaah'],
  },
  {
    menuKey: 'profile',
    to: '/profile',
    label: 'Profil & Keamanan',
    labelEn: 'Profile & Security',
    labelAr: 'الملف الشخصي والأمان',
    shortLabel: 'Profil',
    shortLabelEn: 'Profile',
    shortLabelAr: 'حسابي',
    icon: UserCog,
  },
  {
    menuKey: 'admin_finance',
    to: '/admin/finance',
    label: 'Approval Finance',
    labelEn: 'Finance Approval',
    labelAr: 'اعتماد المالية',
    shortLabel: 'Finance',
    shortLabelEn: 'Finance',
    shortLabelAr: 'المالية',
    icon: CheckSquare,
    roles: ['super_admin', 'finance'],
  },
  {
    menuKey: 'admin_logistics',
    to: '/admin/logistics',
    label: 'Logistik Pengiriman',
    labelEn: 'Shipping Logistics',
    labelAr: 'لوجستيات الشحن',
    shortLabel: 'Logistik',
    shortLabelEn: 'Logistics',
    shortLabelAr: 'اللوجستيات',
    icon: Truck,
    roles: ['logistics', 'super_admin'],
  },
  {
    menuKey: 'admin_genealogy',
    to: '/admin/genealogy',
    label: 'Genealogi & Ka\'bah',
    labelEn: 'Genealogy & Ka\'bah',
    labelAr: 'شجرة الشركاء والكعبة',
    shortLabel: 'Jaringan',
    shortLabelEn: 'Network',
    shortLabelAr: 'الشبكة',
    icon: GitFork,
    roles: ['super_admin'],
  },
  {
    menuKey: 'admin_fraud',
    to: '/admin/fraud',
    label: 'Fraud Control',
    labelEn: 'Fraud Control',
    labelAr: 'مراقبة الاحتيال',
    shortLabel: 'Fraud',
    shortLabelEn: 'Fraud',
    shortLabelAr: 'الاحتيال',
    icon: ShieldAlert,
    roles: ['super_admin'],
  },
  {
    menuKey: 'admin_it',
    to: '/admin/it',
    label: 'IT, WAF & Database',
    labelEn: 'IT, WAF & Database',
    labelAr: 'تقنية المعلومات وجدار الحماية',
    shortLabel: 'IT & WAF',
    shortLabelEn: 'IT & WAF',
    shortLabelAr: 'تقنية',
    icon: ServerCog,
    roles: ['admin_it', 'super_admin'],
  },
  {
    menuKey: 'admin_notifications',
    to: '/admin/notifications',
    label: 'Log Notifikasi',
    labelEn: 'Notification Logs',
    labelAr: 'سجل الإشعارات',
    shortLabel: 'Log WA',
    shortLabelEn: 'WA Logs',
    shortLabelAr: 'الإشعارات',
    icon: Bell,
    roles: ['super_admin', 'finance'],
  },
];

interface BeforeInstallPromptEvent extends Event {
  prompt: () => Promise<void>;
  userChoice: Promise<{ outcome: 'accepted' | 'dismissed'; platform: string }>;
}

export const VeylixLayout: React.FC = () => {
  const { user, agent, allowedMenus, logout } = useAuthStore();
  const { locale } = useLangStore();
  const navigate = useNavigate();
  const location = useLocation();
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [searchQuery, setSearchQuery] = useState('');
  const [installPrompt, setInstallPrompt] = useState<BeforeInstallPromptEvent | null>(null);

  useEffect(() => {
    const handleBeforeInstallPrompt = (e: Event) => {
      e.preventDefault();
      setInstallPrompt(e as BeforeInstallPromptEvent);
    };
    const handleAppInstalled = () => {
      setInstallPrompt(null);
    };
    window.addEventListener('beforeinstallprompt', handleBeforeInstallPrompt);
    window.addEventListener('appinstalled', handleAppInstalled);
    return () => {
      window.removeEventListener('beforeinstallprompt', handleBeforeInstallPrompt);
      window.removeEventListener('appinstalled', handleAppInstalled);
    };
  }, []);

  const handleInstallPwa = async () => {
    if (!installPrompt) return;
    await installPrompt.prompt();
    await installPrompt.userChoice;
    setInstallPrompt(null);
  };

  const role = user?.role ?? 'jamaah';
  const visibleNav = NAV_ITEMS.filter((item) => {
    if (item.hidden) return false;
    if (Array.isArray(allowedMenus)) {
      return allowedMenus.includes(item.menuKey);
    }
    return !item.roles || item.roles.includes(role);
  });

  const handleLogout = () => {
    logout();
    navigate('/login');
  };

  const isMember = role === 'agent' || role === 'jamaah';
  const roleLabel = pickLocale(
    locale,
    ROLE_LABELS[role] ?? role,
    ROLE_LABELS_EN[role] ?? role,
    ROLE_LABELS_AR[role] ?? role
  );

  return (
    <div className="min-h-screen bg-[#EFECE3] text-[#2A261E] pb-20 lg:pb-4">
      <div className="flex w-full gap-4 p-3 sm:p-4 lg:gap-5 lg:p-4">
        {/* Desktop Floating Detached Sidebar */}
        <aside className="hidden lg:flex lg:w-64 xl:w-[260px] lg:shrink-0 lg:flex-col lg:sticky lg:top-4 lg:h-[calc(100vh-2rem)] rounded-[24px] bg-[#EAE4D6] border border-[#E4DEC9] p-4 shadow-[0_12px_30px_-16px_rgba(42,38,30,0.14)]">
          {/* Brand */}
          <div className="flex items-center gap-3 px-2 pb-5 border-b border-[#E4DEC9]">
            <div className="flex h-11 w-11 items-center justify-center rounded-2xl bg-[#2A261E] text-[#FDE896] shadow-sm">
              <Sparkles className="h-5 w-5" />
            </div>
            <div>
              <div className="text-base font-extrabold tracking-tight text-[#2A261E]">
                {pickLocale(locale, 'Anidar Travel', 'Anidar Travel', 'أنيدار ترافل')}
              </div>
              <div className="text-[11px] font-semibold uppercase tracking-wider text-[#6F685A]">
                {pickLocale(locale, 'Smart Syariah Ecosystem', 'Smart Syariah Ecosystem', 'المنظومة الشرعية الذكية')}
              </div>
            </div>
          </div>

          {/* Navigation */}
          <nav className="mt-5 flex-1 space-y-1.5 overflow-y-auto pr-1">
            {visibleNav.map((item) => {
              const Icon = item.icon;
              return (
                <NavLink
                  key={item.to}
                  to={item.to}
                  className={({ isActive }) =>
                    `flex items-center gap-3 rounded-2xl px-4 py-3 text-sm font-semibold transition-all ${
                      isActive
                        ? 'bg-[#FDE896] text-[#2A261E] shadow-xs'
                        : 'text-[#5A5346] hover:bg-[#FBF9F4]/70 hover:text-[#2A261E]'
                    }`
                  }
                >
                  <Icon className="h-4.5 w-4.5 shrink-0" />
                  <span>{pickLocale(locale, item.label, item.labelEn, item.labelAr)}</span>
                </NavLink>
              );
            })}
          </nav>

          {/* Bottom User Summary */}
          <div className="mt-4 rounded-2xl bg-[#FBF9F4] border border-[#E4DEC9] p-3.5">
            <div className="flex items-center justify-between gap-2">
              <div className="min-w-0">
                <p className="truncate text-sm font-bold text-[#2A261E]">
                  {user?.name ?? 'Mitra Anidar'}
                </p>
                <p className="truncate text-xs text-[#6F685A]">
                  {roleLabel}
                </p>
              </div>
              {agent && <RankBadge rank={agent.rank_code} />}
            </div>
            {installPrompt && (
              <button
                type="button"
                onClick={handleInstallPwa}
                className="mt-2.5 flex w-full items-center justify-center gap-2 rounded-xl border border-[#E4DEC9] bg-white/80 px-3 py-2 text-xs font-semibold text-[#5A5346] hover:bg-[#FDE896]/50 hover:text-[#2A261E] transition-colors"
              >
                <Download className="h-3.5 w-3.5" />
                {pickLocale(locale, 'Install App (PWA)', 'Install App (PWA)', 'تثبيت التطبيق (PWA)')}
              </button>
            )}
            <button
              type="button"
              onClick={handleLogout}
              className="mt-2.5 flex w-full items-center justify-center gap-2 rounded-xl border border-[#E4DEC9] bg-[#EAE4D6]/60 px-3 py-2 text-xs font-semibold text-[#9E4221] hover:bg-[#FCE8DF] transition-colors"
            >
              <LogOut className="h-3.5 w-3.5" />
              {pickLocale(locale, 'Keluar Sesi', 'Sign Out', 'تسجيل الخروج')}
            </button>
          </div>
        </aside>

        {/* Main Content Column */}
        <div className="flex min-w-0 flex-1 flex-col gap-5">
          {/* Floating Pill Topbar */}
          <header className="sticky top-3 z-30 flex items-center justify-between gap-3 rounded-full bg-[#FBF9F4]/95 backdrop-blur-md border border-[#E4DEC9] px-4 py-2.5 shadow-[0_8px_24px_-12px_rgba(42,38,30,0.12)]">
            <div className="flex items-center gap-2.5">
              <button
                type="button"
                aria-label="Buka Menu"
                onClick={() => setDrawerOpen(true)}
                className="flex h-9 w-9 items-center justify-center rounded-full bg-[#EAE4D6] text-[#2A261E] lg:hidden"
              >
                <Menu className="h-4.5 w-4.5" />
              </button>
              <div className="relative hidden sm:block">
                <Search className="pointer-events-none absolute start-3.5 top-1/2 h-4 w-4 -translate-y-1/2 text-[#6F685A]" />
                <input
                  type="text"
                  value={searchQuery}
                  onChange={(e) => setSearchQuery(e.target.value)}
                  placeholder={pickLocale(
                    locale,
                    'Cari invoice, kode mitra, atau menu...',
                    'Search invoice, partner code, or menu...',
                    'ابحث عن الفاتورة أو رمز الشريك أو القائمة...'
                  )}
                  className="w-60 xl:w-80 rounded-full border border-[#E4DEC9] bg-[#EFECE3]/60 py-1.5 ps-9 pe-4 text-xs font-medium text-[#2A261E] placeholder-[#6F685A] focus:border-[#D9A404] focus:bg-white focus:outline-none"
                />
              </div>
              <span className="text-sm font-extrabold text-[#2A261E] sm:hidden">
                Anidar Travel
              </span>
            </div>

            {/* KPI Pills + Profile Chip */}
            <div className="flex items-center gap-2">
              {isMember && agent ? (
                <>
                  <div className="hidden md:flex items-center gap-1.5 rounded-full bg-[#DFF5EA] px-3 py-1.5 text-xs font-bold text-[#0F6B46]">
                    <span>Ujroh:</span>
                    <span>{formatIDR(agent.wallet_balance)}</span>
                  </div>
                  <div className="hidden sm:block">
                    <KabahBadge hasCompletedUmrah={agent.has_completed_umrah} compact />
                  </div>
                </>
              ) : (
                <div className="hidden md:flex items-center gap-1.5 rounded-full bg-[#E3F0FB] px-3 py-1.5 text-xs font-bold text-[#1B5E91]">
                  <ShieldCheck className="h-3.5 w-3.5" />
                  <span>Zero-Deficit Engine Active</span>
                </div>
              )}

              <LanguageSwitcher compact />

              <NavLink
                to="/profile"
                title="Profil & Keamanan"
                className="flex items-center gap-2 rounded-full border border-[#E4DEC9] bg-[#EAE4D6]/70 py-1 pl-1.5 pr-3 transition-colors hover:bg-[#FDE896]/60"
              >
                <div className="flex h-7 w-7 items-center justify-center rounded-full bg-[#FDE896] text-xs font-extrabold text-[#2A261E]">
                  {(user?.name ?? 'A').charAt(0).toUpperCase()}
                </div>
                <span className="hidden sm:inline max-w-[120px] truncate text-xs font-bold text-[#2A261E]">
                  {user?.name ?? 'User'}
                </span>
              </NavLink>
            </div>
          </header>

          {/* Page Outlet */}
          <main className="min-w-0 flex-1">
            <AnimatePresence mode="wait">
              <motion.div
                key={location.pathname}
                initial={{ opacity: 0, y: 8 }}
                animate={{ opacity: 1, y: 0 }}
                exit={{ opacity: 0, y: -4 }}
                transition={{ duration: 0.22, ease: 'easeOut' }}
              >
                <Outlet />
              </motion.div>
            </AnimatePresence>
          </main>
        </div>
      </div>

      {/* Mobile Drawer */}
      {drawerOpen && (
        <div className="fixed inset-0 z-50 flex lg:hidden">
          <div
            className="fixed inset-0 bg-[#2A261E]/40 backdrop-blur-xs"
            onClick={() => setDrawerOpen(false)}
          />
          <div className="relative z-10 flex w-72 flex-col bg-[#EAE4D6] p-5 shadow-2xl">
            <div className="flex items-center justify-between pb-4 border-b border-[#E4DEC9]">
              <div className="flex items-center gap-2.5">
                <div className="flex h-9 w-9 items-center justify-center rounded-xl bg-[#2A261E] text-[#FDE896]">
                  <Sparkles className="h-4 w-4" />
                </div>
                <span className="font-extrabold text-[#2A261E]">Anidar Travel</span>
              </div>
              <button
                type="button"
                aria-label="Tutup Menu"
                onClick={() => setDrawerOpen(false)}
                className="rounded-full p-1.5 text-[#6F685A] hover:bg-[#FBF9F4]"
              >
                <X className="h-5 w-5" />
              </button>
            </div>

            <nav className="mt-4 flex-1 space-y-1.5 overflow-y-auto pr-1">
              {(() => {
                const bottomRoutes = new Set(visibleNav.slice(0, 4).map((i) => i.to));
                const drawerItems = visibleNav.filter((item) => !bottomRoutes.has(item.to));
                if (drawerItems.length === 0) {
                  return (
                    <p className="rounded-2xl border border-[#E4DEC9] bg-[#FBF9F4]/80 px-4 py-3 text-xs text-[#6F685A]">
                      {pickLocale(
                        locale,
                        'Semua menu aktif sudah tersedia pada navigasi tab di bawah.',
                        'All active menus are already available in the bottom navigation tabs.',
                        'جميع القوائم النشطة متوفرة في شريط التنقل السفلي.'
                      )}
                    </p>
                  );
                }
                return drawerItems.map((item) => {
                  const Icon = item.icon;
                  return (
                    <NavLink
                      key={item.to}
                      to={item.to}
                      onClick={() => setDrawerOpen(false)}
                      className={({ isActive }) =>
                        `flex items-center gap-3 rounded-2xl px-4 py-3 text-sm font-semibold transition-colors ${
                          isActive
                            ? 'bg-[#FDE896] text-[#2A261E]'
                            : 'text-[#5A5346] hover:bg-[#FBF9F4]/70'
                        }`
                      }
                    >
                      <Icon className="h-4.5 w-4.5 shrink-0" />
                      <span className="truncate">
                        {pickLocale(locale, item.label, item.labelEn, item.labelAr)}
                      </span>
                    </NavLink>
                  );
                });
              })()}
            </nav>

            {installPrompt && (
              <button
                type="button"
                onClick={handleInstallPwa}
                className="mt-3 flex items-center justify-center gap-2 rounded-2xl border border-[#E4DEC9] bg-white/80 px-4 py-2.5 text-xs font-semibold text-[#5A5346]"
              >
                <Download className="h-4 w-4" />
                {pickLocale(locale, 'Install App (PWA)', 'Install App (PWA)', 'تثبيت التطبيق (PWA)')}
              </button>
            )}

            <button
              type="button"
              onClick={handleLogout}
              className="mt-3 flex items-center justify-center gap-2 rounded-2xl bg-[#FCE8DF] px-4 py-3 text-sm font-bold text-[#9E4221]"
            >
              <LogOut className="h-4 w-4" />
              {pickLocale(locale, 'Keluar', 'Sign Out', 'تسجيل الخروج')}
            </button>
          </div>
        </div>
      )}

      {/* Mobile-First Sticky Bottom Navigation Bar */}
      <nav
        aria-label={pickLocale(locale, 'Navigasi Bawah', 'Bottom Navigation', 'شريط التنقل السفلي')}
        className="fixed bottom-0 left-0 right-0 z-40 border-t border-[#E4DEC9] bg-[#FBF9F4]/95 backdrop-blur-md px-2 py-1.5 lg:hidden"
      >
        <div className="mx-auto grid max-w-lg grid-flow-col auto-cols-fr gap-1">
          {visibleNav.slice(0, 4).map((item) => {
            const Icon = item.icon;
            return (
              <NavLink
                key={item.to}
                to={item.to}
                className={({ isActive }) =>
                  `flex min-w-0 flex-col items-center justify-center gap-0.5 rounded-2xl px-2 py-1.5 text-[11px] font-semibold transition-colors ${
                    isActive
                      ? 'bg-[#FDE896] text-[#2A261E]'
                      : 'text-[#6F685A] hover:bg-[#EAE4D6]/60'
                  }`
                }
              >
                <Icon className="h-4.5 w-4.5 shrink-0" />
                <span className="max-w-full truncate">
                  {pickLocale(locale, item.shortLabel, item.shortLabelEn, item.shortLabelAr)}
                </span>
              </NavLink>
            );
          })}
        </div>
      </nav>
    </div>
  );
};
