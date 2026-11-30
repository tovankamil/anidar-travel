import React, { useEffect, useState } from 'react';
import {
  User,
  Lock,
  CheckCircle2,
  AlertCircle,
  Save,
  KeyRound,
  Building2,
} from 'lucide-react';
import { api, extractErrorMessage } from '../../lib/api';
import { useAuthStore } from '../../store/authStore';
import { pickLocale, useLangStore } from '../../store/langStore';

const BANKS = ['BSI', 'BCA', 'MANDIRI', 'BRI', 'BNI'] as const;

export const ProfilePage: React.FC = () => {
  const { user, agent, fetchProfile } = useAuthStore();
  const locale = useLangStore((s) => s.locale);

  const [profileForm, setProfileForm] = useState({
    name: user?.name ?? '',
    email: user?.email ?? '',
    phone: user?.phone ?? '',
    nik: agent?.nik ?? '',
    bank_name: agent?.bank_name || 'BSI',
    bank_account_number: agent?.bank_account_number ?? '',
    bank_account_holder: agent?.bank_account_holder ?? '',
  });

  useEffect(() => {
    setProfileForm({
      name: user?.name ?? '',
      email: user?.email ?? '',
      phone: user?.phone ?? '',
      nik: agent?.nik ?? '',
      bank_name: agent?.bank_name || 'BSI',
      bank_account_number: agent?.bank_account_number ?? '',
      bank_account_holder: agent?.bank_account_holder ?? '',
    });
  }, [user, agent]);

  const [profileSaving, setProfileSaving] = useState(false);
  const [profileSuccess, setProfileSuccess] = useState<string | null>(null);
  const [profileError, setProfileError] = useState<string | null>(null);

  const [passwordForm, setPasswordForm] = useState({
    current_password: '',
    new_password: '',
    confirm_password: '',
  });
  const [passwordSaving, setPasswordSaving] = useState(false);
  const [passwordSuccess, setPasswordSuccess] = useState<string | null>(null);
  const [passwordError, setPasswordError] = useState<string | null>(null);

  const handleProfileSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setProfileError(null);
    setProfileSuccess(null);
    setProfileSaving(true);

    try {
      await api.put('/auth/profile', {
        name: profileForm.name.trim(),
        phone: profileForm.phone.trim(),
        nik: profileForm.nik.trim(),
        bank_name: profileForm.bank_name,
        bank_account_number: profileForm.bank_account_number.trim(),
        bank_account_holder: profileForm.bank_account_holder.trim().toUpperCase(),
      });
      await fetchProfile();
      setProfileSuccess('Data diri dan rekening bank berhasil diperbarui.');
    } catch (err) {
      setProfileError(extractErrorMessage(err, 'Gagal memperbarui profil.'));
    } finally {
      setProfileSaving(false);
    }
  };

  const handlePasswordSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setPasswordError(null);
    setPasswordSuccess(null);

    if (passwordForm.new_password.length < 8) {
      setPasswordError('Kata sandi baru minimal 8 karakter.');
      return;
    }

    if (passwordForm.new_password !== passwordForm.confirm_password) {
      setPasswordError('Konfirmasi kata sandi baru tidak cocok.');
      return;
    }

    setPasswordSaving(true);
    try {
      await api.put('/auth/password', {
        current_password: passwordForm.current_password,
        new_password: passwordForm.new_password,
      });
      setPasswordForm({
        current_password: '',
        new_password: '',
        confirm_password: '',
      });
      setPasswordSuccess('Kata sandi berhasil diubah.');
    } catch (err) {
      setPasswordError(extractErrorMessage(err, 'Gagal mengubah kata sandi.'));
    } finally {
      setPasswordSaving(false);
    }
  };

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-extrabold tracking-tight text-[#2A261E]">
          {pickLocale(locale, 'Profil & Keamanan', 'Profile & Security', 'الملف الشخصي والأمان')}
        </h1>
        <p className="mt-1 text-sm text-[#6F685A]">
          {pickLocale(
            locale,
            'Kelola identitas diri, rekening pencairan ujroh, dan kata sandi akun Anda.',
            'Manage your personal identity, ujroh disbursement bank account, and account password.',
            'إدارة بياناتك الشخصية، وحسابك البنكي لصرف الأجرة، وكلمة مرور الحساب.'
          )}
        </p>
      </div>

      <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
        {/* Card 1: Data Diri & Rekening Bank */}
        <section className="veylix-card p-6">
          <div className="mb-5 flex items-center gap-3 border-b border-[#E4DEC9] pb-4">
            <div className="flex h-10 w-10 items-center justify-center rounded-2xl bg-[#FDE896] text-[#2A261E]">
              <User className="h-5 w-5" />
            </div>
            <div>
              <h2 className="text-base font-extrabold text-[#2A261E]">
                Data Diri &amp; Rekening Bank
              </h2>
              <p className="text-xs text-[#6F685A]">
                Digunakan untuk verifikasi KTP dan pencairan dana.
              </p>
            </div>
          </div>

          {profileError && (
            <div className="mb-4 flex items-start gap-2 rounded-2xl border border-[#F6CCB9] bg-[#FCE8DF] p-3.5 text-xs font-medium text-[#9E4221]">
              <AlertCircle className="mt-0.5 h-4 w-4 shrink-0" />
              <span>{profileError}</span>
            </div>
          )}

          {profileSuccess && (
            <div className="mb-4 flex items-start gap-2 rounded-2xl border border-[#BCEAD3] bg-[#DFF5EA] p-3.5 text-xs font-semibold text-[#0F6B46]">
              <CheckCircle2 className="mt-0.5 h-4 w-4 shrink-0" />
              <span>{profileSuccess}</span>
            </div>
          )}

          <form onSubmit={handleProfileSubmit} className="space-y-4">
            <div>
              <label htmlFor="profile-name" className="mb-1 block text-xs font-semibold text-[#2A261E]">
                Nama Lengkap
              </label>
              <input
                id="profile-name"
                type="text"
                required
                value={profileForm.name}
                onChange={(e) => setProfileForm((p) => ({ ...p, name: e.target.value }))}
                placeholder="Nama lengkap sesuai KTP"
                className="veylix-input w-full px-3.5 py-2.5 text-sm"
              />
            </div>

            <div>
              <label htmlFor="profile-email" className="mb-1 block text-xs font-semibold text-[#2A261E]">
                Email
              </label>
              <input
                id="profile-email"
                type="email"
                readOnly
                disabled
                value={profileForm.email}
                className="veylix-input w-full cursor-not-allowed bg-[#EAE4D6]/60 px-3.5 py-2.5 text-sm text-[#6F685A]"
              />
            </div>

            <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
              <div>
                <label htmlFor="profile-phone" className="mb-1 block text-xs font-semibold text-[#2A261E]">
                  No. HP / WhatsApp
                </label>
                <input
                  id="profile-phone"
                  type="tel"
                  required
                  value={profileForm.phone}
                  onChange={(e) => setProfileForm((p) => ({ ...p, phone: e.target.value }))}
                  placeholder="081234567890"
                  className="veylix-input w-full px-3.5 py-2.5 text-sm"
                />
              </div>

              <div>
                <label htmlFor="profile-nik" className="mb-1 block text-xs font-semibold text-[#2A261E]">
                  NIK (16 Digit KTP)
                </label>
                <input
                  id="profile-nik"
                  type="text"
                  maxLength={16}
                  value={profileForm.nik}
                  onChange={(e) => setProfileForm((p) => ({ ...p, nik: e.target.value }))}
                  placeholder="3271012345670001"
                  className="veylix-input w-full px-3.5 py-2.5 font-mono text-sm"
                />
              </div>
            </div>

            <div className="pt-2 border-t border-[#E4DEC9]">
              <div className="mb-3 flex items-center gap-2 text-xs font-bold uppercase tracking-wider text-[#6F685A]">
                <Building2 className="h-3.5 w-3.5 text-[#8A6100]" />
                <span>Informasi Rekening Pencairan</span>
              </div>

              <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                <div>
                  <label htmlFor="profile-bank-name" className="mb-1 block text-xs font-semibold text-[#2A261E]">
                    Nama Bank
                  </label>
                  <select
                    id="profile-bank-name"
                    value={profileForm.bank_name}
                    onChange={(e) => setProfileForm((p) => ({ ...p, bank_name: e.target.value }))}
                    className="veylix-input w-full px-3.5 py-2.5 text-sm"
                  >
                    {BANKS.map((bank) => (
                      <option key={bank} value={bank}>
                        {bank}
                      </option>
                    ))}
                  </select>
                </div>

                <div>
                  <label htmlFor="profile-bank-account" className="mb-1 block text-xs font-semibold text-[#2A261E]">
                    Nomor Rekening
                  </label>
                  <input
                    id="profile-bank-account"
                    type="text"
                    value={profileForm.bank_account_number}
                    onChange={(e) =>
                      setProfileForm((p) => ({ ...p, bank_account_number: e.target.value }))
                    }
                    placeholder="7001234567"
                    className="veylix-input w-full px-3.5 py-2.5 font-mono text-sm"
                  />
                </div>
              </div>

              <div className="mt-4">
                <label htmlFor="profile-bank-holder" className="mb-1 block text-xs font-semibold text-[#2A261E]">
                  Nama Pemilik Rekening
                </label>
                <input
                  id="profile-bank-holder"
                  type="text"
                  value={profileForm.bank_account_holder}
                  onChange={(e) =>
                    setProfileForm((p) => ({ ...p, bank_account_holder: e.target.value }))
                  }
                  placeholder="NAMA PEMILIK REKENING"
                  className="veylix-input w-full px-3.5 py-2.5 text-sm uppercase"
                />
              </div>
            </div>

            <div className="pt-2">
              <button
                type="submit"
                disabled={profileSaving}
                className="flex w-full items-center justify-center gap-2 rounded-2xl bg-[#2A261E] px-5 py-3 text-sm font-bold text-[#FDE896] transition-transform hover:scale-[1.01] disabled:opacity-60"
              >
                <Save className="h-4 w-4" />
                <span>
                  {profileSaving
                    ? pickLocale(locale, 'Menyimpan...', 'Saving...', 'جارٍ الحفظ...')
                    : pickLocale(locale, 'Simpan Perubahan Profil', 'Save Profile Changes', 'حفظ تغييرات الملف الشخصي')}
                </span>
              </button>
            </div>
          </form>
        </section>

        {/* Card 2: Keamanan & Ubah Kata Sandi */}
        <section className="veylix-card p-6 h-fit">
          <div className="mb-5 flex items-center gap-3 border-b border-[#E4DEC9] pb-4">
            <div className="flex h-10 w-10 items-center justify-center rounded-2xl bg-[#EAE4D6] text-[#2A261E]">
              <Lock className="h-5 w-5" />
            </div>
            <div>
              <h2 className="text-base font-extrabold text-[#2A261E]">
                Keamanan &amp; Ubah Kata Sandi
              </h2>
              <p className="text-xs text-[#6F685A]">
                Perbarui kata sandi secara berkala untuk menjaga keamanan akun.
              </p>
            </div>
          </div>

          {passwordError && (
            <div className="mb-4 flex items-start gap-2 rounded-2xl border border-[#F6CCB9] bg-[#FCE8DF] p-3.5 text-xs font-medium text-[#9E4221]">
              <AlertCircle className="mt-0.5 h-4 w-4 shrink-0" />
              <span>{passwordError}</span>
            </div>
          )}

          {passwordSuccess && (
            <div className="mb-4 flex items-start gap-2 rounded-2xl border border-[#BCEAD3] bg-[#DFF5EA] p-3.5 text-xs font-semibold text-[#0F6B46]">
              <CheckCircle2 className="mt-0.5 h-4 w-4 shrink-0" />
              <span>{passwordSuccess}</span>
            </div>
          )}

          <form onSubmit={handlePasswordSubmit} className="space-y-4">
            <div>
              <label htmlFor="current-password" className="mb-1 block text-xs font-semibold text-[#2A261E]">
                Kata Sandi Saat Ini
              </label>
              <input
                id="current-password"
                type="password"
                required
                value={passwordForm.current_password}
                onChange={(e) =>
                  setPasswordForm((p) => ({ ...p, current_password: e.target.value }))
                }
                placeholder="Masukkan kata sandi saat ini"
                className="veylix-input w-full px-3.5 py-2.5 text-sm"
              />
            </div>

            <div>
              <label htmlFor="new-password" className="mb-1 block text-xs font-semibold text-[#2A261E]">
                Kata Sandi Baru
              </label>
              <input
                id="new-password"
                type="password"
                required
                value={passwordForm.new_password}
                onChange={(e) =>
                  setPasswordForm((p) => ({ ...p, new_password: e.target.value }))
                }
                placeholder="Minimal 8 karakter"
                className="veylix-input w-full px-3.5 py-2.5 text-sm"
              />
            </div>

            <div>
              <label htmlFor="confirm-password" className="mb-1 block text-xs font-semibold text-[#2A261E]">
                Konfirmasi Kata Sandi Baru
              </label>
              <input
                id="confirm-password"
                type="password"
                required
                value={passwordForm.confirm_password}
                onChange={(e) =>
                  setPasswordForm((p) => ({ ...p, confirm_password: e.target.value }))
                }
                placeholder="Ulangi kata sandi baru"
                className="veylix-input w-full px-3.5 py-2.5 text-sm"
              />
            </div>

            <div className="pt-2">
              <button
                type="submit"
                disabled={passwordSaving}
                className="flex w-full items-center justify-center gap-2 rounded-2xl border border-[#2A261E] bg-[#FBF9F4] px-5 py-3 text-sm font-bold text-[#2A261E] transition-colors hover:bg-[#FDE896] disabled:opacity-60"
              >
                <KeyRound className="h-4 w-4" />
                <span>
                  {passwordSaving
                    ? pickLocale(locale, 'Memproses...', 'Processing...', 'جارٍ المعالجة...')
                    : pickLocale(locale, 'Ubah Kata Sandi', 'Change Password', 'تغيير كلمة المرور')}
                </span>
              </button>
            </div>
          </form>
        </section>
      </div>
    </div>
  );
};
