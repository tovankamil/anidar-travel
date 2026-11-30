import React, { useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { Sparkles, Lock, User, ArrowRight, AlertCircle } from 'lucide-react';
import { useAuthStore } from '../../store/authStore';
import { pickLocale, useLangStore } from '../../store/langStore';
import { LanguageSwitcher } from '../../components/LanguageSwitcher';

export const LoginPage: React.FC = () => {
  const navigate = useNavigate();
  const { login, isLoading, error, clearError } = useAuthStore();
  const { locale } = useLangStore();
  const [identifier, setIdentifier] = useState('');
  const [password, setPassword] = useState('');

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    clearError();
    if (!identifier.trim() || !password) return;
    try {
      await login(identifier.trim(), password);
      const loggedUser = useAuthStore.getState().user;
      navigate(loggedUser?.role === 'admin_it' ? '/admin/it' : '/dashboard');
    } catch {
      // handled by store
    }
  };

  return (
    <div
      className="relative flex min-h-screen items-center justify-center overflow-hidden bg-[#0F172A] bg-cover bg-center bg-no-repeat px-4 py-10"
      style={{ backgroundImage: "url('/images/login-bg.jpg')" }}
    >
      <video
        autoPlay
        loop
        muted
        playsInline
        preload="metadata"
        poster="/images/login-bg.jpg"
        aria-hidden="true"
        className="pointer-events-none absolute inset-0 h-full w-full object-cover object-center motion-reduce:hidden"
      >
        <source src="/videos/login-bg.mp4" type="video/mp4" />
      </video>
      <div
        className="pointer-events-none absolute inset-0 bg-gradient-to-b from-[#0D1424]/55 via-[#151A26]/45 to-[#1F1B14]/75"
        aria-hidden="true"
      />
      <div className="relative z-10 w-full max-w-md">
        <div className="mb-6 text-center">
          <div className="mx-auto mb-3 flex h-14 w-14 items-center justify-center rounded-2xl border border-[#FDE896]/40 bg-[#2A261E]/90 text-[#FDE896] shadow-lg backdrop-blur-xs">
            <Sparkles className="h-7 w-7" />
          </div>
          <h1 className="text-2xl font-extrabold tracking-tight text-[#FBF9F4] drop-shadow-sm">
            {pickLocale(locale, 'Anidar Travel', 'Anidar Travel', 'أنيدار ترافل')}
          </h1>
          <p className="mt-1 text-sm font-medium text-[#FDE896]/90 drop-shadow-sm">
            {pickLocale(
              locale,
              'Ekosistem Pintar Keagenan Umroh Syariah',
              'Smart Shariah Umroh & Agency FinTech Ecosystem',
              'المنظومة الذكية لوكالات العمرة والتمويل الإسلامي'
            )}
          </p>
        </div>

        <div className="veylix-card !bg-[#FBF9F4]/95 p-6 shadow-2xl backdrop-blur-md sm:p-8">
          <div className="flex items-start justify-between gap-3">
            <div>
              <h2 className="text-lg font-bold text-[#2A261E]">
                {pickLocale(locale, 'Masuk ke Portal', 'Sign In to Portal', 'تسجيل الدخول إلى البوابة')}
              </h2>
              <p className="mt-1 text-xs text-[#6F685A]">
                {pickLocale(
                  locale,
                  'Gunakan email atau nomor WhatsApp terdaftar Anda.',
                  'Use your registered email or WhatsApp number.',
                  'استخدم بريدك الإلكتروني أو رقم واتساب المسجل.'
                )}
              </p>
            </div>

            <LanguageSwitcher />
          </div>

          {error && (
            <div className="mt-4 flex items-start gap-2.5 rounded-2xl border border-[#F6CCB9] bg-[#FCE8DF] p-3.5 text-xs font-medium text-[#9E4221]">
              <AlertCircle className="mt-0.5 h-4 w-4 shrink-0" />
              <span>{error}</span>
            </div>
          )}

          <form onSubmit={handleSubmit} className="mt-5 space-y-4">
            <div>
              <label
                htmlFor="login-identifier"
                className="mb-1.5 block text-xs font-semibold text-[#2A261E]"
              >
                {pickLocale(locale, 'Email atau Nomor HP', 'Email or Phone Number', 'البريد الإلكتروني أو رقم الجوال')}
              </label>
              <div className="relative">
                <User className="pointer-events-none absolute start-3.5 top-1/2 h-4 w-4 -translate-y-1/2 text-[#6F685A]" />
                <input
                  id="login-identifier"
                  name="identifier"
                  type="text"
                  required
                  value={identifier}
                  onChange={(e) => setIdentifier(e.target.value)}
                  placeholder="partner@anidartravel.id / 0812..."
                  className="veylix-input w-full py-2.5 ps-10 pe-4 text-sm"
                />
              </div>
            </div>

            <div>
              <label
                htmlFor="login-password"
                className="mb-1.5 block text-xs font-semibold text-[#2A261E]"
              >
                {pickLocale(locale, 'Kata Sandi', 'Password', 'كلمة المرور')}
              </label>
              <div className="relative">
                <Lock className="pointer-events-none absolute start-3.5 top-1/2 h-4 w-4 -translate-y-1/2 text-[#6F685A]" />
                <input
                  id="login-password"
                  name="password"
                  type="password"
                  required
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  placeholder={pickLocale(
                    locale,
                    'Minimal 8 karakter',
                    'Minimum 8 characters',
                    '8 أحرف على الأقل'
                  )}
                  className="veylix-input w-full py-2.5 ps-10 pe-4 text-sm"
                />
              </div>
            </div>

            <button
              type="submit"
              disabled={isLoading}
              className="flex w-full items-center justify-center gap-2 rounded-2xl bg-[#2A261E] px-5 py-3 text-sm font-bold text-[#FDE896] shadow-sm transition-transform hover:scale-[1.01] disabled:opacity-60"
            >
              <span>
                {isLoading
                  ? pickLocale(locale, 'Memproses...', 'Signing in...', 'جارٍ تسجيل الدخول...')
                  : pickLocale(locale, 'Masuk Sekarang', 'Sign In Now', 'دخول الآن')}
              </span>
              <ArrowRight className="h-4 w-4 rtl:rotate-180" />
            </button>
          </form>

          <p className="mt-6 text-center text-xs text-[#6F685A]">
            {pickLocale(
              locale,
              'Belum menjadi mitra atau jamaah?',
              'Not a partner or jamaah yet?',
              'لست شريكاً أو معتمراً بعد؟'
            )}{' '}
            <Link
              to="/register"
              className="font-bold text-[#8A6100] underline decoration-[#D9A404]/50 underline-offset-4"
            >
              {pickLocale(locale, 'Daftar Kemitraan', 'Register Partnership', 'تسجيل شراكة جديدة')}
            </Link>
          </p>
        </div>
      </div>
    </div>
  );
};
