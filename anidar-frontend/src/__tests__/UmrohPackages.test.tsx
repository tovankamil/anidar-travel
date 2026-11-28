import { describe, it, expect, beforeEach, vi } from 'vitest';
import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import { UmrohPackagesPage } from '../pages/packages/UmrohPackagesPage';
import { useAuthStore } from '../store/authStore';
import { api } from '../lib/api';

vi.mock('../lib/api', async (importOriginal) => {
  const actual = await importOriginal<typeof import('../lib/api')>();
  return {
    ...actual,
    api: {
      get: vi.fn(),
      post: vi.fn(),
      put: vi.fn(),
      patch: vi.fn(),
    },
  };
});

const mockedApi = vi.mocked(api, true);

const SAMPLE_PACKAGES = [
  {
    id: 'pkg-1',
    name: 'Umroh Reguler Berkah 9 Hari',
    description: 'Paket umroh nyaman hotel dekat Masjidil Haram.',
    category: 'REGULER',
    duration_days: 9,
    airline: 'Garuda Indonesia',
    hotel_makkah: 'Swissotel Makkah',
    hotel_madinah: 'Pullman Zamzam Madinah',
    departure_date: '2026-12-15T00:00:00Z',
    quota: 45,
    available_seats: 12,
    price: 28000000,
    is_active: true,
  },
  {
    id: 'pkg-2',
    name: 'Umroh VIP Eksekutif 12 Hari',
    description: 'Fasilitas bintang 5 langsung Madinah.',
    category: 'VIP',
    duration_days: 12,
    airline: 'Saudia',
    hotel_makkah: 'Fairmont Makkah',
    hotel_madinah: 'Oberoi Madinah',
    departure_date: '2026-12-20T00:00:00Z',
    quota: 20,
    available_seats: 5,
    price: 45000000,
    is_active: true,
  },
  {
    id: 'pkg-3',
    name: 'Umroh Syiar Keagenan 9 Hari',
    description: 'Paket khusus pembinaan mitra syiar.',
    category: 'KEAGENAN',
    duration_days: 9,
    airline: 'Garuda Indonesia',
    hotel_makkah: 'Anjum Hotel Makkah',
    hotel_madinah: 'Dallah Taibah Madinah',
    departure_date: '2027-01-10T00:00:00Z',
    quota: 40,
    available_seats: 18,
    price: 26000000,
    is_active: true,
  },
];

const SAMPLE_MY_BOOKINGS = [
  {
    id: 'bkg-1',
    booking_code: 'BKG-20261125-001',
    package_id: 'pkg-1',
    package_name: 'Umroh Reguler Berkah 9 Hari',
    pax_count: 2,
    total_price: 56000000,
    savings_deducted: 5000000,
    ujroh_deducted: 2000000,
    remaining_amount: 49000000,
    status: 'dp_paid',
    created_at: '2026-11-25T09:00:00Z',
  },
];

describe('Halaman Paket Umroh & Booking Jamaah (UmrohPackagesPage)', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    useAuthStore.setState({
      isAuthenticated: true,
      isLoading: false,
      error: null,
      accessToken: 'test-token',
      refreshToken: 'test-refresh',
      user: {
        id: 'u-agent',
        name: 'Mitra Anidar',
        email: 'mitra@anidar.id',
        phone: '081234567890',
        role: 'agent',
        is_active: true,
        created_at: '2026-01-01T00:00:00Z',
      },
      agent: {
        id: 'a-1',
        referral_code: 'ANIDAR-001',
        rank_code: 'PB',
        has_completed_umrah: true,
        wallet_balance: 3000000,
        savings_balance: 5000000,
        nik: '3271012345670001',
        bank_name: 'BSI',
        bank_account_number: '7001234567',
        bank_account_holder: 'MITRA ANIDAR',
        status: 'active',
        created_at: '2026-01-01T00:00:00Z',
      },
    });

    mockedApi.get.mockImplementation(async (url: string) => {
      if (url === '/packages') {
        return { data: { success: true, data: SAMPLE_PACKAGES } };
      }
      if (url === '/packages/bookings/my') {
        return { data: { success: true, data: SAMPLE_MY_BOOKINGS } };
      }
      return { data: { success: true, data: [] } };
    });
  });

  it('renders daftar paket umroh and filters by category and search query', async () => {
    render(
      <MemoryRouter>
        <UmrohPackagesPage />
      </MemoryRouter>
    );

    expect(await screen.findByText('Umroh Reguler Berkah 9 Hari')).toBeInTheDocument();
    expect(screen.getByText('Umroh VIP Eksekutif 12 Hari')).toBeInTheDocument();
    expect(screen.getByText('Umroh Syiar Keagenan 9 Hari')).toBeInTheDocument();
    expect(screen.getByText('12 / 45 Kursi')).toBeInTheDocument();
    expect(screen.getByText('Saudia')).toBeInTheDocument();

    // Filter by VIP
    fireEvent.click(screen.getByRole('button', { name: 'VIP' }));
    expect(screen.getByText('Umroh VIP Eksekutif 12 Hari')).toBeInTheDocument();
    expect(screen.queryByText('Umroh Reguler Berkah 9 Hari')).not.toBeInTheDocument();

    // Back to Semua & search
    fireEvent.click(screen.getByRole('button', { name: 'Semua' }));
    const searchInput = screen.getByLabelText('Cari nama paket umroh');
    fireEvent.change(searchInput, { target: { value: 'Keagenan' } });
    expect(screen.getByText('Umroh Syiar Keagenan 9 Hari')).toBeInTheDocument();
    expect(screen.queryByText('Umroh VIP Eksekutif 12 Hari')).not.toBeInTheDocument();
  });

  it('opens booking modal, toggles dompet ujroh deduction, calculates remaining bill, and submits POST /packages/book', async () => {
    mockedApi.post.mockResolvedValue({
      data: {
        success: true,
        data: {
          id: 'bkg-new',
          booking_code: 'BKG-20261125-999',
          package_id: 'pkg-1',
          pax_count: 2,
          total_price: 56000000,
          savings_deducted: 0,
          ujroh_deducted: 3000000,
          remaining_amount: 53000000,
          status: 'pending_dp',
          created_at: '2026-11-25T14:00:00Z',
        },
      },
    });

    render(
      <MemoryRouter>
        <UmrohPackagesPage />
      </MemoryRouter>
    );

    expect(await screen.findByText('Umroh Reguler Berkah 9 Hari')).toBeInTheDocument();

    const bookButtons = screen.getAllByRole('button', { name: /Booking Paket/i });
    fireEvent.click(bookButtons[0]);

    expect(screen.getByText(/Booking Paket: Umroh Reguler Berkah 9 Hari/i)).toBeInTheDocument();

    // Set pax_count = 2 (2 * 28.000.000 = 56.000.000)
    const paxInput = screen.getByLabelText(/Jumlah Jamaah \(Pax\)/i);
    fireEvent.change(paxInput, { target: { value: '2' } });

    // Toggle "Potong Saldo Dompet Ujroh" (wallet_balance = 3.000.000 => sisa 53.000.000)
    const ujrohCheckbox = screen.getByRole('checkbox', {
      name: /Potong Saldo Dompet Ujroh/i,
    });
    fireEvent.click(ujrohCheckbox);

    expect(screen.getByTestId('booking-ujroh-deduction').textContent).toMatch(/3\.000\.000/);
    expect(screen.getByTestId('booking-remaining-bill').textContent).toMatch(/53\.000\.000/);

    const notesInput = screen.getByLabelText(/Catatan Jamaah/i);
    fireEvent.change(notesInput, { target: { value: 'Kamar bersebelahan' } });

    fireEvent.click(screen.getByRole('button', { name: /Konfirmasi Booking/i }));

    await waitFor(() => {
      expect(mockedApi.post).toHaveBeenCalledWith('/packages/book', {
        package_id: 'pkg-1',
        pax_count: 2,
        use_savings: false,
        use_ujroh: true,
        notes: 'Kamar bersebelahan',
      });
    });

    expect(await screen.findByText(/BKG-20261125-999/)).toBeInTheDocument();
  });

  it('displays Booking Saya tab with booking code and status', async () => {
    render(
      <MemoryRouter>
        <UmrohPackagesPage />
      </MemoryRouter>
    );

    expect(await screen.findByText('Umroh Reguler Berkah 9 Hari')).toBeInTheDocument();
    fireEvent.click(screen.getByRole('button', { name: /Booking Saya/i }));

    expect(await screen.findByText('BKG-20261125-001')).toBeInTheDocument();
    expect(screen.getByText(/DP Lunas \(dp_paid\)/i)).toBeInTheDocument();
  });

  it('shows admin controls for super_admin', async () => {
    useAuthStore.setState({
      user: {
        id: 'u-admin',
        name: 'Super Admin',
        email: 'admin@anidar.id',
        phone: '0811111111',
        role: 'super_admin',
        is_active: true,
        created_at: '2026-01-01T00:00:00Z',
      },
      agent: null,
    });

    render(
      <MemoryRouter>
        <UmrohPackagesPage />
      </MemoryRouter>
    );

    expect(await screen.findByText('Umroh Reguler Berkah 9 Hari')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: /\+ Tambah Paket Umroh/i })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: /Kelola Booking Jamaah/i })).toBeInTheDocument();
  });
});
