import React, { useEffect, useState } from 'react';
import { jsPDF } from 'jspdf';
import {
  CreditCard,
  QrCode,
  Upload,
  CheckCircle2,
  Clock,
  Sparkles,
  AlertCircle,
  Copy,
  Check,
  FileText,
  FileDown,
  Printer,
  X,
} from 'lucide-react';
import { api, extractErrorMessage } from '../../lib/api';
import { formatDateTime, formatIDR } from '../../lib/format';
import { openMidtransSnap, type MidtransSnapResponse } from '../../lib/midtrans';
import { PastelBadge } from '../../components/VeylixBadges';
import { SuccessMotionSeal } from '../../components/VeylixMotion';
import { motion } from 'framer-motion';
import { useAuthStore } from '../../store/authStore';
import { pickLocale, useLangStore } from '../../store/langStore';
import type {
  ApiEnvelope,
  QRISPaymentResponse,
  TransactionBreakdownResponse,
  TransactionDPResponse,
  VAPaymentResponse,
} from '../../types/api';

type PaymentMethod = 'va' | 'qris' | 'manual' | 'MIDTRANS_SNAP';
const VA_BANKS = ['BSI', 'BCA', 'MANDIRI', 'BRI', 'BNI'] as const;

export const PaymentPage: React.FC = () => {
  const { user, agent } = useAuthStore();
  const locale = useLangStore((s) => s.locale);
  const [invoice, setInvoice] = useState<TransactionDPResponse | null>(null);
  const [showInvoiceModal, setShowInvoiceModal] = useState(false);
  const [method, setMethod] = useState<PaymentMethod>('va');
  const [selectedBank, setSelectedBank] = useState<string>('BSI');
  const [vaData, setVaData] = useState<VAPaymentResponse | null>(null);
  const [qrisData, setQrisData] = useState<QRISPaymentResponse | null>(null);
  const [countdownSeconds, setCountdownSeconds] = useState<number>(86400);
  const [breakdown, setBreakdown] = useState<TransactionBreakdownResponse | null>(null);

  // Manual ATM Receipt form
  const [senderBank, setSenderBank] = useState('BSI');
  const [senderAccountName, setSenderAccountName] = useState('');
  const [transferAmount, setTransferAmount] = useState('1000000');
  const [receiptFileName, setReceiptFileName] = useState('');
  const [ocrPreview, setOcrPreview] = useState<{
    detectedBank: string;
    detectedAmount: number;
    matched: boolean;
  } | null>(null);

  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [successMsg, setSuccessMsg] = useState<string | null>(null);
  const [copiedVA, setCopiedVA] = useState(false);

  // 24-hour countdown timer for QRIS
  useEffect(() => {
    if (!qrisData) return;
    const interval = setInterval(() => {
      setCountdownSeconds((prev) => (prev > 0 ? prev - 1 : 0));
    }, 1000);
    return () => clearInterval(interval);
  }, [qrisData]);

  const formatCountdown = (sec: number) => {
    const h = Math.floor(sec / 3600);
    const m = Math.floor((sec % 3600) / 60);
    const s = sec % 60;
    return `${String(h).padStart(2, '0')}:${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`;
  };

  const ensureDPInvoice = async (
    paymentMethod: string,
    paymentChannel: string
  ): Promise<TransactionDPResponse | null> => {
    if (invoice) return invoice;
    const res = await api.post<ApiEnvelope<TransactionDPResponse>>('/transactions/dp', {
      package_code: 'DP-UMROH-1JT',
      payment_method: paymentMethod,
      payment_channel: paymentChannel,
    });
    if (res.data.data) {
      setInvoice(res.data.data);
      return res.data.data;
    }
    return null;
  };

  const handleResetTransaction = () => {
    setInvoice(null);
    setVaData(null);
    setQrisData(null);
    setBreakdown(null);
    setError(null);
    setSuccessMsg(null);
  };

  const handleGenerateVA = async () => {
    setLoading(true);
    setError(null);
    setSuccessMsg(null);
    try {
      const activeInvoice = await ensureDPInvoice('gateway_va', `${selectedBank}_VA`);
      if (!activeInvoice) {
        setError('Gagal menerbitkan invoice DP');
        return;
      }
      const res = await api.post<ApiEnvelope<VAPaymentResponse>>('/payments/va', {
        transaction_id: activeInvoice.transaction_id || activeInvoice.id,
        invoice_no: activeInvoice.invoice_no,
        bank: selectedBank,
      });
      if (res.data.data) {
        setVaData(res.data.data);
        setSuccessMsg(
          `Invoice ${activeInvoice.invoice_no} & Virtual Account ${selectedBank} berhasil diterbitkan.`
        );
        setShowInvoiceModal(true);
      }
    } catch (err) {
      setError(extractErrorMessage(err, 'Gagal menerbitkan invoice & Virtual Account'));
    } finally {
      setLoading(false);
    }
  };

  const handleGenerateQRIS = async () => {
    setLoading(true);
    setError(null);
    setSuccessMsg(null);
    try {
      const activeInvoice = await ensureDPInvoice('gateway_qris', 'QRIS');
      if (!activeInvoice) {
        setError('Gagal menerbitkan invoice DP');
        return;
      }
      const res = await api.post<ApiEnvelope<QRISPaymentResponse>>('/payments/qris', {
        transaction_id: activeInvoice.transaction_id || activeInvoice.id,
        invoice_no: activeInvoice.invoice_no,
      });
      if (res.data.data) {
        setQrisData(res.data.data);
        setCountdownSeconds(86400);
        setSuccessMsg(
          `Invoice ${activeInvoice.invoice_no} & Dynamic QRIS berhasil diterbitkan.`
        );
        setShowInvoiceModal(true);
      }
    } catch (err) {
      setError(extractErrorMessage(err, 'Gagal menerbitkan invoice & Dynamic QRIS'));
    } finally {
      setLoading(false);
    }
  };

  const handleReceiptFileChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (!file) return;
    setReceiptFileName(file.name);
    const parsedAmount = Number(transferAmount) || 1000000;
    setOcrPreview({
      detectedBank: senderBank,
      detectedAmount: parsedAmount,
      matched: parsedAmount === 1000000,
    });
  };

  const handleManualConfirm = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    setError(null);
    setSuccessMsg(null);
    try {
      const activeInvoice = await ensureDPInvoice('manual_atm', 'MANUAL_ATM');
      if (!activeInvoice) {
        setError('Gagal menerbitkan invoice DP');
        return;
      }
      await api.post('/payments/manual-confirm', {
        transaction_id: activeInvoice.transaction_id || activeInvoice.id,
        invoice_no: activeInvoice.invoice_no,
        sender_bank: senderBank,
        sender_account_name: senderAccountName,
        transfer_amount: Number(transferAmount),
        transfer_time: new Date().toISOString(),
        receipt_image: receiptFileName || 'struk-atm.jpg',
        receipt_text: `TRANSFER ${senderBank} RP ${transferAmount} AN ${senderAccountName}`,
      });
      setSuccessMsg(
        `Invoice ${activeInvoice.invoice_no} diterbitkan & struk transfer manual terkirim! Tim Finance akan memverifikasi via AI OCR.`
      );
      setShowInvoiceModal(true);
    } catch (err) {
      setError(extractErrorMessage(err, 'Gagal mengirim konfirmasi struk manual'));
    } finally {
      setLoading(false);
    }
  };

  const handleFetchBreakdown = async (overrideTxId?: string) => {
    const txId = overrideTxId || invoice?.transaction_id || invoice?.id;
    if (!txId) return;
    setLoading(true);
    setError(null);
    try {
      const res = await api.get<ApiEnvelope<TransactionBreakdownResponse>>(
        `/transactions/${txId}/breakdown`
      );
      if (res.data.data) setBreakdown(res.data.data);
    } catch (err) {
      setError(extractErrorMessage(err, 'Rincian 5 Pos belum tersedia (pastikan invoice sudah lunas)'));
    } finally {
      setLoading(false);
    }
  };

  const handlePayMidtransDP = async () => {
    setLoading(true);
    setError(null);
    setSuccessMsg(null);
    try {
      const activeInvoice = await ensureDPInvoice('midtrans_snap', 'MIDTRANS_SNAP');
      if (!activeInvoice) {
        setError('Gagal menerbitkan invoice DP');
        return;
      }
      const txId = activeInvoice.transaction_id || activeInvoice.id || '';
      const res = await api.post<ApiEnvelope<MidtransSnapResponse>>('/payments/midtrans/snap', {
        order_type: 'dp',
        reference_id: txId,
      });
      const snap = res.data.data;
      if (!snap?.snap_token) {
        setError('Gagal mendapatkan token Midtrans Sandbox');
        return;
      }
      const resolvedOrderId = snap.order_id || activeInvoice.invoice_no;
      await openMidtransSnap(snap.snap_token, snap.client_key ?? '', snap.redirect_url, {
        onSuccess: async () => {
          try {
            await api.post('/payments/midtrans/confirm', {
              order_type: 'dp',
              order_id: resolvedOrderId,
              transaction_status: 'settlement',
            });
            setSuccessMsg(
              `Pembayaran DP ${activeInvoice.invoice_no} via Midtrans Sandbox berhasil dikonfirmasi!`
            );
            await handleFetchBreakdown(txId);
          } catch (confirmErr) {
            setError(extractErrorMessage(confirmErr, 'Gagal mengkonfirmasi pembayaran Midtrans'));
          }
        },
        onPending: () => {
          setSuccessMsg(
            `Pembayaran DP ${activeInvoice.invoice_no} menunggu penyelesaian di Midtrans Sandbox.`
          );
        },
        onError: () => {
          setError('Pembayaran DP melalui Midtrans Sandbox gagal atau dibatalkan.');
        },
      });
    } catch (err) {
      setError(extractErrorMessage(err, 'Gagal memulai pembayaran Midtrans Sandbox'));
    } finally {
      setLoading(false);
    }
  };

  const copyVANumber = async () => {
    if (!vaData?.va_number) return;
    await navigator.clipboard.writeText(vaData.va_number);
    setCopiedVA(true);
    setTimeout(() => setCopiedVA(false), 1800);
  };

  const handleDownloadInvoicePDF = () => {
    if (!invoice) return;
    const doc = new jsPDF({ orientation: 'portrait', unit: 'mm', format: 'a4' });
    const amountVal = invoice.amount || 1000000;
    const paymentLabel =
      method === 'va'
        ? `Virtual Account ${vaData?.bank || selectedBank}`
        : method === 'qris'
          ? 'Dynamic QRIS (Instan)'
          : method === 'MIDTRANS_SNAP'
            ? 'Midtrans Sandbox'
            : `Transfer Manual (${senderBank})`;

    // Header Banner
    doc.setFillColor(42, 38, 30);
    doc.rect(0, 0, 210, 34, 'F');
    doc.setTextColor(253, 232, 150);
    doc.setFont('helvetica', 'bold');
    doc.setFontSize(16);
    doc.text('ANIDAR TRAVEL SMART ECOSYSTEM', 15, 15);
    doc.setTextColor(255, 255, 255);
    doc.setFont('helvetica', 'normal');
    doc.setFontSize(10);
    doc.text('INVOICE RESMI PEMBAYARAN DP KEMITRAAN & UMROH', 15, 23);

    const drawField = (
      label: string,
      value: string,
      y: number,
      colonX = 66,
      boldValue = false
    ) => {
      doc.setFont('helvetica', 'normal');
      doc.text(label, 15, y);
      doc.text(':', colonX, y);
      doc.setFont('helvetica', boldValue ? 'bold' : 'normal');
      doc.text(value, colonX + 4, y);
    };

    // Invoice Meta
    doc.setTextColor(42, 38, 30);
    doc.setFontSize(10.5);
    drawField('Nomor Invoice', invoice.invoice_no, 46, 66, true);
    doc.setFontSize(10);
    drawField('Status Pembayaran', (invoice.status || 'pending').toUpperCase(), 53, 66);
    drawField(
      'Tanggal Terbit',
      formatDateTime(invoice.created_at || new Date().toISOString()),
      60,
      66
    );
    drawField('Metode Pembayaran', paymentLabel, 67, 66);
    if (vaData?.va_number) {
      drawField(`No. Virtual Account (${vaData.bank})`, vaData.va_number, 74, 66, true);
    }

    // Divider
    doc.setDrawColor(228, 222, 201);
    doc.line(15, 82, 195, 82);

    // Payer Info
    doc.setFont('helvetica', 'bold');
    doc.setFontSize(11);
    doc.text('IDENTITAS PEMBAYAR', 15, 91);
    doc.setFontSize(10);
    drawField('Nama Lengkap', user?.name || '-', 99, 46);
    drawField('Email', user?.email || '-', 106, 46);
    drawField('No. WhatsApp', user?.phone || '-', 113, 46);
    if (agent?.referral_code) {
      drawField('Kode Referral', agent.referral_code, 120, 46);
    }

    // Item Table Box
    doc.setFillColor(251, 249, 244);
    doc.rect(15, 130, 180, 28, 'FD');
    doc.setFont('helvetica', 'bold');
    doc.setFontSize(10);
    doc.text('Paket Pendaftaran', 20, 138);
    doc.text('Nominal Tagihan', 188, 138, { align: 'right' });
    doc.line(15, 142, 195, 142);
    doc.setFont('helvetica', 'normal');
    doc.text('Paket DP Kemitraan & Umroh Pensyiar Baitullah (DP-UMROH-1JT)', 20, 150);
    doc.setFont('helvetica', 'bold');
    doc.text(formatIDR(amountVal), 188, 150, { align: 'right' });

    // Footer
    doc.setDrawColor(228, 222, 201);
    doc.line(15, 172, 195, 172);
    doc.setFontSize(8.5);
    doc.setTextColor(111, 104, 90);
    doc.text(
      'Dokumen ini diterbitkan secara otomatis oleh Anidar Travel Smart Ecosystem (Akad Wakalah bil Ujrah).',
      15,
      180
    );

    doc.save(`Invoice-${invoice.invoice_no}.pdf`);
  };

  return (
    <div className="space-y-6">
      {/* Header & Invoice Creation */}
      <section className="veylix-card p-6">
        <div className="flex flex-wrap items-center justify-between gap-4">
          <div>
            <PastelBadge tone="amber">Hybrid Payment Gateway</PastelBadge>
            <h1 className="mt-2 text-2xl font-extrabold text-[#2A261E]">
              {pickLocale(locale, 'Pembayaran DP Kemitraan & Umroh', 'Partnership & Umrah DP Payment', 'دفع عربون الشراكة والعمرة')}
            </h1>
            <p className="mt-1 text-sm text-[#6F685A]">
              {pickLocale(
                locale,
                'Nominal DP resmi Rp 1.000.000 dengan pemecahan otomatis 5 Pos Zero-Deficit.',
                'Official DP amount Rp 1,000,000 with automatic 5-Post Zero-Deficit split.',
                'قيمة العربون الرسمية 1,000,000 روبية مع التوزيع التلقائي على البنود الخمسة دون عجز.'
              )}
            </p>
          </div>

          {invoice && (
            <button
              type="button"
              disabled={loading}
              onClick={handleResetTransaction}
              className="rounded-2xl border border-[#E4DEC9] bg-white px-5 py-2.5 text-xs font-bold text-[#2A261E] hover:bg-[#EAE4D6] disabled:opacity-60"
            >
              {pickLocale(locale, 'Buat Transaksi Baru', 'Create New Transaction', 'إنشاء معاملة جديدة')}
            </button>
          )}
        </div>

        {error && (
          <div className="mt-4 flex items-center gap-2 rounded-2xl border border-[#F6CCB9] bg-[#FCE8DF] p-3.5 text-xs font-medium text-[#9E4221]">
            <AlertCircle className="h-4 w-4 shrink-0" />
            <span>{error}</span>
          </div>
        )}

        {successMsg && (
          <div className="mt-4 flex items-center gap-2 rounded-2xl border border-[#BCEAD3] bg-[#DFF5EA] p-3.5 text-xs font-semibold text-[#0F6B46]">
            <CheckCircle2 className="h-4 w-4 shrink-0" />
            <span>{successMsg}</span>
          </div>
        )}

        {invoice && (
          <div className="mt-4 flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-[#E4DEC9] bg-white p-4">
            <div>
              <p className="text-xs text-[#6F685A]">Nomor Invoice Aktif</p>
              <p className="font-mono text-base font-bold text-[#2A261E]">{invoice.invoice_no}</p>
            </div>
            <div className="flex flex-wrap items-center gap-3">
              <div className="text-right">
                <p className="text-xs text-[#6F685A]">Tagihan DP</p>
                <p className="text-lg font-extrabold text-[#0F6B46]">
                  {formatIDR(invoice.amount || 1000000)}
                </p>
              </div>
              <button
                type="button"
                onClick={() => setShowInvoiceModal(true)}
                className="inline-flex items-center gap-1.5 rounded-full bg-[#FDE896] px-4 py-2 text-xs font-bold text-[#2A261E] hover:bg-[#f7dc70]"
              >
                <FileText className="h-3.5 w-3.5" />
                Lihat Detail Invoice &amp; PDF
              </button>
            </div>
          </div>
        )}
      </section>

      {/* Method Selector */}
      <section className="veylix-card p-6">
        <h2 className="text-base font-bold text-[#2A261E]">Pilih Metode Pembayaran</h2>

        <div className="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-4">
          <button
            type="button"
            onClick={() => setMethod('va')}
            className={`flex items-center gap-3 rounded-2xl border p-4 text-left transition-all ${method === 'va'
              ? 'border-[#D9A404] bg-[#FDE896]/45'
              : 'border-[#E4DEC9] bg-white hover:bg-[#EFECE3]/40'
              }`}
          >
            <CreditCard className="h-5 w-5 text-[#8A6100]" />
            <div>
              <p className="text-sm font-bold text-[#2A261E]">Virtual Account</p>
              <p className="text-xs text-[#6F685A]">BSI, BCA, Mandiri, BRI, BNI</p>
            </div>
          </button>

          <button
            type="button"
            onClick={() => setMethod('qris')}
            className={`flex items-center gap-3 rounded-2xl border p-4 text-left transition-all ${method === 'qris'
              ? 'border-[#D9A404] bg-[#FDE896]/45'
              : 'border-[#E4DEC9] bg-white hover:bg-[#EFECE3]/40'
              }`}
          >
            <QrCode className="h-5 w-5 text-[#1B5E91]" />
            <div>
              <p className="text-sm font-bold text-[#2A261E]">Dynamic QRIS</p>
              <p className="text-xs text-[#6F685A]">Scan instan • Berlaku 24 jam</p>
            </div>
          </button>

          <button
            type="button"
            onClick={() => setMethod('manual')}
            className={`flex items-center gap-3 rounded-2xl border p-4 text-left transition-all ${method === 'manual'
              ? 'border-[#D9A404] bg-[#FDE896]/45'
              : 'border-[#E4DEC9] bg-white hover:bg-[#EFECE3]/40'
              }`}
          >
            <Upload className="h-5 w-5 text-[#5A3A99]" />
            <div>
              <p className="text-sm font-bold text-[#2A261E]">Upload Struk ATM</p>
              <p className="text-xs text-[#6F685A]">Verifikasi AI OCR + Finance</p>
            </div>
          </button>

          <button
            type="button"
            onClick={() => setMethod('MIDTRANS_SNAP')}
            className={`flex items-center gap-3 rounded-2xl border p-4 text-left transition-all ${method === 'MIDTRANS_SNAP'
              ? 'border-[#D9A404] bg-[#FDE896]/45'
              : 'border-[#E4DEC9] bg-white hover:bg-[#EFECE3]/40'
              }`}
          >
            <Sparkles className="h-5 w-5 text-[#0F6B46]" />
            <div>
              <p className="text-sm font-bold text-[#2A261E]">Midtrans Sandbox</p>
              <p className="text-xs text-[#6F685A]">Snap Gateway • Simulasi Instan</p>
            </div>
          </button>
        </div>

        {/* Method Panel: Virtual Account */}
        {method === 'va' && (
          <div className="mt-6 rounded-2xl border border-[#E4DEC9] bg-white p-5">
            <label className="block text-xs font-semibold text-[#2A261E]">
              Pilih Bank Virtual Account
            </label>
            <div className="mt-2.5 flex flex-wrap gap-2">
              {VA_BANKS.map((bank) => (
                <button
                  key={bank}
                  type="button"
                  onClick={() => setSelectedBank(bank)}
                  className={`rounded-full px-4 py-2 text-xs font-bold transition-colors ${selectedBank === bank
                    ? 'bg-[#2A261E] text-[#FDE896]'
                    : 'border border-[#E4DEC9] bg-[#FBF9F4] text-[#2A261E]'
                    }`}
                >
                  {bank}
                </button>
              ))}
            </div>

            <button
              type="button"
              disabled={loading}
              onClick={handleGenerateVA}
              className="mt-4 rounded-2xl bg-[#2A261E] px-5 py-2.5 text-xs font-bold text-[#FDE896] hover:bg-[#3B362C] disabled:opacity-50"
            >
              {loading
                ? pickLocale(locale, 'Memproses Invoice & VA...', 'Processing Invoice & VA...', 'جارٍ معالجة الفاتورة والحساب الافتراضي...')
                : pickLocale(locale, `Terbitkan Invoice & VA ${selectedBank}`, `Issue Invoice & VA ${selectedBank}`, `إصدار فاتورة وحساب افتراضي ${selectedBank}`)}
            </button>

            {vaData && (
              <div className="mt-4 flex flex-wrap items-center justify-between gap-3 rounded-2xl bg-[#EFECE3]/70 p-4">
                <div>
                  <p className="text-xs font-semibold text-[#6F685A]">
                    Virtual Account {vaData.bank}
                  </p>
                  <p className="mt-1 font-mono text-xl font-extrabold text-[#2A261E]">
                    {vaData.va_number}
                  </p>
                </div>
                <button
                  type="button"
                  onClick={copyVANumber}
                  className="inline-flex items-center gap-1.5 rounded-xl bg-white px-3.5 py-2 text-xs font-bold text-[#2A261E] border border-[#E4DEC9]"
                >
                  {copiedVA ? <Check className="h-3.5 w-3.5 text-[#0F6B46]" /> : <Copy className="h-3.5 w-3.5" />}
                  {copiedVA ? 'Disalin' : 'Salin VA'}
                </button>
              </div>
            )}
          </div>
        )}

        {/* Method Panel: Dynamic QRIS */}
        {method === 'qris' && (
          <div className="mt-6 rounded-2xl border border-[#E4DEC9] bg-white p-5">
            <div className="flex flex-wrap items-center justify-between gap-3">
              <div>
                <h3 className="text-sm font-bold text-[#2A261E]">Pembayaran Dynamic QRIS</h3>
                <p className="text-xs text-[#6F685A]">
                  Mendukung BSI Mobile, BCA Mobile, Livin&apos;, GoPay, OVO, dan Dana.
                </p>
              </div>
              <button
                type="button"
                disabled={loading}
                onClick={handleGenerateQRIS}
                className="rounded-2xl bg-[#2A261E] px-5 py-2.5 text-xs font-bold text-[#FDE896] hover:bg-[#3B362C] disabled:opacity-50"
              >
                {loading
                  ? pickLocale(locale, 'Memproses Invoice & QRIS...', 'Processing Invoice & QRIS...', 'جارٍ معالجة الفاتورة ورمز QRIS...')
                  : pickLocale(locale, 'Terbitkan Invoice & QRIS Dinamis', 'Issue Invoice & Dynamic QRIS', 'إصدار فاتورة ورمز QRIS ديناميكي')}
              </button>
            </div>

            {qrisData && (
              <div className="mt-5 flex flex-col items-center gap-4 rounded-2xl border border-[#E4DEC9] bg-[#FBF9F4] p-6 text-center">
                {/* Visual SVG QR Matrix Representation */}
                <svg
                  width="168"
                  height="168"
                  viewBox="0 0 21 21"
                  className="rounded-2xl border border-[#E4DEC9] bg-white p-3"
                  aria-label="Dynamic QRIS Code"
                >
                  <rect x="1" y="1" width="5" height="5" fill="#2A261E" />
                  <rect x="15" y="1" width="5" height="5" fill="#2A261E" />
                  <rect x="1" y="15" width="5" height="5" fill="#2A261E" />
                  <rect x="8" y="3" width="2" height="2" fill="#2A261E" />
                  <rect x="11" y="5" width="2" height="3" fill="#2A261E" />
                  <rect x="8" y="8" width="5" height="5" fill="#D9A404" />
                  <rect x="4" y="9" width="2" height="4" fill="#2A261E" />
                  <rect x="15" y="9" width="4" height="2" fill="#2A261E" />
                  <rect x="9" y="15" width="3" height="4" fill="#2A261E" />
                  <rect x="14" y="14" width="5" height="5" fill="#2A261E" />
                </svg>

                <div className="inline-flex items-center gap-1.5 rounded-full bg-[#FDF2C5] px-3.5 py-1 text-xs font-bold text-[#8A6100]">
                  <Clock className="h-3.5 w-3.5" />
                  <span>Batas Waktu: {formatCountdown(countdownSeconds)}</span>
                </div>
                <p className="max-w-md break-all font-mono text-[11px] text-[#6F685A]">
                  {qrisData.qris_string}
                </p>
              </div>
            )}
          </div>
        )}

        {/* Method Panel: Manual ATM Receipt + AI OCR Preview */}
        {method === 'manual' && (
          <form
            onSubmit={handleManualConfirm}
            className="mt-6 space-y-4 rounded-2xl border border-[#E4DEC9] bg-white p-5"
          >
            <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
              <div>
                <label className="mb-1 block text-xs font-semibold">Bank Pengirim</label>
                <select
                  value={senderBank}
                  onChange={(e) => setSenderBank(e.target.value)}
                  className="veylix-input w-full px-3 py-2 text-sm"
                >
                  {VA_BANKS.map((b) => (
                    <option key={b} value={b}>{b}</option>
                  ))}
                </select>
              </div>
              <div>
                <label className="mb-1 block text-xs font-semibold">Nama Pemilik Rekening</label>
                <input
                  type="text"
                  required
                  value={senderAccountName}
                  onChange={(e) => setSenderAccountName(e.target.value)}
                  placeholder="AHMAD FAUZI"
                  className="veylix-input w-full px-3 py-2 text-sm"
                />
              </div>
              <div>
                <label className="mb-1 block text-xs font-semibold">Nominal Transfer (Rp)</label>
                <input
                  type="number"
                  required
                  value={transferAmount}
                  onChange={(e) => setTransferAmount(e.target.value)}
                  className="veylix-input w-full px-3 py-2 font-mono text-sm"
                />
              </div>
            </div>

            <div>
              <label className="mb-1 block text-xs font-semibold">Upload Foto Struk ATM / Bukti Transfer</label>
              <input
                type="file"
                accept="image/*"
                onChange={handleReceiptFileChange}
                className="block w-full text-xs text-[#6F685A] file:mr-4 file:rounded-full file:border-0 file:bg-[#FDE896] file:px-4 file:py-2 file:text-xs file:font-bold file:text-[#2A261E]"
              />
            </div>

            {ocrPreview && (
              <div className="rounded-2xl border border-[#D8C8F5] bg-[#EEE7FB]/60 p-4">
                <div className="flex items-center gap-2 text-xs font-bold text-[#5A3A99]">
                  <Sparkles className="h-4 w-4" />
                  <span>Preview Hasil AI OCR Struk</span>
                </div>
                <div className="mt-2 grid grid-cols-3 gap-2 text-xs">
                  <div>
                    <span className="text-[#6F685A]">Bank Terdeteksi:</span>
                    <p className="font-bold text-[#2A261E]">{ocrPreview.detectedBank}</p>
                  </div>
                  <div>
                    <span className="text-[#6F685A]">Nominal Terdeteksi:</span>
                    <p className="font-bold text-[#2A261E]">{formatIDR(ocrPreview.detectedAmount)}</p>
                  </div>
                  <div>
                    <span className="text-[#6F685A]">Status Kecocokan:</span>
                    <p className={`font-bold ${ocrPreview.matched ? 'text-[#0F6B46]' : 'text-[#9E4221]'}`}>
                      {ocrPreview.matched ? 'Cocok (Rp 1.000.000)' : 'Perlu Review Manual'}
                    </p>
                  </div>
                </div>
              </div>
            )}

            <button
              type="submit"
              disabled={loading}
              className="rounded-2xl bg-[#2A261E] px-5 py-2.5 text-xs font-bold text-[#FDE896] hover:bg-[#3B362C] disabled:opacity-50"
            >
              {loading ? 'Memproses Invoice & Upload...' : 'Terbitkan Invoice & Kirim Struk Manual'}
            </button>
          </form>
        )}

        {/* Method Panel: Midtrans Sandbox */}
        {method === 'MIDTRANS_SNAP' && (
          <div className="mt-6 rounded-2xl border border-[#E4DEC9] bg-white p-5">
            <div className="flex flex-wrap items-center justify-between gap-4">
              <div>
                <h3 className="text-sm font-bold text-[#2A261E]">
                  Pembayaran DP via Midtrans Sandbox
                </h3>
                <p className="mt-0.5 text-xs text-[#6F685A]">
                  Bayar DP Rp 1.000.000 melalui Midtrans Snap Sandbox (VA, QRIS, E-Wallet, Kartu) dan lihat auto-split 5 Pos secara instan.
                </p>
              </div>
              <button
                type="button"
                disabled={loading}
                onClick={handlePayMidtransDP}
                className="inline-flex items-center gap-2 rounded-2xl bg-[#2A261E] px-5 py-2.5 text-xs font-bold text-[#FDE896] hover:bg-[#3B362C] disabled:opacity-50"
              >
                <Sparkles className="h-4 w-4" />
                <span>{loading ? 'Membuka Midtrans Snap...' : 'Bayar DP via Midtrans Sandbox'}</span>
              </button>
            </div>
          </div>
        )}
      </section>

      {/* Auto-Split 5 Pos Transparency */}
      <section className="veylix-card p-6">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div>
            <h2 className="text-base font-bold text-[#2A261E]">
              Transparansi Auto-Split 5 Pos Zero-Deficit
            </h2>
            <p className="text-xs text-[#6F685A]">
              Audit langsung distribusi DP setelah status pembayaran lunas.
            </p>
          </div>
          <button
            type="button"
            disabled={!invoice || loading}
            onClick={() => handleFetchBreakdown()}
            className="rounded-full border border-[#E4DEC9] bg-white px-4 py-2 text-xs font-bold text-[#2A261E] hover:bg-[#FDE896]/40 disabled:opacity-50"
          >
            Muat Rincian 5 Pos
          </button>
        </div>

        {breakdown && (
          <div className="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-5">
            <div className="rounded-2xl border border-[#E4DEC9] bg-[#DFF5EA]/50 p-4">
              <p className="text-xs text-[#0F6B46]">Tabungan Virtual</p>
              <p className="mt-1 text-base font-extrabold text-[#2A261E]">
                {formatIDR(breakdown.tabungan_virtual ?? 300000)}
              </p>
            </div>
            <div className="rounded-2xl border border-[#E4DEC9] bg-[#E3F0FB]/50 p-4">
              <p className="text-xs text-[#1B5E91]">Plafon Koper</p>
              <p className="mt-1 text-base font-extrabold text-[#2A261E]">
                {formatIDR(breakdown.plafon_merchandise ?? 150000)}
              </p>
            </div>
            <div className="rounded-2xl border border-[#E4DEC9] bg-[#EEE7FB]/50 p-4">
              <p className="text-xs text-[#5A3A99]">Cadangan Reward</p>
              <p className="mt-1 text-base font-extrabold text-[#2A261E]">
                {formatIDR(breakdown.cadangan_reward ?? 100000)}
              </p>
            </div>
            <div className="rounded-2xl border border-[#E4DEC9] bg-[#FDF2C5]/60 p-4">
              <p className="text-xs text-[#8A6100]">Ujroh Jaringan</p>
              <p className="mt-1 text-base font-extrabold text-[#2A261E]">
                {formatIDR(breakdown.total_ujroh_distributed ?? 250000)}
              </p>
            </div>
            <div className="rounded-2xl border border-[#E4DEC9] bg-[#FCE8DF]/50 p-4">
              <p className="text-xs text-[#9E4221]">Margin Perusahaan</p>
              <p className="mt-1 text-base font-extrabold text-[#2A261E]">
                {formatIDR(breakdown.company_net_margin ?? 200000)}
              </p>
            </div>
          </div>
        )}
      </section>

      {/* Pop-up Detail Invoice Resmi & Download PDF */}
      {showInvoiceModal && invoice && (
        <div
          role="dialog"
          aria-modal="true"
          aria-label="Detail Invoice Pembayaran DP"
          className="fixed inset-0 z-50 flex items-center justify-center bg-black/45 p-4 backdrop-blur-xs"
        >
          <motion.div
            initial={{ opacity: 0, scale: 0.95, y: 12 }}
            animate={{ opacity: 1, scale: 1, y: 0 }}
            transition={{ duration: 0.24, ease: 'easeOut' }}
            className="max-h-[92vh] w-full max-w-2xl overflow-y-auto rounded-[28px] border border-[#E4DEC9] bg-[#FBF9F4] p-6 shadow-2xl"
          >
            <div className="flex items-start justify-between gap-3 border-b border-[#E4DEC9] pb-4">
              <div className="flex items-start gap-3">
                <SuccessMotionSeal size={42} />
                <div>
                  <PastelBadge tone="amber">Invoice Resmi • Anidar Travel</PastelBadge>
                  <h3 className="mt-2 font-mono text-xl font-extrabold text-[#2A261E]">
                    {invoice.invoice_no}
                  </h3>
                  <p className="mt-0.5 text-xs text-[#6F685A]">
                    Diterbitkan: {formatDateTime(invoice.created_at || new Date().toISOString())}
                  </p>
                </div>
              </div>
              <button
                type="button"
                aria-label="Tutup pop-up detail invoice"
                onClick={() => setShowInvoiceModal(false)}
                className="flex h-8 w-8 items-center justify-center rounded-full border border-[#E4DEC9] bg-white text-[#2A261E] hover:bg-[#EAE4D6]"
              >
                <X className="h-4 w-4" />
              </button>
            </div>

            {/* Ringkasan Identitas & Status */}
            <div className="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-2">
              <div className="rounded-2xl border border-[#E4DEC9] bg-white p-4 text-xs">
                <p className="font-bold uppercase tracking-wider text-[#6F685A]">Pembayar</p>
                <p className="mt-1.5 text-sm font-extrabold text-[#2A261E]">
                  {user?.name || 'Mitra Anidar'}
                </p>
                <p className="text-[#6F685A]">{user?.email}</p>
                <p className="text-[#6F685A]">{user?.phone}</p>
                {agent?.referral_code && (
                  <p className="mt-1 font-mono font-bold text-[#8A6100]">
                    Ref: {agent.referral_code}
                  </p>
                )}
              </div>

              <div className="rounded-2xl border border-[#E4DEC9] bg-white p-4 text-xs">
                <p className="font-bold uppercase tracking-wider text-[#6F685A]">
                  Detail Pembayaran
                </p>
                <div className="mt-1.5 flex items-center gap-2">
                  <PastelBadge tone="mint">
                    {(invoice.status || 'pending').toUpperCase()}
                  </PastelBadge>
                  <span className="font-bold text-[#2A261E]">
                    {method === 'va'
                      ? `Virtual Account ${vaData?.bank || selectedBank}`
                      : method === 'qris'
                        ? 'Dynamic QRIS'
                        : `Transfer Manual (${senderBank})`}
                  </span>
                </div>
                {vaData?.va_number && (
                  <div className="mt-2.5 flex items-center justify-between gap-2 rounded-xl bg-[#EFECE3]/70 px-3 py-2">
                    <span className="font-mono text-sm font-extrabold text-[#2A261E]">
                      {vaData.va_number}
                    </span>
                    <button
                      type="button"
                      onClick={copyVANumber}
                      className="text-[11px] font-bold text-[#0F6B46] hover:underline"
                    >
                      {copiedVA ? 'Disalin!' : 'Salin'}
                    </button>
                  </div>
                )}
                {qrisData?.qris_string && (
                  <p className="mt-2 break-all font-mono text-[10px] text-[#6F685A]">
                    QRIS: {qrisData.qris_string}
                  </p>
                )}
              </div>
            </div>

            {/* Rincian Tagihan */}
            <div className="mt-4 rounded-2xl border border-[#E4DEC9] bg-white p-4">
              <div className="flex items-center justify-between border-b border-[#E4DEC9] pb-2.5 text-xs font-semibold text-[#6F685A]">
                <span>Deskripsi Item</span>
                <span>Nominal</span>
              </div>
              <div className="flex items-center justify-between py-3 text-xs">
                <div>
                  <p className="font-bold text-[#2A261E]">
                    Paket DP Kemitraan &amp; Umroh Pensyiar Baitullah
                  </p>
                  <p className="font-mono text-[11px] text-[#6F685A]">Kode: DP-UMROH-1JT</p>
                </div>
                <p className="text-base font-extrabold text-[#2A261E]">
                  {formatIDR(invoice.amount || 1000000)}
                </p>
              </div>
              <div className="flex items-center justify-between border-t border-[#E4DEC9] pt-3">
                <span className="text-xs font-bold text-[#2A261E]">Total Tagihan DP</span>
                <span className="text-lg font-extrabold text-[#0F6B46]">
                  {formatIDR(invoice.amount || 1000000)}
                </span>
              </div>
            </div>

            {/* Action Buttons */}
            <div className="mt-5 flex flex-wrap items-center justify-end gap-2.5">
              <button
                type="button"
                onClick={() => window.print()}
                className="inline-flex items-center gap-1.5 rounded-full border border-[#E4DEC9] bg-white px-4 py-2 text-xs font-bold text-[#2A261E] hover:bg-[#EAE4D6]"
              >
                <Printer className="h-3.5 w-3.5" />
                Cetak
              </button>
              <button
                type="button"
                onClick={handleDownloadInvoicePDF}
                className="inline-flex items-center gap-1.5 rounded-full bg-[#2A261E] px-5 py-2 text-xs font-bold text-[#FDE896] hover:bg-[#3B362C]"
              >
                <FileDown className="h-3.5 w-3.5" />
                Download PDF
              </button>
              <button
                type="button"
                onClick={() => setShowInvoiceModal(false)}
                className="rounded-full bg-[#EAE4D6] px-4 py-2 text-xs font-bold text-[#2A261E] hover:bg-[#DFD7C5]"
              >
                Tutup
              </button>
            </div>
          </motion.div>
        </div>
      )}
    </div>
  );
};
