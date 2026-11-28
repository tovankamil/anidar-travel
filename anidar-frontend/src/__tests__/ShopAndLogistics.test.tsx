import { describe, it, expect, beforeEach, vi } from 'vitest';
import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { ProtectedRoute } from '../components/ProtectedRoute';
import { ShopPage } from '../pages/shop/ShopPage';
import { LogisticsOrdersPage } from '../pages/admin/LogisticsOrdersPage';
import { useAuthStore } from '../store/authStore';
import { api } from '../lib/api';

vi.mock('../lib/api', async (importOriginal) => {
  const actual = await importOriginal<typeof import('../lib/api')>();
  return {
    ...actual,
    api: {
      get: vi.fn(),
      post: vi.fn(),
      patch: vi.fn(),
    },
  };
});

const mockedApi = vi.mocked(api, true);

const SAMPLE_PRODUCTS = [
  {
    id: 'prod-1',
    name: 'Kain Ihram Katun Premium',
    description: 'Bahan katun lembut menyerap keringat untuk ibadah Umroh.',
    category: 'ihram',
    price: 250000,
    stock: 10,
  },
  {
    id: 'prod-2',
    name: 'Koper Kabin Anidar 20 Inch',
    description: 'Koper hardcase tahan banting berlogo Anidar Travel.',
    category: 'koper',
    price: 650000,
    stock: 5,
  },
];

const SAMPLE_ORDERS = [
  {
    id: 'ord-1',
    order_no: 'ORD-ANIDAR-001',
    customer_name: 'Mitra Uji',
    shipping_address: 'Jl. Merdeka No. 10, Jakarta Barat',
    payment_method: 'wallet_ujroh',
    payment_status: 'paid',
    shipping_status: 'shipped',
    courier: 'JNE',
    tracking_number: 'JNE-123456789',
    total_amount: 500000,
    items: [
      {
        id: 'item-1',
        product_id: 'prod-1',
        product_name: 'Kain Ihram Katun Premium',
        quantity: 2,
        unit_price: 250000,
        subtotal: 500000,
      },
    ],
    created_at: '2026-11-25T08:00:00Z',
  },
];

describe('Toko Perlengkapan Ibadah (ShopPage) & Logistik Pengiriman (LogisticsOrdersPage)', () => {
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
        name: 'Mitra Uji',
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
        wallet_balance: 2000000,
        nik: '3271012345670001',
        bank_name: 'BSI',
        bank_account_number: '7001234567',
        bank_account_holder: 'MITRA UJI',
        status: 'active',
        created_at: '2026-01-01T00:00:00Z',
      },
    });
  });

  it('renders products, adds items to cart, calculates total, and submits checkout', async () => {
    mockedApi.get.mockImplementation(async (url: string) => {
      if (url === '/shop/products') {
        return { data: { success: true, data: SAMPLE_PRODUCTS } };
      }
      if (url === '/shop/orders/my') {
        return { data: { success: true, data: SAMPLE_ORDERS } };
      }
      return { data: { success: true, data: [] } };
    });

    mockedApi.post.mockResolvedValue({
      data: {
        success: true,
        data: {
          id: 'ord-new',
          order_no: 'ORD-ANIDAR-999',
          shipping_address: 'Jl. Kebon Jeruk No. 5, Jakarta',
          payment_method: 'wallet_ujroh',
          payment_status: 'paid',
          shipping_status: 'processing',
          total_amount: 1150000,
          items: [],
          created_at: '2026-11-25T10:00:00Z',
        },
      },
    });

    render(
      <MemoryRouter>
        <ShopPage />
      </MemoryRouter>
    );

    expect(await screen.findByText('Kain Ihram Katun Premium')).toBeInTheDocument();
    expect(screen.getByText('Koper Kabin Anidar 20 Inch')).toBeInTheDocument();

    const addButtons = screen.getAllByRole('button', {
      name: /\+ Tambah ke Keranjang/i,
    });
    // Add 1st product twice (2 * 250.000 = 500.000) and 2nd product once (650.000) => 1.150.000
    fireEvent.click(addButtons[0]);
    fireEvent.click(addButtons[1]);

    const plusBtn = screen.getByRole('button', {
      name: /Tambah Kain Ihram Katun Premium/i,
    });
    fireEvent.click(plusBtn);

    const totalEl = screen.getByTestId('cart-total-amount');
    expect(totalEl.textContent).toMatch(/1\.150\.000/);

    const addressInput = screen.getByLabelText(/Alamat Pengiriman Lengkap/i);
    fireEvent.change(addressInput, {
      target: { value: 'Jl. Kebon Jeruk No. 5, Jakarta' },
    });

    const checkoutBtn = screen.getByRole('button', { name: /Checkout Sekarang/i });
    fireEvent.click(checkoutBtn);

    await waitFor(() => {
      expect(mockedApi.post).toHaveBeenCalledWith('/shop/orders', {
        items: [
          { product_id: 'prod-1', quantity: 2 },
          { product_id: 'prod-2', quantity: 1 },
        ],
        shipping_address: 'Jl. Kebon Jeruk No. 5, Jakarta',
        payment_method: 'wallet_ujroh',
      });
    });

    expect(await screen.findByTestId('shop-success-banner')).toHaveTextContent(
      'ORD-ANIDAR-999'
    );

    // Switch to Pesanan Saya tab and verify order + tracking info
    const myOrdersTab = screen.getByRole('button', { name: /Pesanan Saya/i });
    fireEvent.click(myOrdersTab);

    expect(await screen.findByText('ORD-ANIDAR-001')).toBeInTheDocument();
    expect(screen.getByText('JNE')).toBeInTheDocument();
    expect(screen.getByText('JNE-123456789')).toBeInTheDocument();
  });

  it('blocks agent role from accessing /admin/logistics via ProtectedRoute', () => {
    render(
      <MemoryRouter initialEntries={['/admin/logistics']}>
        <Routes>
          <Route element={<ProtectedRoute allowedRoles={['logistics', 'super_admin']} />}>
            <Route path="/admin/logistics" element={<LogisticsOrdersPage />} />
          </Route>
        </Routes>
      </MemoryRouter>
    );

    expect(
      screen.queryByText('Logistik Pengiriman Perlengkapan')
    ).not.toBeInTheDocument();
    expect(screen.getByText(/Akses Dibatasi \(RBAC Guard\)/i)).toBeInTheDocument();
  });

  it('allows logistics role to view orders and update shipping status, courier, and tracking number', async () => {
    useAuthStore.setState({
      user: {
        id: 'u-log',
        name: 'Staf Logistik',
        email: 'logistics@anidar.id',
        phone: '081122334455',
        role: 'logistics',
        is_active: true,
        created_at: '2026-01-01T00:00:00Z',
      },
      agent: null,
    });

    mockedApi.get.mockResolvedValue({
      data: {
        success: true,
        data: [
          {
            ...SAMPLE_ORDERS[0],
            shipping_status: 'processing',
            courier: null,
            tracking_number: null,
          },
        ],
      },
    });

    mockedApi.patch.mockResolvedValue({
      data: {
        success: true,
        data: {
          ...SAMPLE_ORDERS[0],
          shipping_status: 'shipped',
          courier: 'J&T',
          tracking_number: 'JT-99887766',
        },
      },
    });

    render(
      <MemoryRouter initialEntries={['/admin/logistics']}>
        <Routes>
          <Route element={<ProtectedRoute allowedRoles={['logistics', 'super_admin']} />}>
            <Route path="/admin/logistics" element={<LogisticsOrdersPage />} />
          </Route>
        </Routes>
      </MemoryRouter>
    );

    expect(await screen.findByText('ORD-ANIDAR-001')).toBeInTheDocument();

    const updateBtn = screen.getByRole('button', { name: /Update Pengiriman/i });
    fireEvent.click(updateBtn);

    const statusSelect = screen.getByLabelText(/Status Pengiriman/i);
    fireEvent.change(statusSelect, { target: { value: 'shipped' } });

    const courierInput = screen.getByLabelText(/Nama Kurir/i);
    fireEvent.change(courierInput, { target: { value: 'J&T' } });

    const resiInput = screen.getByLabelText(/Nomor Resi/i);
    fireEvent.change(resiInput, { target: { value: 'JT-99887766' } });

    const saveBtn = screen.getByRole('button', { name: /Simpan Pengiriman/i });
    fireEvent.click(saveBtn);

    await waitFor(() => {
      expect(mockedApi.patch).toHaveBeenCalledWith(
        '/admin/shop/orders/ord-1/shipping',
        {
          shipping_status: 'shipped',
          courier: 'J&T',
          tracking_number: 'JT-99887766',
        }
      );
    });

    expect(await screen.findByTestId('logistics-success-banner')).toHaveTextContent(
      'ORD-ANIDAR-001'
    );
    expect(screen.getByText('JT-99887766')).toBeInTheDocument();
  });

  it('allows super_admin role to access /admin/logistics', async () => {
    useAuthStore.setState({
      user: {
        id: 'u-admin',
        name: 'Super Admin',
        email: 'admin@anidar.id',
        phone: '081100000000',
        role: 'super_admin',
        is_active: true,
        created_at: '2026-01-01T00:00:00Z',
      },
      agent: null,
    });

    mockedApi.get.mockResolvedValue({
      data: { success: true, data: SAMPLE_ORDERS },
    });

    render(
      <MemoryRouter initialEntries={['/admin/logistics']}>
        <Routes>
          <Route element={<ProtectedRoute allowedRoles={['logistics', 'super_admin']} />}>
            <Route path="/admin/logistics" element={<LogisticsOrdersPage />} />
          </Route>
        </Routes>
      </MemoryRouter>
    );

    expect(
      await screen.findByText('Logistik Pengiriman Perlengkapan')
    ).toBeInTheDocument();
    expect(await screen.findByText('ORD-ANIDAR-001')).toBeInTheDocument();
  });
});
