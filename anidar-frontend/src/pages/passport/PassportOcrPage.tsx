import React, { useEffect, useState } from 'react';
import {
  ScanLine,
  Upload,
  CheckCircle2,
  AlertTriangle,
  Sparkles,
  FileText,
  RefreshCw,
  AlertCircle,
  ShieldCheck,
  User,
  Calendar,
  Globe,
  Hash,
} from 'lucide-react';
import { api, extractErrorMessage } from '../../lib/api';
import { formatDateTime } from '../../lib/format';
import { PastelBadge } from '../../components/VeylixBadges';
import type { ApiEnvelope, PassportRecord } from '../../types/api';

const SAMPLE_MRZ_LINE1 = 'P<IDNSANTOSO<<BUDI<<<<<<<<<<<<<<<<<<<<<<<<<<';
const SAMPLE_MRZ_LINE2 = 'C123456788IDN8504124M3012316<<<<<<<<<<<<<<00';
const SAMPLE_MRZ_TEXT = `${SAMPLE_MRZ_LINE1}\n${SAMPLE_MRZ_LINE2}`;

export const PassportOcrPage: React.FC = () => {
  const [mrzText, setMrzText] = useState('');
  const [imagePreview, setImagePreview] = useState<string | null>(null);
  const [imageBase64, setImageBase64] = useState<string | undefined>(undefined);
  const [fileName, setFileName] = useState<string | null>(null);

  const [submitting, setSubmitting] = useState(false);
  const [loadingHistory, setLoadingHistory] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [result, setResult] = useState<PassportRecord | null>(null);
  const [history, setHistory] = useState<PassportRecord[]>([]);

  const loadHistory = async () => {
    setLoadingHistory(true);
    try {
      const res = await api.get<
        ApiEnvelope<PassportRecord[] | { items: PassportRecord[] }>
      >('/passports/my');
      const payload = res.data.data;
      if (Array.isArray(payload)) {
        setHistory(payload);
      } else if (payload && Array.isArray(payload.items)) {
        setHistory(payload.items);
      } else {
        setHistory([]);
      }
    } catch {
      // History load failure shouldn't block OCR scanning
    } finally {
      setLoadingHistory(false);
    }
  };

  useEffect(() => {
    loadHistory();
  }, []);

  const handleFillSample = () => {
    setMrzText(SAMPLE_MRZ_TEXT);
    setError(null);
  };

  const handleFileChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (!file) return;
    setFileName(file.name);

    const reader = new FileReader();
    reader.onload = () => {
      if (typeof reader.result === 'string') {
        setImagePreview(reader.result);
        setImageBase64(reader.result);
      }
    };
    reader.readAsDataURL(file);
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);

    const lines = mrzText
      .split(/\r?\n/)
      .map((line) => line.trim())
      .filter((line) => line.length > 0);

    if (lines.length < 2) {
      setError('Masukkan 2 baris teks MRZ paspor (TD3 44 karakter per baris).');
      return;
    }

    const payload = {
      mrz_text: `${lines[0]}\n${lines[1]}`,
      ...(imageBase64 ? { raw_image_base64: imageBase64 } : {}),
    };

    setSubmitting(true);
    try {
      const res = await api.post<ApiEnvelope<PassportRecord & { check_digit_valid?: boolean; is_umrah_eligible?: boolean; sex?: string }>>(
        '/passports/parse-mrz',
        payload
      );
      if (res.data.data) {
        const d = res.data.data;
        setResult({
          ...d,
          gender: d.gender || d.sex || '-',
          icao_check_digit_valid: d.icao_check_digit_valid ?? Boolean(d.check_digit_valid),
          is_umrah_compliant: d.is_umrah_compliant ?? Boolean(d.is_umrah_eligible),
        });
        await loadHistory();
      }
    } catch (err) {
      setError(extractErrorMessage(err, 'Gagal memproses MRZ paspor'));
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div className="space-y-6">
      {/* Hero Header */}
      <section className="veylix-card p-6">
        <div className="flex flex-wrap items-center justify-between gap-4">
          <div>
            <PastelBadge tone="amber">
              <Sparkles className="h-3.5 w-3.5" />
              <span>AI OCR Paspor • ICAO 9303</span>
            </PastelBadge>
            <h1 className="mt-2 text-2xl font-extrabold text-[#2A261E]">
              Pemindai MRZ Paspor &amp; Kepatuhan Umroh Saudi
            </h1>
            <p className="mt-1 text-sm text-[#6F685A]">
              Ekstraksi otomatis data paspor jamaah melalui Machine Readable Zone (MRZ) 2-baris beserta validasi masa berlaku minimal 6 bulan.
            </p>
          </div>
          <button
            type="button"
            onClick={handleFillSample}
            className="inline-flex items-center gap-2 rounded-full border border-[#E4DEC9] bg-[#FDE896] px-4 py-2.5 text-xs font-bold text-[#2A261E] shadow-xs hover:bg-[#F5DF8A] transition-colors"
          >
            <FileText className="h-4 w-4" />
            Isi Contoh MRZ Paspor RI
          </button>
        </div>
      </section>

      <div className="grid gap-6 lg:grid-cols-12">
        {/* Form Input */}
        <section className="veylix-card p-6 lg:col-span-6">
          <h2 className="flex items-center gap-2 text-base font-extrabold text-[#2A261E]">
            <ScanLine className="h-5 w-5 text-[#8A6100]" />
            Input Data Paspor Jamaah
          </h2>

          <form onSubmit={handleSubmit} className="mt-4 space-y-4">
            <div>
              <label
                htmlFor="mrz-input"
                className="mb-1.5 block text-xs font-bold uppercase tracking-wider text-[#6F685A]"
              >
                Teks MRZ 2-Baris (TD3)
              </label>
              <textarea
                id="mrz-input"
                rows={3}
                value={mrzText}
                onChange={(e) => setMrzText(e.target.value)}
                placeholder={'P<IDNSANTOSO<<BUDI<<<<<<<<<<<<<<<<<<<<<<<<<<\nC123456788IDN8504124M3012316<<<<<<<<<<<<<<00'}
                className="veylix-input w-full px-3.5 py-2.5 font-mono text-xs uppercase leading-relaxed"
              />
              <p className="mt-1 text-[11px] text-[#6F685A]">
                Tempel 2 baris kode MRZ di bagian bawah halaman identitas paspor.
              </p>
            </div>

            <div>
              <label
                htmlFor="passport-photo"
                className="mb-1.5 block text-xs font-bold uppercase tracking-wider text-[#6F685A]"
              >
                Upload Foto Halaman Paspor (Opsional)
              </label>
              <label
                htmlFor="passport-photo"
                className="flex cursor-pointer flex-col items-center justify-center gap-2 rounded-2xl border border-dashed border-[#E4DEC9] bg-[#FBF9F4] p-4 text-center hover:border-[#D9A404] transition-colors"
              >
                <Upload className="h-5 w-5 text-[#8A6100]" />
                <span className="text-xs font-semibold text-[#2A261E]">
                  {fileName ? fileName : 'Pilih gambar halaman paspor (JPG/PNG)'}
                </span>
                <input
                  id="passport-photo"
                  type="file"
                  accept="image/*"
                  onChange={handleFileChange}
                  className="hidden"
                />
              </label>

              {imagePreview && (
                <div className="mt-3 overflow-hidden rounded-2xl border border-[#E4DEC9] bg-white p-2">
                  <img
                    src={imagePreview}
                    alt="Preview Halaman Paspor"
                    className="max-h-48 w-full rounded-xl object-contain"
                  />
                </div>
              )}
            </div>

            {error && (
              <div className="flex items-center gap-2 rounded-2xl border border-[#F6CCB9] bg-[#FCE8DF] p-3.5 text-xs font-medium text-[#9E4221]">
                <AlertCircle className="h-4 w-4 shrink-0" />
                <span>{error}</span>
              </div>
            )}

            <button
              type="submit"
              disabled={submitting}
              className="flex w-full items-center justify-center gap-2 rounded-full bg-[#2A261E] px-5 py-3 text-sm font-bold text-[#FDE896] shadow-sm hover:bg-[#3B362C] disabled:opacity-60 transition-colors"
            >
              <ScanLine className="h-4 w-4" />
              {submitting ? 'Memproses AI OCR...' : 'Analisis & Simpan Paspor'}
            </button>
          </form>
        </section>

        {/* Extraction Result Card */}
        <section className="veylix-card p-6 lg:col-span-6">
          <h2 className="flex items-center gap-2 text-base font-extrabold text-[#2A261E]">
            <ShieldCheck className="h-5 w-5 text-[#0F6B46]" />
            Hasil Ekstraksi AI OCR
          </h2>

          {!result ? (
            <div className="mt-6 flex min-h-[260px] flex-col items-center justify-center rounded-2xl border border-dashed border-[#E4DEC9] bg-[#EFECE3]/40 p-6 text-center">
              <ScanLine className="h-8 w-8 text-[#8A6100]" />
              <p className="mt-3 text-sm font-bold text-[#2A261E]">
                Belum Ada Hasil Ekstraksi
              </p>
              <p className="mt-1 max-w-xs text-xs text-[#6F685A]">
                Klik &ldquo;Isi Contoh MRZ Paspor RI&rdquo; lalu tekan &ldquo;Analisis &amp; Simpan Paspor&rdquo; untuk melihat hasil ekstraksi otomatis.
              </p>
            </div>
          ) : (
            <div data-testid="ocr-result-card" className="mt-4 space-y-4">
              {/* Compliance Banner */}
              {result.is_umrah_compliant ? (
                <div
                  data-testid="umrah-compliance-badge"
                  className="flex items-start gap-3 rounded-2xl border border-[#BCEAD3] bg-[#DFF5EA] p-4 text-[#0F6B46]"
                >
                  <CheckCircle2 className="mt-0.5 h-5 w-5 shrink-0" />
                  <div>
                    <p className="text-sm font-extrabold">
                      Memenuhi Syarat ≥ 6 Bulan
                    </p>
                    <p className="mt-0.5 text-xs">
                      {result.compliance_message ||
                        'Masa berlaku paspor memenuhi ketentuan visa Umroh Kerajaan Arab Saudi.'}
                    </p>
                  </div>
                </div>
              ) : (
                <div
                  data-testid="umrah-compliance-badge"
                  className="flex items-start gap-3 rounded-2xl border border-[#F6CCB9] bg-[#FCE8DF] p-4 text-[#9E4221]"
                >
                  <AlertTriangle className="mt-0.5 h-5 w-5 shrink-0" />
                  <div>
                    <p className="text-sm font-extrabold">
                      Masa Berlaku &lt; 6 Bulan — Wajib Perpanjang
                    </p>
                    <p className="mt-0.5 text-xs">
                      {result.compliance_message ||
                        'Paspor tidak memenuhi batas minimum 6 bulan sebelum keberangkatan.'}
                    </p>
                  </div>
                </div>
              )}

              {/* ICAO Check Digit Status */}
              <div className="flex flex-wrap items-center justify-between gap-2 rounded-2xl border border-[#E4DEC9] bg-white px-4 py-3">
                <span className="text-xs font-semibold text-[#6F685A]">
                  Status Check Digit ICAO 9303
                </span>
                {result.icao_check_digit_valid ? (
                  <PastelBadge tone="mint">
                    <CheckCircle2 className="h-3.5 w-3.5" />
                    <span>Valid</span>
                  </PastelBadge>
                ) : (
                  <PastelBadge tone="peach">
                    <AlertTriangle className="h-3.5 w-3.5" />
                    <span>Tidak Valid</span>
                  </PastelBadge>
                )}
              </div>

              {/* Extracted Fields Grid */}
              <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                <div className="rounded-2xl border border-[#E4DEC9] bg-white p-3.5">
                  <div className="flex items-center gap-1.5 text-[11px] font-semibold text-[#6F685A]">
                    <User className="h-3.5 w-3.5" />
                    Nama Lengkap
                  </div>
                  <p className="mt-1 text-sm font-extrabold text-[#2A261E]">
                    {result.full_name}
                  </p>
                </div>

                <div className="rounded-2xl border border-[#E4DEC9] bg-white p-3.5">
                  <div className="flex items-center gap-1.5 text-[11px] font-semibold text-[#6F685A]">
                    <Hash className="h-3.5 w-3.5" />
                    Nomor Paspor
                  </div>
                  <p className="mt-1 font-mono text-sm font-extrabold text-[#2A261E]">
                    {result.passport_number}
                  </p>
                </div>

                <div className="rounded-2xl border border-[#E4DEC9] bg-white p-3.5">
                  <div className="flex items-center gap-1.5 text-[11px] font-semibold text-[#6F685A]">
                    <Globe className="h-3.5 w-3.5" />
                    Kewarganegaraan
                  </div>
                  <p className="mt-1 text-sm font-bold text-[#2A261E]">
                    {result.nationality}
                  </p>
                </div>

                <div className="rounded-2xl border border-[#E4DEC9] bg-white p-3.5">
                  <div className="flex items-center gap-1.5 text-[11px] font-semibold text-[#6F685A]">
                    <User className="h-3.5 w-3.5" />
                    Jenis Kelamin
                  </div>
                  <p className="mt-1 text-sm font-bold text-[#2A261E]">
                    {result.gender === 'M'
                      ? 'Laki-laki (M)'
                      : result.gender === 'F'
                        ? 'Perempuan (F)'
                        : result.gender}
                  </p>
                </div>

                <div className="rounded-2xl border border-[#E4DEC9] bg-white p-3.5">
                  <div className="flex items-center gap-1.5 text-[11px] font-semibold text-[#6F685A]">
                    <Calendar className="h-3.5 w-3.5" />
                    Tanggal Lahir
                  </div>
                  <p className="mt-1 font-mono text-sm font-bold text-[#2A261E]">
                    {result.date_of_birth}
                  </p>
                </div>

                <div className="rounded-2xl border border-[#E4DEC9] bg-white p-3.5">
                  <div className="flex items-center gap-1.5 text-[11px] font-semibold text-[#6F685A]">
                    <Calendar className="h-3.5 w-3.5" />
                    Tanggal Kedaluwarsa
                  </div>
                  <p className="mt-1 font-mono text-sm font-bold text-[#2A261E]">
                    {result.expiry_date}
                  </p>
                </div>
              </div>
            </div>
          )}
        </section>
      </div>

      {/* Saved Passport History */}
      <section className="veylix-card p-6">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div>
            <h2 className="text-base font-extrabold text-[#2A261E]">
              Riwayat Paspor Tersimpan
            </h2>
            <p className="text-xs text-[#6F685A]">
              Daftar paspor jamaah yang telah dianalisis dan divalidasi.
            </p>
          </div>
          <button
            type="button"
            onClick={loadHistory}
            disabled={loadingHistory}
            className="inline-flex items-center gap-1.5 rounded-full border border-[#E4DEC9] bg-white px-4 py-2 text-xs font-bold text-[#2A261E]"
          >
            <RefreshCw
              className={`h-3.5 w-3.5 ${loadingHistory ? 'animate-spin' : ''}`}
            />
            Segarkan
          </button>
        </div>

        <div className="mt-4 overflow-x-auto">
          <table className="w-full text-left text-xs">
            <thead>
              <tr className="border-b border-[#E4DEC9] text-[#6F685A]">
                <th className="pb-3 font-semibold">Nama Lengkap</th>
                <th className="pb-3 font-semibold">Nomor Paspor</th>
                <th className="pb-3 font-semibold">Negara</th>
                <th className="pb-3 font-semibold">Kedaluwarsa</th>
                <th className="pb-3 font-semibold">ICAO 9303</th>
                <th className="pb-3 font-semibold">Kepatuhan Umroh</th>
                <th className="pb-3 font-semibold">Waktu Scan</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-[#E4DEC9]/60">
              {history.length === 0 ? (
                <tr>
                  <td colSpan={7} className="py-8 text-center text-[#6F685A]">
                    Belum ada riwayat paspor tersimpan.
                  </td>
                </tr>
              ) : (
                history.map((item) => (
                  <tr key={item.id}>
                    <td className="py-3.5 font-bold text-[#2A261E]">
                      {item.full_name}
                    </td>
                    <td className="py-3.5 font-mono font-semibold text-[#2A261E]">
                      {item.passport_number}
                    </td>
                    <td className="py-3.5 text-[#5A5346]">{item.nationality}</td>
                    <td className="py-3.5 font-mono text-[#5A5346]">
                      {item.expiry_date}
                    </td>
                    <td className="py-3.5">
                      <PastelBadge
                        tone={(item.icao_check_digit_valid ?? (item as PassportRecord & { check_digit_valid?: boolean }).check_digit_valid) ? 'mint' : 'peach'}
                      >
                        {(item.icao_check_digit_valid ?? (item as PassportRecord & { check_digit_valid?: boolean }).check_digit_valid) ? 'Valid' : 'Tidak Valid'}
                      </PastelBadge>
                    </td>
                    <td className="py-3.5">
                      <PastelBadge
                        tone={(item.is_umrah_compliant ?? (item as PassportRecord & { is_umrah_eligible?: boolean }).is_umrah_eligible) ? 'mint' : 'peach'}
                      >
                        {(item.is_umrah_compliant ?? (item as PassportRecord & { is_umrah_eligible?: boolean }).is_umrah_eligible)
                          ? 'Memenuhi Syarat ≥ 6 Bulan'
                          : 'Masa Berlaku < 6 Bulan'}
                      </PastelBadge>
                    </td>
                    <td className="py-3.5 text-[#6F685A]">
                      {formatDateTime(item.created_at)}
                    </td>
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
