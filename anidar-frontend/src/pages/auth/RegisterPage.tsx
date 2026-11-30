import React, { useState } from 'react';
import { Link, useNavigate, useSearchParams } from 'react-router-dom';
import { Sparkles, AlertCircle, CheckCircle2, ArrowRight } from 'lucide-react';
import { useAuthStore } from '../../store/authStore';
import { pickLocale, useLangStore } from '../../store/langStore';
import { LanguageSwitcher } from '../../components/LanguageSwitcher';
import { PasswordInput } from '../../components/PasswordInput';

const BANKS = ['BSI', 'BCA', 'MANDIRI', 'BRI', 'BNI'];

export const RegisterPage: React.FC = () => {
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();
  const { register, isLoading, error, clearError } = useAuthStore();
  const { locale } = useLangStore();

  const [form, setForm] = useState({
    name: '',
    email: '',
    phone: '',
    password: '',
    nik: '',
    referral_code: searchParams.get('ref') ?? '',
    bank_name: 'BSI',
    bank_account_number: '',
    bank_account_holder: '',
  });
  const [validationError, setValidationError] = useState<string | null>(null);
  const [successMsg, setSuccessMsg] = useState<string | null>(null);

  const handleChange = (field: keyof typeof form, value: string) => {
    setForm((prev) => ({ ...prev, [field]: value }));
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    clearError();
    setValidationError(null);

    if (form.nik.trim().length !== 16) {
      setValidationError(
        pickLocale(
          locale,
          'NIK KTP wajib tepat 16 digit.',
          'National ID (NIK) must be exactly 16 digits.',
          'يجب أن يتكون رقم الهوية الوطنية من 16 رقماً بالضبط.'
        )
      );
      return;
    }
    if (form.password.length < 8) {
      setValidationError(
        pickLocale(
          locale,
          'Kata sandi minimal 8 karakter.',
          'Password must be at least 8 characters.',
          'يجب أن تتكون كلمة المرور من 8 أحرف على الأقل.'
        )
      );
      return;
    }

    try {
      await register({
        ...form,
        name: form.name.trim(),
        email: form.email.trim(),
        phone: form.phone.trim(),
        nik: form.nik.trim(),
        referral_code: form.referral_code.trim() || undefined,
      });
      setSuccessMsg(
        pickLocale(
          locale,
          'Pendaftaran berhasil! Mengarahkan ke halaman selamat datang...',
          'Registration successful! Redirecting to welcome page...',
          'تم التسجيل بنجاح! جارٍ التوجيه إلى صفحة الترحيب...'
        )
      );
      setTimeout(
        () =>
          navigate('/register/welcome', {
            state: {
              name: form.name.trim(),
              email: form.email.trim(),
              phone: form.phone.trim(),
            },
          }),
        400
      );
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
        className="pointer-events-none absolute inset-0 bg-gradient-to-b from-[#0D1424]/55 via-[#151A26]/50 to-[#1F1B14]/80"
        aria-hidden="true"
      />
      <div className="relative z-10 w-full max-w-xl">
        <div className="mb-6 text-center">
          <div className="mx-auto mb-3 flex h-12 w-12 items-center justify-center rounded-2xl border border-[#FDE896]/40 bg-[#2A261E]/90 text-[#FDE896] shadow-lg backdrop-blur-xs">
            <Sparkles className="h-6 w-6" />
          </div>
          <h1 className="text-2xl font-extrabold text-[#FBF9F4] drop-shadow-sm">
            {pickLocale(
              locale,
              'Registrasi Mitra & Jamaah',
              'Partner & Pilgrim Registration',
              'تسجيل الشركاء والمعتمرين'
            )}
          </h1>
          <p className="mt-1 text-xs font-medium text-[#FDE896]/90 drop-shadow-sm">
            {pickLocale(
              locale,
              'Bergabung dengan Anidar Travel Smart Ecosystem (Akad Syariah Transparan)',
              'Join Anidar Travel Smart Ecosystem (Transparent Shariah Contract)',
              'انضم إلى منظومة أنيدار ترافل الذكية (عقود شرعية شفافة)'
            )}
          </p>
        </div>

        <div className="veylix-card !bg-[#FBF9F4]/95 p-6 shadow-2xl backdrop-blur-md sm:p-8">
          <div className="mb-4 flex justify-end">
            <LanguageSwitcher compact />
          </div>

          {(error || validationError) && (
            <div className="mb-4 flex items-start gap-2 rounded-2xl border border-[#F6CCB9] bg-[#FCE8DF] p-3.5 text-xs font-medium text-[#9E4221]">
              <AlertCircle className="mt-0.5 h-4 w-4 shrink-0" />
              <span>{validationError ?? error}</span>
            </div>
          )}

          {successMsg && (
            <div className="mb-4 flex items-start gap-2 rounded-2xl border border-[#BCEAD3] bg-[#DFF5EA] p-3.5 text-xs font-semibold text-[#0F6B46]">
              <CheckCircle2 className="mt-0.5 h-4 w-4 shrink-0" />
              <span>{successMsg}</span>
            </div>
          )}

          <form onSubmit={handleSubmit} className="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <div className="sm:col-span-2">
              <label className="mb-1 block text-xs font-semibold">
                {pickLocale(locale, 'Nama Lengkap (Sesuai KTP)', 'Full Name (As on ID)', 'الاسم الكامل (حسب الهوية)')}
              </label>
              <input
                type="text"
                required
                minLength={3}
                value={form.name}
                onChange={(e) => handleChange('name', e.target.value)}
                placeholder="Ahmad Fauzi"
                className="veylix-input w-full px-3.5 py-2.5 text-sm"
              />
            </div>

            <div>
              <label className="mb-1 block text-xs font-semibold">
                {pickLocale(locale, 'Email', 'Email', 'البريد الإلكتروني')}
              </label>
              <input
                type="email"
                required
                value={form.email}
                onChange={(e) => handleChange('email', e.target.value)}
                placeholder="ahmad@email.com"
                className="veylix-input w-full px-3.5 py-2.5 text-sm"
              />
            </div>

            <div>
              <label className="mb-1 block text-xs font-semibold">
                {pickLocale(locale, 'Nomor WhatsApp', 'WhatsApp Number', 'رقم واتساب')}
              </label>
              <input
                type="tel"
                required
                minLength={10}
                value={form.phone}
                onChange={(e) => handleChange('phone', e.target.value)}
                placeholder="081234567890"
                className="veylix-input w-full px-3.5 py-2.5 text-sm"
              />
            </div>

            <div>
              <label className="mb-1 block text-xs font-semibold">
                {pickLocale(locale, 'NIK KTP (16 Digit)', 'National ID / NIK (16 Digits)', 'رقم الهوية الوطنية (16 رقماً)')}
              </label>
              <input
                type="text"
                required
                maxLength={16}
                value={form.nik}
                onChange={(e) => handleChange('nik', e.target.value.replace(/\D/g, ''))}
                placeholder="3271012345670001"
                className="veylix-input w-full px-3.5 py-2.5 font-mono text-sm"
              />
            </div>

            <div>
              <label className="mb-1 block text-xs font-semibold">
                {pickLocale(locale, 'Kata Sandi', 'Password', 'كلمة المرور')}
              </label>
              <PasswordInput
                id="register-password"
                name="password"
                required
                minLength={8}
                value={form.password}
                onChange={(e) => handleChange('password', e.target.value)}
                placeholder={pickLocale(locale, 'Min. 8 karakter', 'Min. 8 characters', '8 أحرف على الأقل')}
              />
            </div>

            <div className="sm:col-span-2">
              <label className="mb-1 block text-xs font-semibold">
                {pickLocale(locale, 'Kode Referral Sponsor', 'Sponsor Referral Code', 'رمز إحالة الراعي')}{' '}
                <span className="font-normal text-[#6F685A]">
                  {pickLocale(locale, '(Opsional)', '(Optional)', '(اختياري)')}
                </span>
              </label>
              <input
                type="text"
                value={form.referral_code}
                onChange={(e) => handleChange('referral_code', e.target.value.toUpperCase())}
                placeholder={pickLocale(locale, 'Contoh: ANIDAR-GM01', 'Example: ANIDAR-GM01', 'مثال: ANIDAR-GM01')}
                className="veylix-input w-full px-3.5 py-2.5 font-mono text-sm uppercase"
              />
            </div>

            <div>
              <label className="mb-1 block text-xs font-semibold">
                {pickLocale(locale, 'Bank Pencairan', 'Disbursement Bank', 'بنك الصرف')}
              </label>
              <select
                value={form.bank_name}
                onChange={(e) => handleChange('bank_name', e.target.value)}
                className="veylix-input w-full px-3.5 py-2.5 text-sm"
              >
                {BANKS.map((b) => (
                  <option key={b} value={b}>
                    {b}{' '}
                    {b === 'BSI'
                      ? pickLocale(locale, '(Gratis Admin Rp 0)', '(Free Admin Rp 0)', '(بدون رسوم إدارية)')
                      : pickLocale(locale, '(Admin Rp 6.500)', '(Admin Rp 6,500)', '(رسوم إدارية Rp 6,500)')}
                  </option>
                ))}
              </select>
            </div>

            <div>
              <label className="mb-1 block text-xs font-semibold">
                {pickLocale(locale, 'Nomor Rekening', 'Bank Account Number', 'رقم الحساب البنكي')}
              </label>
              <input
                type="text"
                required
                value={form.bank_account_number}
                onChange={(e) => handleChange('bank_account_number', e.target.value)}
                placeholder="7001234567"
                className="veylix-input w-full px-3.5 py-2.5 font-mono text-sm"
              />
            </div>

            <div className="sm:col-span-2">
              <label className="mb-1 block text-xs font-semibold">
                {pickLocale(locale, 'Nama Pemilik Rekening', 'Account Holder Name', 'اسم صاحب الحساب')}
              </label>
              <input
                type="text"
                required
                value={form.bank_account_holder}
                onChange={(e) => handleChange('bank_account_holder', e.target.value)}
                placeholder="AHMAD FAUZI"
                className="veylix-input w-full px-3.5 py-2.5 text-sm uppercase"
              />
            </div>

            <div className="sm:col-span-2 pt-2">
              <button
                type="submit"
                disabled={isLoading}
                className="flex w-full items-center justify-center gap-2 rounded-2xl bg-[#2A261E] px-5 py-3 text-sm font-bold text-[#FDE896] hover:scale-[1.01] transition-transform disabled:opacity-60"
              >
                <span>
                  {isLoading
                    ? pickLocale(locale, 'Mendaftarkan...', 'Registering...', 'جارٍ التسجيل...')
                    : pickLocale(locale, 'Daftar & Lanjutkan', 'Register & Continue', 'تسجيل ومتابعة')}
                </span>
                <ArrowRight className="h-4 w-4 rtl:rotate-180" />
              </button>
            </div>
          </form>

          <p className="mt-5 text-center text-xs text-[#6F685A]">
            {pickLocale(locale, 'Sudah memiliki akun?', 'Already have an account?', 'لديك حساب بالفعل؟')}{' '}
            <Link to="/login" className="font-bold text-[#8A6100] underline underline-offset-4">
              {pickLocale(locale, 'Masuk di sini', 'Sign in here', 'سجّل الدخول هنا')}
            </Link>
          </p>
        </div>
      </div>
    </div>
  );
};
