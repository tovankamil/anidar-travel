import React, { useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { Sparkles, Lock, User, ArrowRight, AlertCircle } from 'lucide-react';
import { useAuthStore } from '../../store/authStore';

export const LoginPage: React.FC = () => {
  const navigate = useNavigate();
  const { login, isLoading, error, clearError } = useAuthStore();
  const [identifier, setIdentifier] = useState('');
  const [password, setPassword] = useState('');

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    clearError();
    if (!identifier.trim() || !password) return;
    try {
      await login(identifier.trim(), password);
      navigate('/dashboard');
    } catch {
      // handled by store
    }
  };

  return (
    <div className="flex min-h-screen items-center justify-center bg-[#EFECE3] px-4 py-10">
      <div className="w-full max-w-md">
        <div className="mb-6 text-center">
          <div className="mx-auto mb-3 flex h-14 w-14 items-center justify-center rounded-2xl bg-[#2A261E] text-[#FDE896] shadow-md">
            <Sparkles className="h-7 w-7" />
          </div>
          <h1 className="text-2xl font-extrabold tracking-tight text-[#2A261E]">
            Anidar Travel
          </h1>
          <p className="mt-1 text-sm text-[#6F685A]">
            Ekosistem Pintar Keagenan Umroh Syariah
          </p>
        </div>

        <div className="veylix-card p-6 sm:p-8">
          <h2 className="text-lg font-bold text-[#2A261E]">Masuk ke Portal</h2>
          <p className="mt-1 text-xs text-[#6F685A]">
            Gunakan email atau nomor WhatsApp terdaftar Anda.
          </p>

          {error && (
            <div className="mt-4 flex items-start gap-2.5 rounded-2xl border border-[#F6CCB9] bg-[#FCE8DF] p-3.5 text-xs font-medium text-[#9E4221]">
              <AlertCircle className="mt-0.5 h-4 w-4 shrink-0" />
              <span>{error}</span>
            </div>
          )}

          <form onSubmit={handleSubmit} className="mt-5 space-y-4">
            <div>
              <label className="mb-1.5 block text-xs font-semibold text-[#2A261E]">
                Email atau Nomor HP
              </label>
              <div className="relative">
                <User className="pointer-events-none absolute left-3.5 top-1/2 h-4 w-4 -translate-y-1/2 text-[#6F685A]" />
                <input
                  type="text"
                  required
                  value={identifier}
                  onChange={(e) => setIdentifier(e.target.value)}
                  placeholder="mitra@anidartravel.id / 0812..."
                  className="veylix-input w-full py-2.5 pl-10 pr-4 text-sm"
                />
              </div>
            </div>

            <div>
              <label className="mb-1.5 block text-xs font-semibold text-[#2A261E]">
                Kata Sandi
              </label>
              <div className="relative">
                <Lock className="pointer-events-none absolute left-3.5 top-1/2 h-4 w-4 -translate-y-1/2 text-[#6F685A]" />
                <input
                  type="password"
                  required
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  placeholder="Minimal 8 karakter"
                  className="veylix-input w-full py-2.5 pl-10 pr-4 text-sm"
                />
              </div>
            </div>

            <button
              type="submit"
              disabled={isLoading}
              className="flex w-full items-center justify-center gap-2 rounded-2xl bg-[#2A261E] px-5 py-3 text-sm font-bold text-[#FDE896] shadow-sm transition-transform hover:scale-[1.01] disabled:opacity-60"
            >
              <span>{isLoading ? 'Memproses...' : 'Masuk Sekarang'}</span>
              <ArrowRight className="h-4 w-4" />
            </button>
          </form>

          <p className="mt-6 text-center text-xs text-[#6F685A]">
            Belum menjadi mitra atau jamaah?{' '}
            <Link
              to="/register"
              className="font-bold text-[#8A6100] underline decoration-[#D9A404]/50 underline-offset-4"
            >
              Daftar Kemitraan
            </Link>
          </p>
        </div>
      </div>
    </div>
  );
};
