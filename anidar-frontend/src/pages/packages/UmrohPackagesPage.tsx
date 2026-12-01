import React, { useCallback, useEffect, useMemo, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import {
  Plane,
  Search,
  Calendar,
  Building2,
  Users,
  Clock,
  Plus,
  Pencil,
  Wallet,
  PiggyBank,
  CheckCircle2,
  AlertCircle,
  RefreshCw,
  X,
  Ticket,
  ClipboardList,
  CreditCard,
  Landmark,
  Copy,
  Check,
  Upload,
} from 'lucide-react';
import { api, extractErrorMessage } from '../../lib/api';
import { formatIDR } from '../../lib/format';
import { openMidtransSnap, type MidtransSnapResponse } from '../../lib/midtrans';
import { PastelBadge } from '../../components/VeylixBadges';
import { useAuthStore } from '../../store/authStore';
import { pickLocale, useLangStore } from '../../store/langStore';
import type {
  AgentAdminItem,
  AdminSavePackageRequest,
  ApiEnvelope,
  CreateUmrohBookingRequest,
  UmrohBooking,
  UmrohPackage,
} from '../../types/api';

type ActiveTab = 'packages' | 'my_bookings' | 'admin_bookings';

interface ManualInvoiceResponse {
  invoice_no: string;
  amount: number;
  already_exists: boolean;
  status?: string;
  booking_id?: string;
  transaction_id?: string;
}

const CATEGORY_FILTERS = [
  { value: 'ALL', label: 'Semua' },
  { value: 'REGULER', label: 'REGULER' },
  { value: 'VIP', label: 'VIP' },
  { value: 'KEAGENAN', label: 'KEAGENAN' },
] as const;

const BOOKING_STATUS_OPTIONS = [
  { value: 'pending_dp', label: 'Menunggu DP (pending_dp)' },
  { value: 'dp_paid', label: 'DP Lunas (dp_paid)' },
  { value: 'paid_in_full', label: 'Lunas (paid_in_full)' },
  { value: 'departed', label: 'Berangkat (departed)' },
  { value: 'cancelled', label: 'Dibatalkan (cancelled)' },
] as const;

function formatPackageDate(dateStr?: string | null): string {
  if (!dateStr) return '-';
  const d = new Date(dateStr);
  if (Number.isNaN(d.getTime())) return dateStr;
  return new Intl.DateTimeFormat('id-ID', {
    day: 'numeric',
    month: 'short',
    year: 'numeric',
  }).format(d);
}

function getCategoryTone(category: string): 'ice' | 'amber' | 'lavender' | 'mint' {
  switch (category.toUpperCase()) {
    case 'VIP':
      return 'amber';
    case 'KEAGENAN':
      return 'lavender';
    case 'REGULER':
      return 'ice';
    default:
      return 'mint';
  }
}

function renderBookingStatusBadge(status: string) {
  const normalized = status.toLowerCase();
  switch (normalized) {
    case 'departed':
      return <PastelBadge tone="lavender">Berangkat (departed)</PastelBadge>;
    case 'paid_in_full':
      return <PastelBadge tone="mint">Lunas (paid_in_full)</PastelBadge>;
    case 'dp_paid':
      return <PastelBadge tone="ice">DP Lunas (dp_paid)</PastelBadge>;
    case 'cancelled':
      return <PastelBadge tone="peach">Dibatalkan (cancelled)</PastelBadge>;
    case 'pending_dp':
    default:
      return <PastelBadge tone="amber">Menunggu DP (pending_dp)</PastelBadge>;
  }
}

const EMPTY_PACKAGE_FORM: AdminSavePackageRequest = {
  name: '',
  description: '',
  category: 'REGULER',
  duration_days: 9,
  airline: 'Garuda Indonesia',
  hotel_makkah: '',
  hotel_madinah: '',
  departure_date: '',
  quota: 45,
  price: 28500000,
  is_active: true,
};

export const UmrohPackagesPage: React.FC = () => {
  const navigate = useNavigate();
  const { user, agent } = useAuthStore();
  const locale = useLangStore((s) => s.locale);
  const role = user?.role ?? 'jamaah';
  const isSuperAdmin = role === 'super_admin';
  const isAdminOrFinance = role === 'super_admin' || role === 'finance';

  const savingsBalance = agent?.savings_balance ?? 0;
  const walletBalance = agent?.wallet_balance ?? 0;

  const [activeTab, setActiveTab] = useState<ActiveTab>('packages');
  const [packages, setPackages] = useState<UmrohPackage[]>([]);
  const [myBookings, setMyBookings] = useState<UmrohBooking[]>([]);
  const [adminBookings, setAdminBookings] = useState<UmrohBooking[]>([]);

  const [loadingPackages, setLoadingPackages] = useState(true);
  const [loadingMyBookings, setLoadingMyBookings] = useState(false);
  const [loadingAdminBookings, setLoadingAdminBookings] = useState(false);

  const [selectedCategory, setSelectedCategory] = useState<string>('ALL');
  const [searchQuery, setSearchQuery] = useState('');

  const [errorMsg, setErrorMsg] = useState<string | null>(null);
  const [successMsg, setSuccessMsg] = useState<string | null>(null);

  // Booking modal state
  const [bookingPkg, setBookingPkg] = useState<UmrohPackage | null>(null);
  const [paxInput, setPaxInput] = useState<string>('1');
  const [useSavings, setUseSavings] = useState<boolean>(false);
  const [useUjroh, setUseUjroh] = useState<boolean>(false);
  const [bookingNotes, setBookingNotes] = useState<string>('');
  const [submittingBooking, setSubmittingBooking] = useState(false);
  const [adminAgents, setAdminAgents] = useState<AgentAdminItem[]>([]);
  const [selectedTargetUserId, setSelectedTargetUserId] = useState<string>('');
  const [targetUsername, setTargetUsername] = useState<string>('');

  // Admin package modal state
  const [packageModalOpen, setPackageModalOpen] = useState(false);
  const [editingPackage, setEditingPackage] = useState<UmrohPackage | null>(null);
  const [packageForm, setPackageForm] = useState<AdminSavePackageRequest>(EMPTY_PACKAGE_FORM);
  const [savingPackage, setSavingPackage] = useState(false);

  // Admin booking status update state
  const [statusDrafts, setStatusDrafts] = useState<Record<string, string>>({});
  const [updatingBookingId, setUpdatingBookingId] = useState<string | null>(null);
  const [payingBookingId, setPayingBookingId] = useState<string | null>(null);

  // Manual transfer invoice modal state
  const [creatingManualInvoiceId, setCreatingManualInvoiceId] = useState<string | null>(null);
  const [manualInvoiceBooking, setManualInvoiceBooking] = useState<UmrohBooking | null>(null);
  const [manualInvoice, setManualInvoice] = useState<ManualInvoiceResponse | null>(null);
  const [manualAmountInput, setManualAmountInput] = useState<string>('');
  const [regeneratingManualInvoice, setRegeneratingManualInvoice] = useState(false);
  const [copiedInvoiceNo, setCopiedInvoiceNo] = useState(false);
  const [manualModalError, setManualModalError] = useState<string | null>(null);

  const fetchPackages = useCallback(async () => {
    setLoadingPackages(true);
    try {
      const res = await api.get<ApiEnvelope<UmrohPackage[]>>('/packages');
      setPackages(res.data.data ?? []);
    } catch (err) {
      setErrorMsg(extractErrorMessage(err, 'Gagal memuat daftar paket umroh'));
    } finally {
      setLoadingPackages(false);
    }
  }, []);

  const fetchMyBookings = useCallback(async () => {
    setLoadingMyBookings(true);
    try {
      const res = await api.get<ApiEnvelope<UmrohBooking[]>>('/packages/bookings/my');
      setMyBookings(res.data.data ?? []);
    } catch (err) {
      setErrorMsg(extractErrorMessage(err, 'Gagal memuat daftar booking Anda'));
    } finally {
      setLoadingMyBookings(false);
    }
  }, []);

  const fetchAdminBookings = useCallback(async () => {
    if (!isAdminOrFinance) return;
    setLoadingAdminBookings(true);
    try {
      const res = await api.get<ApiEnvelope<UmrohBooking[]>>('/admin/packages/bookings');
      const list = res.data.data ?? [];
      setAdminBookings(list);
      const drafts: Record<string, string> = {};
      list.forEach((b) => {
        drafts[b.id] = b.status;
      });
      setStatusDrafts(drafts);
    } catch (err) {
      setErrorMsg(extractErrorMessage(err, 'Gagal memuat daftar booking jamaah'));
    } finally {
      setLoadingAdminBookings(false);
    }
  }, [isAdminOrFinance]);

  useEffect(() => {
    fetchPackages();
  }, [fetchPackages]);

  useEffect(() => {
    if (activeTab === 'my_bookings') {
      fetchMyBookings();
    } else if (activeTab === 'admin_bookings' && isAdminOrFinance) {
      fetchAdminBookings();
    }
  }, [activeTab, fetchMyBookings, fetchAdminBookings, isAdminOrFinance]);

  const isAlreadyAgent =
    !isAdminOrFinance &&
    (savingsBalance > 0 ||
      (Boolean(agent?.rank_code) && agent?.rank_code !== 'CNPB') ||
      Boolean(agent?.has_completed_umrah));

  const filteredPackages = useMemo(() => {
    const q = searchQuery.trim().toLowerCase();
    return packages.filter((pkg) => {
      if (
        isAlreadyAgent &&
        !isAdminOrFinance &&
        (pkg.name.toLowerCase().includes('paket dp keagenan') ||
          (pkg.category.toUpperCase() === 'KEAGENAN' && pkg.duration_days === 0))
      ) {
        return false;
      }
      const matchesCategory =
        selectedCategory === 'ALL' ||
        pkg.category.toUpperCase() === selectedCategory.toUpperCase();
      const matchesSearch =
        !q ||
        pkg.name.toLowerCase().includes(q) ||
        pkg.airline.toLowerCase().includes(q) ||
        pkg.hotel_makkah.toLowerCase().includes(q) ||
        pkg.hotel_madinah.toLowerCase().includes(q);
      return matchesCategory && matchesSearch;
    });
  }, [packages, selectedCategory, searchQuery, isAlreadyAgent, isAdminOrFinance, savingsBalance, agent]);

  const selectedTargetAgent = useMemo(
    () => adminAgents.find((a) => a.user_id === selectedTargetUserId),
    [adminAgents, selectedTargetUserId]
  );

  const effectiveSavingsBalance = isAdminOrFinance ? 0 : savingsBalance;
  const effectiveWalletBalance = isAdminOrFinance
    ? (selectedTargetAgent?.wallet_balance ?? 0)
    : walletBalance;

  const maxBookingSeats = Math.max(1, bookingPkg?.available_seats ?? 1);
  const parsedPaxInput = parseInt(paxInput, 10);
  const paxCount =
    Number.isFinite(parsedPaxInput) && parsedPaxInput >= 1
      ? Math.min(parsedPaxInput, maxBookingSeats)
      : 1;

  // Real-time booking deduction calculation
  const bookingSummary = useMemo(() => {
    if (!bookingPkg) {
      return {
        totalPrice: 0,
        savingsDeduction: 0,
        ujrohDeduction: 0,
        remainingBill: 0,
      };
    }
    const safePax = Math.max(1, Number.isFinite(paxCount) ? paxCount : 1);
    const totalPrice = bookingPkg.price * safePax;
    const savingsDeduction = useSavings ? Math.min(effectiveSavingsBalance, totalPrice) : 0;
    const afterSavings = Math.max(0, totalPrice - savingsDeduction);
    const ujrohDeduction = useUjroh ? Math.min(effectiveWalletBalance, afterSavings) : 0;
    const remainingBill = Math.max(0, totalPrice - savingsDeduction - ujrohDeduction);

    return {
      totalPrice,
      savingsDeduction,
      ujrohDeduction,
      remainingBill,
    };
  }, [bookingPkg, paxCount, useSavings, useUjroh, effectiveSavingsBalance, effectiveWalletBalance]);

  const openBookingModal = (pkg: UmrohPackage) => {
    setErrorMsg(null);
    setSuccessMsg(null);
    setBookingPkg(pkg);
    setPaxInput('1');
    setUseSavings(false);
    setUseUjroh(false);
    setBookingNotes('');
    setSelectedTargetUserId('');
    setTargetUsername('');
    if (isSuperAdmin && adminAgents.length === 0) {
      api
        .get<ApiEnvelope<AgentAdminItem[]>>('/admin/agents')
        .then((res) => {
          if (Array.isArray(res.data.data)) {
            setAdminAgents(res.data.data);
          }
        })
        .catch(() => {});
    }
  };

  const closeBookingModal = () => {
    setBookingPkg(null);
  };

  const handleSubmitBooking = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!bookingPkg) return;
    if (isAdminOrFinance && !selectedTargetUserId && !targetUsername.trim()) {
      setErrorMsg('Untuk booking melalui akun Admin, wajib memilih atau mengisi username/email user tujuan.');
      return;
    }
    setErrorMsg(null);
    setSuccessMsg(null);
    setSubmittingBooking(true);

    try {
      const payload: CreateUmrohBookingRequest = {
        package_id: bookingPkg.id,
        pax_count: Math.max(1, paxCount),
        use_savings: useSavings,
        use_ujroh: useUjroh,
        notes: bookingNotes.trim() || undefined,
        ...(isAdminOrFinance && selectedTargetUserId ? { target_user_id: selectedTargetUserId } : {}),
        ...(isAdminOrFinance && !selectedTargetUserId && targetUsername.trim()
          ? { target_username: targetUsername.trim() }
          : {}),
      };
      const res = await api.post<ApiEnvelope<UmrohBooking>>('/packages/book', payload);
      const created = res.data.data;
      setSuccessMsg(
        created?.booking_code
          ? `Booking berhasil dibuat dengan kode ${created.booking_code}.`
          : 'Booking paket umroh berhasil dibuat.'
      );
      setBookingPkg(null);
      await fetchPackages();
      await fetchMyBookings();
      if (isAdminOrFinance) {
        await fetchAdminBookings();
      }
    } catch (err) {
      setErrorMsg(extractErrorMessage(err, 'Gagal melakukan booking paket umroh'));
    } finally {
      setSubmittingBooking(false);
    }
  };

  const openCreatePackageModal = () => {
    setEditingPackage(null);
    setPackageForm(EMPTY_PACKAGE_FORM);
    setPackageModalOpen(true);
  };

  const openEditPackageModal = (pkg: UmrohPackage) => {
    setEditingPackage(pkg);
    setPackageForm({
      name: pkg.name,
      description: pkg.description ?? '',
      category: pkg.category,
      duration_days: pkg.duration_days,
      airline: pkg.airline,
      hotel_makkah: pkg.hotel_makkah,
      hotel_madinah: pkg.hotel_madinah,
      departure_date: pkg.departure_date ? pkg.departure_date.slice(0, 10) : '',
      quota: pkg.quota,
      available_seats: pkg.available_seats,
      price: pkg.price,
      is_active: pkg.is_active ?? true,
    });
    setPackageModalOpen(true);
  };

  const handleSavePackage = async (e: React.FormEvent) => {
    e.preventDefault();
    setErrorMsg(null);
    setSuccessMsg(null);
    setSavingPackage(true);

    try {
      if (editingPackage) {
        await api.put<ApiEnvelope<UmrohPackage>>(
          `/admin/packages/${editingPackage.id}`,
          packageForm
        );
        setSuccessMsg(`Paket "${packageForm.name}" berhasil diperbarui.`);
      } else {
        await api.post<ApiEnvelope<UmrohPackage>>('/admin/packages', packageForm);
        setSuccessMsg(`Paket "${packageForm.name}" berhasil ditambahkan.`);
      }
      setPackageModalOpen(false);
      await fetchPackages();
    } catch (err) {
      setErrorMsg(extractErrorMessage(err, 'Gagal menyimpan paket umroh'));
    } finally {
      setSavingPackage(false);
    }
  };

  const handleUpdateBookingStatus = async (bookingId: string) => {
    const newStatus = statusDrafts[bookingId];
    if (!newStatus) return;
    setErrorMsg(null);
    setSuccessMsg(null);
    setUpdatingBookingId(bookingId);

    try {
      await api.patch(`/admin/packages/bookings/${bookingId}/status`, {
        status: newStatus,
      });
      setSuccessMsg('Status booking jamaah berhasil diperbarui.');
      await fetchAdminBookings();
    } catch (err) {
      setErrorMsg(extractErrorMessage(err, 'Gagal memperbarui status booking'));
    } finally {
      setUpdatingBookingId(null);
    }
  };

  const handlePayBookingMidtrans = async (booking: UmrohBooking) => {
    setErrorMsg(null);
    setSuccessMsg(null);
    setPayingBookingId(booking.id);
    try {
      const res = await api.post<ApiEnvelope<MidtransSnapResponse>>('/payments/midtrans/snap', {
        order_type: 'umroh_booking',
        reference_id: booking.id,
      });
      const snap = res.data.data;
      if (!snap?.snap_token) {
        setErrorMsg('Gagal mendapatkan token Midtrans Sandbox.');
        return;
      }
      const resolvedOrderId = snap.order_id || booking.booking_code || booking.id;
      await openMidtransSnap(snap.snap_token, snap.client_key ?? '', snap.redirect_url, {
        onSuccess: async () => {
          try {
            await api.post('/payments/midtrans/confirm', {
              order_type: 'umroh_booking',
              order_id: resolvedOrderId,
              transaction_status: 'settlement',
            });
            setSuccessMsg(`Pembayaran booking ${resolvedOrderId} berhasil dikonfirmasi.`);
            await fetchMyBookings();
          } catch (confirmErr) {
            setErrorMsg(extractErrorMessage(confirmErr, 'Gagal mengkonfirmasi pembayaran booking'));
          }
        },
        onPending: () => {
          setSuccessMsg(`Pembayaran booking ${booking.booking_code} menunggu penyelesaian.`);
        },
        onError: () => {
          setErrorMsg(`Pembayaran Midtrans untuk booking ${booking.booking_code} gagal atau dibatalkan.`);
        },
      });
    } catch (err) {
      setErrorMsg(extractErrorMessage(err, 'Gagal memulai pembayaran Midtrans Sandbox'));
    } finally {
      setPayingBookingId(null);
    }
  };

  const handleOpenManualTransfer = async (booking: UmrohBooking) => {
    setErrorMsg(null);
    setSuccessMsg(null);
    setManualModalError(null);
    setCopiedInvoiceNo(false);
    setCreatingManualInvoiceId(booking.id);
    try {
      const res = await api.post<ApiEnvelope<ManualInvoiceResponse>>(
        `/packages/bookings/${booking.id}/manual-invoice`,
        { amount: booking.remaining_amount }
      );
      const data = res.data.data;
      if (!data?.invoice_no) {
        setErrorMsg('Gagal mendapatkan data invoice transfer manual.');
        return;
      }
      setManualInvoiceBooking(booking);
      setManualInvoice(data);
      setManualAmountInput(String(data.amount ?? booking.remaining_amount));
    } catch (err) {
      setErrorMsg(extractErrorMessage(err, 'Gagal menerbitkan invoice transfer manual'));
    } finally {
      setCreatingManualInvoiceId(null);
    }
  };

  const handleRegenerateManualInvoice = async () => {
    if (!manualInvoiceBooking || !manualInvoice) return;
    const parsedAmount = Number(manualAmountInput);
    if (!Number.isFinite(parsedAmount) || parsedAmount <= 0 || parsedAmount === manualInvoice.amount) {
      return;
    }

    setManualModalError(null);
    setCopiedInvoiceNo(false);
    setRegeneratingManualInvoice(true);
    try {
      const res = await api.post<ApiEnvelope<ManualInvoiceResponse>>(
        `/packages/bookings/${manualInvoiceBooking.id}/manual-invoice`,
        { amount: parsedAmount }
      );
      const data = res.data.data;
      if (!data?.invoice_no) {
        setManualModalError('Gagal menerbitkan invoice baru.');
        return;
      }
      setManualInvoice(data);
      setManualAmountInput(String(data.amount ?? parsedAmount));
    } catch (err) {
      setManualModalError(extractErrorMessage(err, 'Gagal menerbitkan invoice baru dengan nominal berbeda'));
    } finally {
      setRegeneratingManualInvoice(false);
    }
  };

  const handleCopyInvoiceNo = () => {
    if (!manualInvoice?.invoice_no) return;
    if (typeof navigator !== 'undefined' && navigator.clipboard?.writeText) {
      void navigator.clipboard.writeText(manualInvoice.invoice_no);
    }
    setCopiedInvoiceNo(true);
    window.setTimeout(() => setCopiedInvoiceNo(false), 2000);
  };

  const closeManualInvoiceModal = () => {
    setManualInvoiceBooking(null);
    setManualInvoice(null);
    setManualAmountInput('');
    setManualModalError(null);
    setCopiedInvoiceNo(false);
  };

  const parsedManualAmount = Number(manualAmountInput);
  const canRegenerateManualInvoice =
    Boolean(manualInvoice) &&
    Number.isFinite(parsedManualAmount) &&
    parsedManualAmount > 0 &&
    parsedManualAmount !== manualInvoice?.amount;

  return (
    <div className="space-y-5">
      {/* Header Banner */}
      <section className="rounded-[24px] border border-[#E4DEC9] bg-[#FBF9F4] p-5 sm:p-6 shadow-[0_10px_28px_-18px_rgba(42,38,30,0.14)]">
        <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
          <div className="flex items-start gap-3.5">
            <div className="flex h-12 w-12 shrink-0 items-center justify-center rounded-2xl bg-[#FDE896] text-[#2A261E] shadow-xs">
              <Plane className="h-6 w-6" />
            </div>
            <div>
              <div className="flex flex-wrap items-center gap-2">
                <h1 className="text-xl sm:text-2xl font-extrabold tracking-tight text-[#2A261E]">
                  {pickLocale(locale, 'Paket Umroh & Keberangkatan', 'Umrah Packages & Departures', 'باقات العمرة ومواعيد المغادرة')}
                </h1>
                <PastelBadge tone="amber">Veylix Syariah</PastelBadge>
              </div>
              <p className="mt-1 text-sm text-[#6F685A]">
                {pickLocale(
                  locale,
                  'Pilih paket keberangkatan terbaik, gunakan saldo Tabungan Umroh atau Dompet Ujroh secara transparan.',
                  'Choose the best departure package and transparently use your Umrah Savings or Ujroh Wallet balance.',
                  'اختر أفضل باقة سفر واستخدم رصيد مدخرات العمرة أو محفظة الأجرة بشفافية.'
                )}
              </p>
            </div>
          </div>

          <div className="flex flex-wrap items-center gap-2">
            {isSuperAdmin && (
              <button
                type="button"
                onClick={openCreatePackageModal}
                className="inline-flex items-center gap-2 rounded-2xl bg-[#2A261E] px-4 py-2.5 text-sm font-bold text-[#FDE896] shadow-xs hover:bg-[#3B362C] transition-colors"
              >
                <Plus className="h-4 w-4" />
                <span>{pickLocale(locale, '+ Tambah Paket Umroh', '+ Add Umrah Package', '+ إضافة باقة عمرة')}</span>
              </button>
            )}
          </div>
        </div>

        {/* Navigation Tabs */}
        <div className="mt-5 flex flex-wrap gap-2 border-t border-[#E4DEC9] pt-4">
          <button
            type="button"
            onClick={() => setActiveTab('packages')}
            className={`inline-flex items-center gap-2 rounded-full px-4 py-2 text-xs sm:text-sm font-bold transition-colors ${
              activeTab === 'packages'
                ? 'bg-[#FDE896] text-[#2A261E] shadow-xs'
                : 'bg-[#EAE4D6]/70 text-[#5A5346] hover:bg-[#EAE4D6]'
            }`}
          >
            <Plane className="h-4 w-4" />
            <span>{pickLocale(locale, 'Daftar Paket Umroh', 'Umrah Package List', 'قائمة باقات العمرة')}</span>
          </button>

          <button
            type="button"
            onClick={() => setActiveTab('my_bookings')}
            className={`inline-flex items-center gap-2 rounded-full px-4 py-2 text-xs sm:text-sm font-bold transition-colors ${
              activeTab === 'my_bookings'
                ? 'bg-[#FDE896] text-[#2A261E] shadow-xs'
                : 'bg-[#EAE4D6]/70 text-[#5A5346] hover:bg-[#EAE4D6]'
            }`}
          >
            <Ticket className="h-4 w-4" />
            <span>{pickLocale(locale, 'Booking Saya', 'My Bookings', 'حجوزاتي')}</span>
          </button>

          {isAdminOrFinance && (
            <button
              type="button"
              onClick={() => setActiveTab('admin_bookings')}
              className={`inline-flex items-center gap-2 rounded-full px-4 py-2 text-xs sm:text-sm font-bold transition-colors ${
                activeTab === 'admin_bookings'
                  ? 'bg-[#FDE896] text-[#2A261E] shadow-xs'
                  : 'bg-[#EAE4D6]/70 text-[#5A5346] hover:bg-[#EAE4D6]'
              }`}
            >
              <ClipboardList className="h-4 w-4" />
              <span>{pickLocale(locale, 'Kelola Booking Jamaah', 'Manage Pilgrim Bookings', 'إدارة حجوزات المعتمرين')}</span>
            </button>
          )}
        </div>
      </section>

      {/* Alerts */}
      {errorMsg && (
        <div
          role="alert"
          className="flex items-center gap-2.5 rounded-2xl border border-[#F6CCB9] bg-[#FCE8DF] px-4 py-3 text-sm font-semibold text-[#9E4221]"
        >
          <AlertCircle className="h-4 w-4 shrink-0" />
          <span>{errorMsg}</span>
        </div>
      )}

      {successMsg && (
        <div
          role="status"
          className="flex items-center gap-2.5 rounded-2xl border border-[#BCEAD3] bg-[#DFF5EA] px-4 py-3 text-sm font-semibold text-[#0F6B46]"
        >
          <CheckCircle2 className="h-4 w-4 shrink-0" />
          <span>{successMsg}</span>
        </div>
      )}

      {/* TAB 1: DAFTAR PAKET UMROH */}
      {activeTab === 'packages' && (
        <div className="space-y-5">
          {/* Filter & Search Bar */}
          <div className="flex flex-col gap-3 rounded-[20px] border border-[#E4DEC9] bg-[#FBF9F4] p-4 sm:flex-row sm:items-center sm:justify-between">
            <div className="flex flex-wrap items-center gap-2">
              {CATEGORY_FILTERS.map((cat) => (
                <button
                  key={cat.value}
                  type="button"
                  onClick={() => setSelectedCategory(cat.value)}
                  className={`rounded-full px-3.5 py-1.5 text-xs font-bold transition-colors ${
                    selectedCategory === cat.value
                      ? 'bg-[#2A261E] text-[#FDE896]'
                      : 'border border-[#E4DEC9] bg-[#EAE4D6]/60 text-[#5A5346] hover:bg-[#EAE4D6]'
                  }`}
                >
                  {cat.label}
                </button>
              ))}
            </div>

            <div className="relative w-full sm:w-72">
              <Search className="pointer-events-none absolute left-3.5 top-1/2 h-4 w-4 -translate-y-1/2 text-[#6F685A]" />
              <input
                type="text"
                value={searchQuery}
                onChange={(e) => setSearchQuery(e.target.value)}
                placeholder="Cari nama paket umroh..."
                aria-label="Cari nama paket umroh"
                className="w-full rounded-full border border-[#E4DEC9] bg-[#EFECE3]/60 py-2 pl-9 pr-4 text-xs sm:text-sm font-medium text-[#2A261E] placeholder-[#6F685A] focus:border-[#D9A404] focus:bg-white focus:outline-none"
              />
            </div>
          </div>

          {/* Package Cards Grid */}
          {loadingPackages ? (
            <div className="grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-3">
              {[1, 2, 3].map((idx) => (
                <div
                  key={idx}
                  className="h-72 animate-pulse rounded-[24px] border border-[#E4DEC9] bg-[#FBF9F4] p-5"
                />
              ))}
            </div>
          ) : filteredPackages.length === 0 ? (
            <div className="rounded-[24px] border border-[#E4DEC9] bg-[#FBF9F4] p-10 text-center">
              <Plane className="mx-auto h-10 w-10 text-[#6F685A]" />
              <p className="mt-3 text-base font-bold text-[#2A261E]">
                Paket Umroh tidak ditemukan
              </p>
              <p className="mt-1 text-sm text-[#6F685A]">
                Coba ubah filter kategori atau kata kunci pencarian Anda.
              </p>
            </div>
          ) : (
            <div className="grid grid-cols-1 gap-5 md:grid-cols-2 xl:grid-cols-3">
              {filteredPackages.map((pkg) => {
                const isSoldOut = pkg.available_seats <= 0;
                return (
                  <article
                    key={pkg.id}
                    className="flex flex-col justify-between overflow-hidden rounded-[24px] border border-[#E4DEC9] bg-[#FBF9F4] shadow-[0_10px_28px_-18px_rgba(42,38,30,0.14)] transition-transform hover:-translate-y-0.5"
                  >
                    <div>
                      {/* Package Hero Image */}
                      <div className="relative h-44 w-full overflow-hidden bg-[#EAE4D6]">
                        {pkg.image_url ? (
                          <img
                            src={pkg.image_url}
                            alt={pkg.name}
                            className="h-full w-full object-cover"
                            onError={(e) => {
                              (e.currentTarget as HTMLImageElement).style.display = 'none';
                            }}
                          />
                        ) : null}
                        <div className="absolute inset-x-3 top-3 flex items-center justify-between gap-2">
                          <PastelBadge tone={getCategoryTone(pkg.category)}>
                            {pkg.category}
                          </PastelBadge>
                          <span className="inline-flex items-center gap-1 rounded-full border border-[#E4DEC9] bg-[#FBF9F4]/95 px-2.5 py-1 text-xs font-bold text-[#2A261E] backdrop-blur-xs">
                            <Clock className="h-3.5 w-3.5 text-[#8A6100]" />
                            {pkg.duration_days} Hari
                          </span>
                        </div>
                      </div>

                      <div className="p-5 pb-0">
                      {/* Package Title */}
                      <h2 className="mt-3 text-lg font-extrabold tracking-tight text-[#2A261E]">
                        {pkg.name}
                      </h2>
                      {pkg.description && (
                        <p className="mt-1 line-clamp-2 text-xs text-[#6F685A]">
                          {pkg.description}
                        </p>
                      )}

                      {/* Details Grid */}
                      <div className="mt-4 space-y-2.5 rounded-2xl border border-[#E4DEC9] bg-[#EAE4D6]/40 p-3.5 text-xs text-[#2A261E]">
                        <div className="flex items-center justify-between gap-2">
                          <span className="inline-flex items-center gap-1.5 text-[#6F685A]">
                            <Plane className="h-3.5 w-3.5" />
                            Maskapai
                          </span>
                          <span className="font-bold">{pkg.airline}</span>
                        </div>
                        <div className="flex items-center justify-between gap-2">
                          <span className="inline-flex items-center gap-1.5 text-[#6F685A]">
                            <Building2 className="h-3.5 w-3.5" />
                            Hotel Makkah
                          </span>
                          <span className="truncate font-bold max-w-[160px]" title={pkg.hotel_makkah}>
                            {pkg.hotel_makkah}
                          </span>
                        </div>
                        <div className="flex items-center justify-between gap-2">
                          <span className="inline-flex items-center gap-1.5 text-[#6F685A]">
                            <Building2 className="h-3.5 w-3.5" />
                            Hotel Madinah
                          </span>
                          <span className="truncate font-bold max-w-[160px]" title={pkg.hotel_madinah}>
                            {pkg.hotel_madinah}
                          </span>
                        </div>
                        <div className="flex items-center justify-between gap-2">
                          <span className="inline-flex items-center gap-1.5 text-[#6F685A]">
                            <Calendar className="h-3.5 w-3.5" />
                            Keberangkatan
                          </span>
                          <span className="font-bold">
                            {formatPackageDate(pkg.departure_date)}
                          </span>
                        </div>
                        <div className="flex items-center justify-between gap-2">
                          <span className="inline-flex items-center gap-1.5 text-[#6F685A]">
                            <Users className="h-3.5 w-3.5" />
                            Sisa Kursi
                          </span>
                          <span
                            className={`font-bold ${
                              isSoldOut ? 'text-[#9E4221]' : 'text-[#0F6B46]'
                            }`}
                          >
                            {pkg.available_seats} / {pkg.quota} Kursi
                          </span>
                        </div>
                      </div>
                      </div>
                    </div>

                    {/* Footer: Price & Actions */}
                    <div className="mt-4 border-t border-[#E4DEC9] p-5 pt-4">
                      <div className="flex items-end justify-between gap-2">
                        <div>
                          <div className="text-[11px] font-semibold uppercase tracking-wider text-[#6F685A]">
                            Harga per Jamaah
                          </div>
                          <div className="text-lg font-extrabold text-[#2A261E]">
                            {formatIDR(pkg.price)}
                          </div>
                        </div>

                        <div className="flex items-center gap-2">
                          {isSuperAdmin && (
                            <button
                              type="button"
                              onClick={() => openEditPackageModal(pkg)}
                              aria-label={`Edit Paket ${pkg.name}`}
                              className="inline-flex items-center gap-1.5 rounded-xl border border-[#E4DEC9] bg-[#EAE4D6] px-3 py-2 text-xs font-bold text-[#2A261E] hover:bg-[#DFD7C5] transition-colors"
                            >
                              <Pencil className="h-3.5 w-3.5" />
                              <span>Edit Paket</span>
                            </button>
                          )}
                          <button
                            type="button"
                            disabled={isSoldOut}
                            onClick={() => openBookingModal(pkg)}
                            className="inline-flex items-center gap-1.5 rounded-xl bg-[#FDE896] px-4 py-2 text-xs sm:text-sm font-extrabold text-[#2A261E] shadow-xs hover:bg-[#F9DE73] disabled:cursor-not-allowed disabled:opacity-50 transition-colors"
                          >
                            <span>{isSoldOut ? 'Kuota Penuh' : 'Booking Paket'}</span>
                          </button>
                        </div>
                      </div>
                    </div>
                  </article>
                );
              })}
            </div>
          )}
        </div>
      )}

      {/* TAB 2: BOOKING SAYA */}
      {activeTab === 'my_bookings' && (
        <section className="rounded-[24px] border border-[#E4DEC9] bg-[#FBF9F4] p-5 sm:p-6 shadow-[0_10px_28px_-18px_rgba(42,38,30,0.14)]">
          <div className="flex items-center justify-between gap-3 pb-4 border-b border-[#E4DEC9]">
            <div>
              <h2 className="text-lg font-extrabold text-[#2A261E]">
                Daftar Booking Saya
              </h2>
              <p className="text-xs text-[#6F685A]">
                Pantau kode booking, potongan saldo tabungan/ujroh, dan status keberangkatan Anda.
              </p>
            </div>
            <button
              type="button"
              onClick={fetchMyBookings}
              className="inline-flex items-center gap-1.5 rounded-xl border border-[#E4DEC9] bg-[#EAE4D6]/70 px-3 py-2 text-xs font-bold text-[#2A261E] hover:bg-[#EAE4D6]"
            >
              <RefreshCw className="h-3.5 w-3.5" />
              <span>Muat Ulang</span>
            </button>
          </div>

          {loadingMyBookings ? (
            <div className="py-10 text-center text-sm text-[#6F685A]">
              Memuat data booking...
            </div>
          ) : myBookings.length === 0 ? (
            <div className="py-10 text-center">
              <Ticket className="mx-auto h-10 w-10 text-[#6F685A]" />
              <p className="mt-2 text-sm font-bold text-[#2A261E]">
                Belum ada booking paket umroh
              </p>
              <p className="mt-1 text-xs text-[#6F685A]">
                Pilih paket umroh di tab Daftar Paket Umroh untuk mulai mendaftar.
              </p>
            </div>
          ) : (
            <div className="mt-4 space-y-3">
              {myBookings.map((booking) => (
                <div
                  key={booking.id}
                  className="flex flex-col gap-4 rounded-2xl border border-[#E4DEC9] bg-[#EAE4D6]/35 p-4 sm:flex-row sm:items-center sm:justify-between"
                >
                  <div className="space-y-1.5">
                    <div className="flex flex-wrap items-center gap-2">
                      <span className="rounded-lg bg-[#2A261E] px-2.5 py-1 text-xs font-extrabold tracking-wide text-[#FDE896]">
                        {booking.booking_code}
                      </span>
                      {renderBookingStatusBadge(booking.status)}
                    </div>
                    <h3 className="text-base font-extrabold text-[#2A261E]">
                      {booking.package_name ?? booking.package?.name ?? 'Paket Umroh'}
                    </h3>
                    <div className="flex flex-wrap gap-x-4 gap-y-1 text-xs text-[#6F685A]">
                      <span>
                        Jumlah Jamaah:{' '}
                        <strong className="text-[#2A261E]">{booking.pax_count} Pax</strong>
                      </span>
                      <span>
                        Potongan Tabungan:{' '}
                        <strong className="text-[#0F6B46]">
                          {formatIDR(booking.savings_deducted)}
                        </strong>
                      </span>
                      <span>
                        Potongan Ujroh:{' '}
                        <strong className="text-[#0F6B46]">
                          {formatIDR(booking.ujroh_deducted)}
                        </strong>
                      </span>
                    </div>
                    {booking.notes && (
                      <p className="text-xs italic text-[#6F685A]">
                        Catatan: {booking.notes}
                      </p>
                    )}
                  </div>

                  <div className="sm:text-right">
                    <div className="text-[11px] font-semibold uppercase tracking-wider text-[#6F685A]">
                      Sisa Pembayaran
                    </div>
                    <div className="text-lg font-extrabold text-[#2A261E]">
                      {formatIDR(booking.remaining_amount)}
                    </div>
                    <div className="text-xs text-[#6F685A]">
                      Total: {formatIDR(booking.total_price)}
                    </div>
                    {(booking.status === 'pending_dp' || booking.status === 'pending') && (
                      <div className="mt-2.5 flex flex-wrap items-center gap-2 sm:justify-end">
                        <button
                          type="button"
                          disabled={payingBookingId === booking.id}
                          onClick={() => handlePayBookingMidtrans(booking)}
                          className="inline-flex items-center gap-1.5 rounded-xl bg-[#2A261E] px-3.5 py-2 text-xs font-bold text-[#FDE896] hover:bg-[#3B362C] disabled:opacity-50"
                        >
                          <CreditCard className="h-3.5 w-3.5" />
                          <span>
                            {payingBookingId === booking.id
                              ? 'Memproses...'
                              : 'Bayar via Midtrans Sandbox'}
                          </span>
                        </button>
                        <button
                          type="button"
                          disabled={creatingManualInvoiceId === booking.id}
                          onClick={() => handleOpenManualTransfer(booking)}
                          className="inline-flex items-center gap-1.5 rounded-xl border border-[#E4DEC9] bg-[#FBF9F4] px-3.5 py-2 text-xs font-bold text-[#2A261E] hover:bg-[#EAE4D6] disabled:opacity-50"
                        >
                          <Landmark className="h-3.5 w-3.5" />
                          <span>
                            {creatingManualInvoiceId === booking.id
                              ? 'Memproses...'
                              : 'Manual Transfer'}
                          </span>
                        </button>
                      </div>
                    )}
                  </div>
                </div>
              ))}
            </div>
          )}
        </section>
      )}

      {/* TAB 3: KELOLA BOOKING JAMAAH (SUPER ADMIN & FINANCE) */}
      {activeTab === 'admin_bookings' && isAdminOrFinance && (
        <section className="rounded-[24px] border border-[#E4DEC9] bg-[#FBF9F4] p-5 sm:p-6 shadow-[0_10px_28px_-18px_rgba(42,38,30,0.14)]">
          <div className="flex items-center justify-between gap-3 pb-4 border-b border-[#E4DEC9]">
            <div>
              <h2 className="text-lg font-extrabold text-[#2A261E]">
                Kelola Booking Jamaah
              </h2>
              <p className="text-xs text-[#6F685A]">
                Verifikasi pembayaran DP, pelunasan, dan pembaruan status keberangkatan jamaah.
              </p>
            </div>
            <button
              type="button"
              onClick={fetchAdminBookings}
              className="inline-flex items-center gap-1.5 rounded-xl border border-[#E4DEC9] bg-[#EAE4D6]/70 px-3 py-2 text-xs font-bold text-[#2A261E] hover:bg-[#EAE4D6]"
            >
              <RefreshCw className="h-3.5 w-3.5" />
              <span>Muat Ulang</span>
            </button>
          </div>

          {loadingAdminBookings ? (
            <div className="py-10 text-center text-sm text-[#6F685A]">
              Memuat seluruh booking jamaah...
            </div>
          ) : adminBookings.length === 0 ? (
            <div className="py-10 text-center text-sm text-[#6F685A]">
              Belum ada booking jamaah tercatat.
            </div>
          ) : (
            <div className="mt-4 space-y-3">
              {adminBookings.map((booking) => (
                <div
                  key={booking.id}
                  className="flex flex-col gap-4 rounded-2xl border border-[#E4DEC9] bg-[#EAE4D6]/35 p-4 lg:flex-row lg:items-center lg:justify-between"
                >
                  <div className="space-y-1">
                    <div className="flex flex-wrap items-center gap-2">
                      <span className="rounded-lg bg-[#2A261E] px-2.5 py-1 text-xs font-extrabold text-[#FDE896]">
                        {booking.booking_code}
                      </span>
                      {renderBookingStatusBadge(booking.status)}
                    </div>
                    <div className="text-sm font-extrabold text-[#2A261E]">
                      {booking.customer_name ?? 'Jamaah'} •{' '}
                      {booking.package_name ?? booking.package?.name ?? 'Paket Umroh'} (
                      {booking.pax_count} Pax)
                    </div>
                    <div className="flex flex-wrap gap-x-4 gap-y-1 text-xs text-[#6F685A]">
                      <span>Total: {formatIDR(booking.total_price)}</span>
                      <span>Tabungan: {formatIDR(booking.savings_deducted)}</span>
                      <span>Ujroh: {formatIDR(booking.ujroh_deducted)}</span>
                      <span>
                        Sisa:{' '}
                        <strong className="text-[#2A261E]">
                          {formatIDR(booking.remaining_amount)}
                        </strong>
                      </span>
                    </div>
                  </div>

                  <div className="flex flex-wrap items-center gap-2">
                    <select
                      aria-label={`Status booking ${booking.booking_code}`}
                      value={statusDrafts[booking.id] ?? booking.status}
                      onChange={(e) =>
                        setStatusDrafts((prev) => ({
                          ...prev,
                          [booking.id]: e.target.value,
                        }))
                      }
                      className="rounded-xl border border-[#E4DEC9] bg-white px-3 py-2 text-xs font-semibold text-[#2A261E] focus:border-[#D9A404] focus:outline-none"
                    >
                      {BOOKING_STATUS_OPTIONS.map((opt) => (
                        <option key={opt.value} value={opt.value}>
                          {opt.label}
                        </option>
                      ))}
                    </select>
                    <button
                      type="button"
                      disabled={updatingBookingId === booking.id}
                      onClick={() => handleUpdateBookingStatus(booking.id)}
                      className="rounded-xl bg-[#2A261E] px-4 py-2 text-xs font-bold text-[#FDE896] hover:bg-[#3B362C] disabled:opacity-50"
                    >
                      {updatingBookingId === booking.id ? 'Menyimpan...' : 'Simpan Status'}
                    </button>
                  </div>
                </div>
              ))}
            </div>
          )}
        </section>
      )}

      {/* MODAL BOOKING PAKET UMROH */}
      {bookingPkg && (
        <div
          className="fixed inset-0 z-50 flex items-center justify-center bg-[#2A261E]/50 p-4 backdrop-blur-xs"
          role="dialog"
          aria-modal="true"
          aria-labelledby="booking-modal-title"
        >
          <div className="w-full max-w-lg rounded-[24px] border border-[#E4DEC9] bg-[#FBF9F4] p-6 shadow-2xl">
            <div className="flex items-start justify-between gap-3 border-b border-[#E4DEC9] pb-4">
              <div>
                <PastelBadge tone={getCategoryTone(bookingPkg.category)}>
                  {bookingPkg.category}
                </PastelBadge>
                <h2
                  id="booking-modal-title"
                  className="mt-2 text-lg font-extrabold text-[#2A261E]"
                >
                  Booking Paket: {bookingPkg.name}
                </h2>
                <p className="text-xs text-[#6F685A]">
                  {formatIDR(bookingPkg.price)} / jamaah • Sisa {bookingPkg.available_seats} kursi
                </p>
              </div>
              <button
                type="button"
                aria-label="Tutup modal booking"
                onClick={closeBookingModal}
                className="rounded-full p-1.5 text-[#6F685A] hover:bg-[#EAE4D6]"
              >
                <X className="h-5 w-5" />
              </button>
            </div>

            <form onSubmit={handleSubmitBooking} className="mt-4 space-y-4">
              {isAdminOrFinance && (
                <div className="space-y-2.5 rounded-2xl border border-[#D9A404]/50 bg-[#FDF8E6] p-3.5">
                  <label
                    htmlFor="booking-target-user-select"
                    className="block text-xs font-bold text-[#2A261E]"
                  >
                    Username / Akun User Pemesan (Wajib untuk Admin)
                  </label>
                  {adminAgents.length > 0 && (
                    <select
                      id="booking-target-user-select"
                      value={selectedTargetUserId}
                      onChange={(e) => {
                        setSelectedTargetUserId(e.target.value);
                        if (e.target.value) setTargetUsername('');
                      }}
                      className="w-full rounded-xl border border-[#E4DEC9] bg-white px-3 py-2 text-xs font-semibold text-[#2A261E] focus:border-[#D9A404] focus:outline-none"
                    >
                      <option value="">-- Pilih User / Mitra --</option>
                      {adminAgents.map((ag) => (
                        <option key={ag.user_id} value={ag.user_id}>
                          {ag.name} — {ag.email} ({ag.referral_code})
                        </option>
                      ))}
                    </select>
                  )}
                  <input
                    id="booking-target-username"
                    type="text"
                    value={targetUsername}
                    onChange={(e) => {
                      setTargetUsername(e.target.value);
                      if (e.target.value.trim()) setSelectedTargetUserId('');
                    }}
                    placeholder="Ketik username / email / kode referral user..."
                    className="w-full rounded-xl border border-[#E4DEC9] bg-white px-3.5 py-2 text-xs font-medium text-[#2A261E] placeholder-[#6F685A] focus:border-[#D9A404] focus:outline-none"
                  />
                </div>
              )}

              <div>
                <label
                  htmlFor="booking-pax-count"
                  className="block text-xs font-bold text-[#2A261E]"
                >
                  Jumlah Jamaah (Pax)
                </label>
                <input
                  id="booking-pax-count"
                  type="text"
                  inputMode="numeric"
                  pattern="[0-9]*"
                  value={paxInput}
                  onChange={(e) => {
                    const digits = e.target.value.replace(/\D/g, '');
                    setPaxInput(digits);
                  }}
                  onBlur={() => {
                    const parsed = parseInt(paxInput, 10);
                    if (!paxInput || !Number.isFinite(parsed) || parsed < 1) {
                      setPaxInput('1');
                    } else {
                      setPaxInput(String(Math.min(parsed, maxBookingSeats)));
                    }
                  }}
                  required
                  className="mt-1.5 w-full rounded-xl border border-[#E4DEC9] bg-white px-3.5 py-2.5 text-sm font-bold text-[#2A261E] focus:border-[#D9A404] focus:outline-none"
                />
              </div>

              {/* Wallet & Savings Deductions */}
              <div className="space-y-2.5 rounded-2xl border border-[#E4DEC9] bg-[#EAE4D6]/40 p-3.5">
                <label className="flex cursor-pointer items-start gap-3">
                  <input
                    type="checkbox"
                    checked={useSavings}
                    onChange={(e) => setUseSavings(e.target.checked)}
                    className="mt-0.5 h-4 w-4 rounded border-[#E4DEC9] accent-[#2A261E]"
                  />
                  <div className="flex-1 text-xs">
                    <div className="flex items-center justify-between font-bold text-[#2A261E]">
                      <span className="inline-flex items-center gap-1.5">
                        <PiggyBank className="h-3.5 w-3.5 text-[#8A6100]" />
                        Gunakan Saldo Tabungan Umroh
                      </span>
                      <span className="text-[#0F6B46]">{formatIDR(effectiveSavingsBalance)}</span>
                    </div>
                    <p className="mt-0.5 text-[11px] text-[#6F685A]">
                      Saldo tabungan umroh {isAdminOrFinance ? 'user terpilih' : 'Anda'} akan memotong total tagihan paket.
                    </p>
                  </div>
                </label>

                <label className="flex cursor-pointer items-start gap-3 border-t border-[#E4DEC9] pt-2.5">
                  <input
                    type="checkbox"
                    checked={useUjroh}
                    onChange={(e) => setUseUjroh(e.target.checked)}
                    className="mt-0.5 h-4 w-4 rounded border-[#E4DEC9] accent-[#2A261E]"
                  />
                  <div className="flex-1 text-xs">
                    <div className="flex items-center justify-between font-bold text-[#2A261E]">
                      <span className="inline-flex items-center gap-1.5">
                        <Wallet className="h-3.5 w-3.5 text-[#0F6B46]" />
                        Potong Saldo Dompet Ujroh
                      </span>
                      <span className="text-[#0F6B46]">{formatIDR(effectiveWalletBalance)}</span>
                    </div>
                    <p className="mt-0.5 text-[11px] text-[#6F685A]">
                      Gunakan saldo komisi/ujroh aktif untuk mengurangi sisa tagihan.
                    </p>
                  </div>
                </label>
              </div>

              {/* Real-time Price Breakdown */}
              <div className="space-y-1.5 rounded-2xl border border-[#E4DEC9] bg-white p-3.5 text-xs">
                <div className="flex justify-between text-[#6F685A]">
                  <span>Total Harga ({paxCount} Pax)</span>
                  <span className="font-bold text-[#2A261E]">
                    {formatIDR(bookingSummary.totalPrice)}
                  </span>
                </div>
                <div className="flex justify-between text-[#0F6B46]">
                  <span>Estimasi Potongan Tabungan</span>
                  <span data-testid="booking-savings-deduction" className="font-bold">
                    - {formatIDR(bookingSummary.savingsDeduction)}
                  </span>
                </div>
                <div className="flex justify-between text-[#0F6B46]">
                  <span>Estimasi Potongan Dompet Ujroh</span>
                  <span data-testid="booking-ujroh-deduction" className="font-bold">
                    - {formatIDR(bookingSummary.ujrohDeduction)}
                  </span>
                </div>
                <div className="flex justify-between border-t border-[#E4DEC9] pt-2 text-sm font-extrabold text-[#2A261E]">
                  <span>Estimasi Sisa Tagihan</span>
                  <span data-testid="booking-remaining-bill">
                    {formatIDR(bookingSummary.remainingBill)}
                  </span>
                </div>
              </div>

              <div>
                <label
                  htmlFor="booking-notes"
                  className="block text-xs font-bold text-[#2A261E]"
                >
                  Catatan Jamaah (Opsional)
                </label>
                <textarea
                  id="booking-notes"
                  rows={2}
                  value={bookingNotes}
                  onChange={(e) => setBookingNotes(e.target.value)}
                  placeholder="Contoh: Request kamar bersebelahan dengan keluarga..."
                  className="mt-1.5 w-full rounded-xl border border-[#E4DEC9] bg-white px-3.5 py-2 text-xs font-medium text-[#2A261E] placeholder-[#6F685A] focus:border-[#D9A404] focus:outline-none"
                />
              </div>

              <div className="flex items-center justify-end gap-2 pt-2">
                <button
                  type="button"
                  onClick={closeBookingModal}
                  className="rounded-xl border border-[#E4DEC9] bg-[#EAE4D6] px-4 py-2.5 text-xs font-bold text-[#2A261E] hover:bg-[#DFD7C5]"
                >
                  Batal
                </button>
                <button
                  type="submit"
                  disabled={submittingBooking}
                  className="rounded-xl bg-[#2A261E] px-5 py-2.5 text-xs sm:text-sm font-bold text-[#FDE896] hover:bg-[#3B362C] disabled:opacity-50"
                >
                  {submittingBooking ? 'Memproses...' : 'Konfirmasi Booking'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}

      {/* MODAL TAMBAH / EDIT PAKET UMROH (SUPER ADMIN) */}
      {packageModalOpen && isSuperAdmin && (
        <div
          className="fixed inset-0 z-50 flex items-center justify-center bg-[#2A261E]/50 p-4 backdrop-blur-xs"
          role="dialog"
          aria-modal="true"
          aria-labelledby="admin-package-modal-title"
        >
          <div className="max-h-[90vh] w-full max-w-xl overflow-y-auto rounded-[24px] border border-[#E4DEC9] bg-[#FBF9F4] p-6 shadow-2xl">
            <div className="flex items-center justify-between border-b border-[#E4DEC9] pb-4">
              <h2
                id="admin-package-modal-title"
                className="text-lg font-extrabold text-[#2A261E]"
              >
                {editingPackage ? 'Edit Paket Umroh' : 'Tambah Paket Umroh Baru'}
              </h2>
              <button
                type="button"
                aria-label="Tutup modal paket"
                onClick={() => setPackageModalOpen(false)}
                className="rounded-full p-1.5 text-[#6F685A] hover:bg-[#EAE4D6]"
              >
                <X className="h-5 w-5" />
              </button>
            </div>

            <form onSubmit={handleSavePackage} className="mt-4 space-y-3.5 text-xs">
              <div>
                <label className="block font-bold text-[#2A261E]">Nama Paket</label>
                <input
                  type="text"
                  required
                  value={packageForm.name}
                  onChange={(e) => setPackageForm((p) => ({ ...p, name: e.target.value }))}
                  placeholder="Umroh Syawal Berkah 9 Hari"
                  className="mt-1 w-full rounded-xl border border-[#E4DEC9] bg-white px-3 py-2 text-sm text-[#2A261E]"
                />
              </div>

              <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                <div>
                  <label className="block font-bold text-[#2A261E]">Kategori</label>
                  <select
                    value={packageForm.category}
                    onChange={(e) =>
                      setPackageForm((p) => ({ ...p, category: e.target.value }))
                    }
                    className="mt-1 w-full rounded-xl border border-[#E4DEC9] bg-white px-3 py-2 text-sm text-[#2A261E]"
                  >
                    <option value="REGULER">REGULER</option>
                    <option value="VIP">VIP</option>
                    <option value="KEAGENAN">KEAGENAN</option>
                  </select>
                </div>
                <div>
                  <label className="block font-bold text-[#2A261E]">Durasi (Hari)</label>
                  <input
                    type="number"
                    min={1}
                    required
                    value={packageForm.duration_days}
                    onChange={(e) =>
                      setPackageForm((p) => ({
                        ...p,
                        duration_days: parseInt(e.target.value || '9', 10),
                      }))
                    }
                    className="mt-1 w-full rounded-xl border border-[#E4DEC9] bg-white px-3 py-2 text-sm text-[#2A261E]"
                  />
                </div>
              </div>

              <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                <div>
                  <label className="block font-bold text-[#2A261E]">Maskapai</label>
                  <input
                    type="text"
                    required
                    value={packageForm.airline}
                    onChange={(e) => setPackageForm((p) => ({ ...p, airline: e.target.value }))}
                    placeholder="Garuda Indonesia / Saudia"
                    className="mt-1 w-full rounded-xl border border-[#E4DEC9] bg-white px-3 py-2 text-sm text-[#2A261E]"
                  />
                </div>
                <div>
                  <label className="block font-bold text-[#2A261E]">
                    Tanggal Keberangkatan
                  </label>
                  <input
                    type="date"
                    required
                    value={packageForm.departure_date}
                    onChange={(e) =>
                      setPackageForm((p) => ({ ...p, departure_date: e.target.value }))
                    }
                    className="mt-1 w-full rounded-xl border border-[#E4DEC9] bg-white px-3 py-2 text-sm text-[#2A261E]"
                  />
                </div>
              </div>

              <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                <div>
                  <label className="block font-bold text-[#2A261E]">Hotel Makkah</label>
                  <input
                    type="text"
                    required
                    value={packageForm.hotel_makkah}
                    onChange={(e) =>
                      setPackageForm((p) => ({ ...p, hotel_makkah: e.target.value }))
                    }
                    className="mt-1 w-full rounded-xl border border-[#E4DEC9] bg-white px-3 py-2 text-sm text-[#2A261E]"
                  />
                </div>
                <div>
                  <label className="block font-bold text-[#2A261E]">Hotel Madinah</label>
                  <input
                    type="text"
                    required
                    value={packageForm.hotel_madinah}
                    onChange={(e) =>
                      setPackageForm((p) => ({ ...p, hotel_madinah: e.target.value }))
                    }
                    className="mt-1 w-full rounded-xl border border-[#E4DEC9] bg-white px-3 py-2 text-sm text-[#2A261E]"
                  />
                </div>
              </div>

              <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                <div>
                  <label className="block font-bold text-[#2A261E]">Kuota Kursi</label>
                  <input
                    type="number"
                    min={1}
                    required
                    value={packageForm.quota}
                    onChange={(e) =>
                      setPackageForm((p) => ({
                        ...p,
                        quota: parseInt(e.target.value || '1', 10),
                      }))
                    }
                    className="mt-1 w-full rounded-xl border border-[#E4DEC9] bg-white px-3 py-2 text-sm text-[#2A261E]"
                  />
                </div>
                <div>
                  <label className="block font-bold text-[#2A261E]">Harga per Jamaah (IDR)</label>
                  <input
                    type="number"
                    min={0}
                    required
                    value={packageForm.price}
                    onChange={(e) =>
                      setPackageForm((p) => ({
                        ...p,
                        price: parseInt(e.target.value || '0', 10),
                      }))
                    }
                    className="mt-1 w-full rounded-xl border border-[#E4DEC9] bg-white px-3 py-2 text-sm text-[#2A261E]"
                  />
                </div>
              </div>

              <div>
                <label className="block font-bold text-[#2A261E]">Deskripsi (Opsional)</label>
                <textarea
                  rows={2}
                  value={packageForm.description ?? ''}
                  onChange={(e) =>
                    setPackageForm((p) => ({ ...p, description: e.target.value }))
                  }
                  className="mt-1 w-full rounded-xl border border-[#E4DEC9] bg-white px-3 py-2 text-sm text-[#2A261E]"
                />
              </div>

              <div className="flex justify-end gap-2 pt-2">
                <button
                  type="button"
                  onClick={() => setPackageModalOpen(false)}
                  className="rounded-xl border border-[#E4DEC9] bg-[#EAE4D6] px-4 py-2 font-bold text-[#2A261E]"
                >
                  Batal
                </button>
                <button
                  type="submit"
                  disabled={savingPackage}
                  className="rounded-xl bg-[#2A261E] px-5 py-2 font-bold text-[#FDE896] disabled:opacity-50"
                >
                  {savingPackage ? 'Menyimpan...' : 'Simpan Paket'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}

      {/* MODAL INVOICE TRANSFER MANUAL */}
      {manualInvoiceBooking && manualInvoice && (
        <div
          className="fixed inset-0 z-50 flex items-center justify-center bg-black/45 p-4"
          role="dialog"
          aria-modal="true"
          aria-label="Invoice Transfer Manual Booking Umroh"
        >
          <div className="max-h-[90vh] w-full max-w-lg overflow-y-auto rounded-[24px] border border-[#E4DEC9] bg-[#FBF9F4] p-5 shadow-2xl">
            <div className="flex items-start justify-between gap-3 border-b border-[#E4DEC9] pb-3">
              <div>
                <PastelBadge tone="amber">Transfer Manual</PastelBadge>
                <h3 className="mt-1.5 text-lg font-extrabold text-[#2A261E]">
                  Invoice Pembayaran Manual
                </h3>
              </div>
              <button
                type="button"
                aria-label="Tutup modal invoice manual"
                onClick={closeManualInvoiceModal}
                className="rounded-xl p-1.5 text-[#6F685A] hover:bg-[#EAE4D6]"
              >
                <X className="h-4 w-4" />
              </button>
            </div>

            <div className="mt-4 space-y-4 text-xs">
              {/* Notification Banner */}
              {manualInvoice.already_exists ? (
                <div className="flex items-start gap-2.5 rounded-2xl border border-[#F5D08A] bg-[#FEF4D6] px-3.5 py-3 text-[#7A5212]">
                  <AlertCircle className="mt-0.5 h-4 w-4 shrink-0" />
                  <div>
                    <p className="font-extrabold">
                      Invoice sudah pernah dibuat / terbit ({manualInvoice.invoice_no})
                    </p>
                    <p className="mt-0.5 text-[11px] leading-relaxed">
                      Anda dapat langsung menggunakan invoice ini, atau masukkan nominal berbeda di bawah untuk menerbitkan invoice baru.
                    </p>
                  </div>
                </div>
              ) : (
                <div className="flex items-start gap-2.5 rounded-2xl border border-[#A7DFC3] bg-[#E3F7EC] px-3.5 py-3 text-[#0F6B46]">
                  <CheckCircle2 className="mt-0.5 h-4 w-4 shrink-0" />
                  <div>
                    <p className="font-extrabold">
                      Invoice baru berhasil diterbitkan ({manualInvoice.invoice_no})
                    </p>
                    <p className="mt-0.5 text-[11px] leading-relaxed">
                      Silakan transfer sesuai nominal ke rekening tujuan resmi di bawah, lalu unggah bukti transfer Anda.
                    </p>
                  </div>
                </div>
              )}

              {manualModalError && (
                <div className="flex items-center gap-2 rounded-xl border border-[#F2C6B8] bg-[#FCEAE4] px-3 py-2 text-[#9F3A22]">
                  <AlertCircle className="h-4 w-4 shrink-0" />
                  <span>{manualModalError}</span>
                </div>
              )}

              {/* Detail Paket & Invoice */}
              <div className="space-y-2.5 rounded-2xl border border-[#E4DEC9] bg-[#EAE4D6]/40 p-3.5">
                <div className="flex items-center justify-between gap-2 border-b border-[#E4DEC9] pb-2.5">
                  <div>
                    <div className="text-[11px] font-semibold text-[#6F685A]">Nomor Invoice</div>
                    <div className="font-mono text-sm font-extrabold text-[#2A261E]">
                      {manualInvoice.invoice_no}
                    </div>
                  </div>
                  <button
                    type="button"
                    onClick={handleCopyInvoiceNo}
                    className="inline-flex items-center gap-1 rounded-xl border border-[#E4DEC9] bg-[#FBF9F4] px-2.5 py-1.5 text-[11px] font-bold text-[#2A261E] hover:bg-[#EAE4D6]"
                  >
                    {copiedInvoiceNo ? (
                      <>
                        <Check className="h-3.5 w-3.5 text-[#0F6B46]" />
                        <span className="text-[#0F6B46]">Tersalin</span>
                      </>
                    ) : (
                      <>
                        <Copy className="h-3.5 w-3.5" />
                        <span>Salin</span>
                      </>
                    )}
                  </button>
                </div>

                <div className="grid grid-cols-2 gap-x-3 gap-y-2">
                  <div>
                    <div className="text-[11px] text-[#6F685A]">Kode Booking</div>
                    <div className="font-bold text-[#2A261E]">
                      {(manualInvoiceBooking as { booking_no?: string }).booking_no ||
                        manualInvoiceBooking.booking_code}
                    </div>
                  </div>
                  <div>
                    <div className="text-[11px] text-[#6F685A]">Kategori</div>
                    <div className="font-bold text-[#2A261E]">
                      {manualInvoiceBooking.package?.category ?? '-'}
                    </div>
                  </div>
                  <div className="col-span-2">
                    <div className="text-[11px] text-[#6F685A]">Nama Paket</div>
                    <div className="font-bold text-[#2A261E]">
                      {manualInvoiceBooking.package_name ??
                        manualInvoiceBooking.package?.name ??
                        'Paket Umroh'}
                    </div>
                  </div>
                  <div>
                    <div className="text-[11px] text-[#6F685A]">Jumlah Jamaah</div>
                    <div className="font-bold text-[#2A261E]">
                      {manualInvoiceBooking.pax_count} Pax
                    </div>
                  </div>
                  <div>
                    <div className="text-[11px] text-[#6F685A]">Total Harga</div>
                    <div className="font-bold text-[#2A261E]">
                      {formatIDR(manualInvoiceBooking.total_price)}
                    </div>
                  </div>
                  <div>
                    <div className="text-[11px] text-[#6F685A]">Potongan Tabungan / Ujroh</div>
                    <div className="font-bold text-[#0F6B46]">
                      {formatIDR(
                        (manualInvoiceBooking.savings_deducted ?? 0) +
                          (manualInvoiceBooking.ujroh_deducted ?? 0)
                      )}
                    </div>
                  </div>
                  <div>
                    <div className="text-[11px] text-[#6F685A]">Sisa Tagihan</div>
                    <div className="font-extrabold text-[#2A261E]">
                      {formatIDR(manualInvoiceBooking.remaining_amount)}
                    </div>
                  </div>
                </div>
              </div>

              {/* Rekening Tujuan Transfer Manual */}
              <div className="rounded-2xl border border-[#E4DEC9] bg-[#FDE896]/35 p-3.5">
                <div className="text-[11px] font-bold uppercase tracking-wider text-[#6F685A]">
                  Rekening Tujuan Transfer Manual
                </div>
                <div className="mt-1 flex items-center gap-2 text-sm font-extrabold text-[#2A261E]">
                  <Landmark className="h-4 w-4 shrink-0" />
                  <span>BSI 700-8899-100 a.n. PT Anidar Berkah Mandiri</span>
                </div>
              </div>

              {/* Input Nominal Transfer */}
              <div>
                <label
                  htmlFor="manual-transfer-amount"
                  className="block font-bold text-[#2A261E]"
                >
                  Nominal Transfer (Rp)
                </label>
                <input
                  id="manual-transfer-amount"
                  type="text"
                  inputMode="numeric"
                  value={manualAmountInput}
                  onChange={(e) => setManualAmountInput(e.target.value.replace(/\D/g, ''))}
                  placeholder="Masukkan nominal transfer"
                  className="mt-1 w-full rounded-xl border border-[#E4DEC9] bg-white px-3 py-2 text-sm font-bold text-[#2A261E]"
                />
                <p className="mt-1 text-[11px] text-[#6F685A]">
                  Nominal invoice aktif:{' '}
                  <strong className="text-[#2A261E]">{formatIDR(manualInvoice.amount)}</strong>
                </p>

                {canRegenerateManualInvoice && (
                  <button
                    type="button"
                    disabled={regeneratingManualInvoice}
                    onClick={handleRegenerateManualInvoice}
                    className="mt-2.5 inline-flex w-full items-center justify-center gap-1.5 rounded-xl border border-[#2A261E] bg-[#FDE896] px-3.5 py-2 text-xs font-extrabold text-[#2A261E] hover:bg-[#FCE074] disabled:opacity-50"
                  >
                    <RefreshCw
                      className={`h-3.5 w-3.5 ${regeneratingManualInvoice ? 'animate-spin' : ''}`}
                    />
                    <span>
                      {regeneratingManualInvoice
                        ? 'Menerbitkan Invoice Baru...'
                        : 'Buat Invoice Baru (Nominal Berbeda)'}
                    </span>
                  </button>
                )}
              </div>

              {/* Actions */}
              <div className="flex flex-col-reverse gap-2 border-t border-[#E4DEC9] pt-3 sm:flex-row sm:justify-end">
                <button
                  type="button"
                  onClick={closeManualInvoiceModal}
                  className="rounded-xl border border-[#E4DEC9] bg-[#EAE4D6] px-4 py-2 font-bold text-[#2A261E] hover:bg-[#DFD8C6]"
                >
                  Tutup
                </button>
                <button
                  type="button"
                  onClick={() => {
                    const invNo = manualInvoice.invoice_no;
                    closeManualInvoiceModal();
                    navigate(`/payment?invoice=${encodeURIComponent(invNo)}`);
                  }}
                  className="inline-flex items-center justify-center gap-1.5 rounded-xl bg-[#2A261E] px-4 py-2 font-bold text-[#FDE896] hover:bg-[#3B362C]"
                >
                  <Upload className="h-3.5 w-3.5" />
                  <span>Gunakan Invoice Ini &amp; Upload Bukti Transfer</span>
                </button>
              </div>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};
