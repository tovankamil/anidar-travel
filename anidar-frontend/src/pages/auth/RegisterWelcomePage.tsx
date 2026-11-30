import React, { useState } from 'react';
import { Link, useLocation } from 'react-router-dom';
import {
  CheckCircle2,
  Copy,
  Check,
  Mail,
  MessageCircle,
  ArrowRight,
  CreditCard,
  Sparkles,
} from 'lucide-react';
import { useAuthStore } from '../../store/authStore';
import { pickLocale, useLangStore } from '../../store/langStore';
import { LanguageSwitcher } from '../../components/LanguageSwitcher';

interface WelcomeLocationState {
  name?: string;
  email?: string;
  phone?: string;
  referralCode?: string;
}

export const RegisterWelcomePage: React.FC = () => {
  const location = useLocation();
  const state = (location.state as WelcomeLocationState | null) ?? {};
  const { user, agent } = useAuthStore();
  const { locale } = useLangStore();
  const [copied, setCopied] = useState(false);

  const displayName = user?.name || state.name || 'Mitra Anidar';
  const displayEmail = user?.email || state.email || '-';
  const referralCode = agent?.referral_code || state.referralCode || 'ANIDAR-BARU';

  const handleCopy = async () => {
    try {
      await navigator.clipboard.writeText(referralCode);
      setCopied(true);
      window.setTimeout(() => setCopied(false), 2000);
    } catch {
      setCopied(false);
    }
  };

  return (
    <div
      className="relative flex min-h-screen items-center justify-center overflow-hidden bg-[#0F172A] bg-cover bg-center bg-no-repeat px-4 py-10"
      style={{ backgroundImage: "url('/images/login-bg.jpg')" }}
    >
      <div className="pointer-events-none absolute inset-0 bg-[#1B1914]/55" aria-hidden="true" />

      <div className="relative z-10 w-full max-w-xl">
        <div className="mb-5 text-center">
          <div className="mx-auto mb-2.5 flex h-12 w-12 items-center justify-center rounded-2xl bg-[#2A261E] text-[#FDE896] shadow-lg">
            <Sparkles className="h-6 w-6" />
          </div>
          <h1 className="text-2xl font-extrabold tracking-tight text-white">
            {pickLocale(locale, 'Selamat Datang di Anidar Travel', 'Welcome to Anidar Travel', 'مرحباً بكم في أنيدار ترافل')}
          </h1>
        </div>

        <div className="veylix-card p-6 sm:p-8 shadow-xl">
          <div className="mb-4 flex items-center justify-between gap-2">
            <span className="inline-flex items-center gap-1.5 rounded-full bg-[#DFF5EA] px-3 py-1 text-xs font-bold text-[#0F6B46]">
              <CheckCircle2 className="h-4 w-4" />
              {pickLocale(locale, 'Pendaftaran Berhasil', 'Registration Successful', 'تم التسجيل بنجاح')}
            </span>
            <LanguageSwitcher />
          </div>

          <h2 className="text-xl font-extrabold text-[#2A261E]">
            {pickLocale(
              locale,
              `Assalamu'alaikum, ${displayName}!`,
              `Assalamu'alaikum, ${displayName}!`,
              `السلام عليكم، ${displayName}!`
            )}
          </h2>
          <p className="mt-1.5 text-xs leading-relaxed text-[#6F685A]">
            {pickLocale(
              locale,
              'Akun Mitra & Jamaah Anda telah aktif di ekosistem Anidar Travel Smart Syariah.',
              'Your Partner & Pilgrim account is now active in the Anidar Travel Smart Shariah ecosystem.',
              'تم تفعيل حساب الشريك والمعتمر الخاص بك في منظومة أنيدار ترافل الشرعية.'
            )}
          </p>

          {/* CS Email Confirmation Card */}
          <div
            data-testid="cs-email-confirmation"
            className="mt-5 flex items-start gap-3 rounded-2xl border border-[#BCEAD3] bg-[#DFF5EA]/70 p-4 text-xs text-[#0F6B46]"
          >
            <Mail className="mt-0.5 h-5 w-5 shrink-0" />
            <div>
              <p className="font-extrabold">
                {pickLocale(
                  locale,
                  'Email Sambutan dari CS Anidar Travel Telah Dikirim',
                  'Welcome Email from Anidar Travel CS Has Been Sent',
                  'تم إرسال رسالة الترحيب من خدمة عملاء أنيدار ترافل'
                )}
              </p>
              <p className="mt-1 text-[11px] leading-relaxed">
                {pickLocale(
                  locale,
                  `Silakan periksa kotak masuk / spam pada email ${displayEmail} untuk pesan resmi dari cs@anidartravel.com beserta panduan langkah awal Anda.`,
                  `Please check your inbox / spam folder at ${displayEmail} for the official welcome email from cs@anidartravel.com and your onboarding guide.`,
                  `يرجى التحقق من بريدك الإلكتروني ${displayEmail} للاطلاع على رسالة الترحيب الرسمية من cs@anidartravel.com.`
                )}
              </p>
            </div>
          </div>

          {/* Referral Code Card */}
          <div className="mt-4 flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-[#E4DEC9] bg-white p-4">
            <div>
              <p className="text-[11px] font-semibold uppercase tracking-wide text-[#6F685A]">
                {pickLocale(locale, 'Kode Referral Mitra Anda', 'Your Partner Referral Code', 'رمز الإحالة الخاص بك')}
              </p>
              <p className="mt-0.5 font-mono text-lg font-extrabold text-[#2A261E]">
                {referralCode}
              </p>
            </div>
            <button
              type="button"
              onClick={handleCopy}
              className="inline-flex items-center gap-1.5 rounded-full border border-[#E4DEC9] bg-[#FBF9F4] px-3.5 py-2 text-xs font-bold text-[#2A261E] hover:bg-[#FDE896]"
            >
              {copied ? <Check className="h-3.5 w-3.5 text-[#0F6B46]" /> : <Copy className="h-3.5 w-3.5" />}
              <span>
                {copied
                  ? pickLocale(locale, 'Tersalin', 'Copied', 'تم النسخ')
                  : pickLocale(locale, 'Salin Kode', 'Copy Code', 'نسخ الرمز')}
              </span>
            </button>
          </div>

          {/* Action Buttons */}
          <div className="mt-6 grid grid-cols-1 gap-3 sm:grid-cols-2">
            <Link
              to="/dashboard"
              className="flex items-center justify-center gap-2 rounded-2xl bg-[#2A261E] px-4 py-3 text-xs font-bold text-[#FDE896] hover:bg-[#3b362b] transition-colors"
            >
              <span>{pickLocale(locale, 'Masuk ke Dashboard', 'Go to Dashboard', 'الذهاب إلى لوحة التحكم')}</span>
              <ArrowRight className="h-4 w-4 rtl:rotate-180" />
            </Link>

            <Link
              to="/payment"
              className="flex items-center justify-center gap-2 rounded-2xl border border-[#E4DEC9] bg-[#FDE896] px-4 py-3 text-xs font-bold text-[#2A261E] hover:bg-[#f5dc78] transition-colors"
            >
              <CreditCard className="h-4 w-4" />
              <span>{pickLocale(locale, 'Bayar DP Rp 1 Juta', 'Pay Rp 1M DP', 'دفع العربون')}</span>
            </Link>
          </div>

          <div className="mt-4 text-center">
            <a
              href="https://wa.me/6282292301999?text=Assalamu'alaikum%20CS%20Anidar%20Travel%2C%20saya%20baru%20saja%20mendaftar."
              target="_blank"
              rel="noopener noreferrer"
              className="inline-flex items-center gap-1.5 text-xs font-bold text-[#0F6B46] hover:underline"
            >
              <MessageCircle className="h-4 w-4" />
              <span>
                {pickLocale(
                  locale,
                  'Butuh bantuan? Hubungi CS WhatsApp (0822-9230-1999)',
                  'Need help? Contact WhatsApp CS (0822-9230-1999)',
                  'تحتاج مساعدة؟ تواصل مع خدمة العملاء عبر واتساب (0822-9230-1999)'
                )}
              </span>
            </a>
          </div>
        </div>
      </div>
    </div>
  );
};
