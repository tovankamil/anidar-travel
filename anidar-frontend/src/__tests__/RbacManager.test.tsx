import { describe, it, expect, beforeEach, vi } from 'vitest';
import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { VeylixLayout } from '../layouts/VeylixLayout';
import { AdminITPage } from '../pages/admin/AdminITPage';
import { ProtectedRoute } from '../components/ProtectedRoute';
import { useAuthStore } from '../store/authStore';
import { useLangStore } from '../store/langStore';
import { api } from '../lib/api';
import type { RBACMatrixResponse, UserRole } from '../types/api';

vi.mock('../lib/api', async (importOriginal) => {
  const actual = await importOriginal<typeof import('../lib/api')>();
  return {
    ...actual,
    api: {
      get: vi.fn(),
      post: vi.fn(),
      put: vi.fn(),
      delete: vi.fn(),
    },
  };
});

const mockedApi = vi.mocked(api, true);

const MITRA_MENU_LABELS = [
  'Paket Umroh',
  'Pembayaran DP',
  'Pencairan & Tabungan',
  "Voice Doa Ka'bah",
  'Toko Ibadah',
];

const mockRbacMatrix: RBACMatrixResponse = {
  roles: [
    { key: 'agent', label: 'Mitra Syariah', label_en: 'Syariah Partner' },
    { key: 'admin_it', label: 'Admin IT', label_en: 'IT Admin' },
    { key: 'super_admin', label: 'Super Admin', label_en: 'Super Admin' },
    { key: 'logistics', label: 'Logistik', label_en: 'Logistics' },
    { key: 'finance', label: 'Finance', label_en: 'Finance' },
  ],
  menus: [
    { key: 'dashboard', label: 'Ringkasan', label_en: 'Overview', group: 'general' },
    { key: 'packages', label: 'Paket Umroh', label_en: 'Umrah Packages', group: 'mitra' },
    { key: 'payment', label: 'Pembayaran DP', label_en: 'DP Payment', group: 'mitra' },
    { key: 'disbursement', label: 'Pencairan & Tabungan', label_en: 'Disbursement & Savings', group: 'mitra' },
    { key: 'voice_doa', label: "Voice Doa Ka'bah", label_en: "Ka'bah Voice Dua", group: 'mitra' },
    { key: 'shop', label: 'Toko Ibadah', label_en: 'Worship Shop', group: 'mitra' },
    { key: 'admin_finance', label: 'Approval Finance', label_en: 'Finance Approval', group: 'admin' },
    { key: 'admin_logistics', label: 'Logistik Pengiriman', label_en: 'Shipping Logistics', group: 'admin' },
    { key: 'admin_genealogy', label: "Genealogi & Ka'bah", label_en: "Genealogy & Ka'bah", group: 'admin' },
    { key: 'admin_fraud', label: 'Fraud Control', label_en: 'Fraud Control', group: 'admin' },
    { key: 'admin_notifications', label: 'Log Notifikasi', label_en: 'Notification Logs', group: 'admin' },
    { key: 'passport_ocr', label: 'AI OCR Paspor', label_en: 'AI Passport OCR', group: 'general' },
    { key: 'admin_it', label: 'IT, WAF & Database', label_en: 'IT, WAF & Database', group: 'admin' },
    { key: 'profile', label: 'Profil & Keamanan', label_en: 'Profile & Security', group: 'general' },
  ],
  permissions: {
    agent: {
      dashboard: true,
      packages: true,
      payment: true,
      disbursement: true,
      voice_doa: true,
      shop: true,
      profile: true,
    },
    admin_it: {
      dashboard: true,
      admin_it: true,
      profile: true,
    },
    super_admin: {
      dashboard: true,
      admin_finance: true,
      admin_logistics: true,
      admin_genealogy: true,
      admin_fraud: true,
      admin_notifications: true,
      admin_it: true,
      profile: true,
    },
    logistics: {
      dashboard: true,
      admin_logistics: true,
      profile: true,
    },
    finance: {
      dashboard: true,
      admin_finance: true,
      admin_notifications: true,
      profile: true,
    },
  },
};

function setAuthUser(role: UserRole, allowedMenus: string[] | null = null) {
  useAuthStore.setState({
    isAuthenticated: true,
    isLoading: false,
    error: null,
    accessToken: 'test-token',
    refreshToken: 'test-refresh',
    allowedMenus,
    user: {
      id: `u-${role}`,
      name: `User ${role}`,
      email: `${role}@anidar.id`,
      phone: '081234567890',
      role,
      is_active: true,
      created_at: '2026-01-01T00:00:00Z',
    },
    agent: null,
  });
}

describe('Dynamic RBAC Menu Management', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    localStorage.clear();
    useLangStore.setState({ locale: 'id' });
  });

  describe('VeylixLayout role-based default sidebar filtering', () => {
    it.each<UserRole>(['super_admin', 'admin_it', 'finance', 'logistics'])(
      'hides the 5 Mitra menus for %s by default',
      (role) => {
        setAuthUser(role, null);

        render(
          <MemoryRouter initialEntries={['/dashboard']}>
            <Routes>
              <Route element={<VeylixLayout />}>
                <Route path="/dashboard" element={<div>Dashboard Content</div>} />
              </Route>
            </Routes>
          </MemoryRouter>
        );

        for (const label of MITRA_MENU_LABELS) {
          expect(screen.queryByText(label)).not.toBeInTheDocument();
        }
        expect(screen.getByText('Ringkasan')).toBeInTheDocument();
      }
    );

    it('shows the 5 Mitra menus for agent (Mitra) by default', () => {
      setAuthUser('agent', null);

      render(
        <MemoryRouter initialEntries={['/dashboard']}>
          <Routes>
            <Route element={<VeylixLayout />}>
              <Route path="/dashboard" element={<div>Dashboard Content</div>} />
            </Route>
          </Routes>
        </MemoryRouter>
      );

      for (const label of MITRA_MENU_LABELS) {
        expect(screen.getByText(label)).toBeInTheDocument();
      }
    });

    it('dynamically filters sidebar items when allowedMenus is loaded', () => {
      setAuthUser('finance', ['dashboard', 'packages', 'admin_finance']);

      render(
        <MemoryRouter initialEntries={['/dashboard']}>
          <Routes>
            <Route element={<VeylixLayout />}>
              <Route path="/dashboard" element={<div>Dashboard Content</div>} />
            </Route>
          </Routes>
        </MemoryRouter>
      );

      expect(screen.getByText('Ringkasan')).toBeInTheDocument();
      expect(screen.getByText('Paket Umroh')).toBeInTheDocument();
      expect(screen.getByText('Approval Finance')).toBeInTheDocument();
      expect(screen.queryByText('Toko Ibadah')).not.toBeInTheDocument();
      expect(screen.queryByText('Log Notifikasi')).not.toBeInTheDocument();
    });
  });

  describe('AdminITPage RBAC & Akses Menu tab', () => {
    beforeEach(() => {
      mockedApi.get.mockImplementation(async (url: string) => {
        if (url === '/admin/it/telemetry') {
          return {
            data: {
              success: true,
              data: {
                cpu_percent: 12,
                total_requests: 100,
                ddos_alert: false,
                traffic_history: [],
                top_ips: [],
              },
            },
          };
        }
        if (url === '/admin/it/waf/events' || url === '/admin/it/waf/blocked-ips') {
          return { data: { success: true, data: [] } };
        }
        if (url === '/admin/it/rbac') {
          return { data: { success: true, data: mockRbacMatrix } };
        }
        if (url === '/rbac/my-menus') {
          return {
            data: {
              success: true,
              data: { role: 'admin_it', allowed_menus: ['dashboard', 'admin_it', 'profile'] },
            },
          };
        }
        return { data: { success: true, data: {} } };
      });
      mockedApi.put.mockResolvedValue({ data: { success: true, data: {} } });
    });

    it('hides RBAC & Akses Menu tab for super_admin', async () => {
      setAuthUser('super_admin', null);

      render(
        <MemoryRouter>
          <AdminITPage />
        </MemoryRouter>
      );

      await waitFor(() => {
        expect(screen.getByText('Telemetri, WAF & DDoS')).toBeInTheDocument();
      });
      expect(screen.queryByText('RBAC & Akses Menu')).not.toBeInTheDocument();
    });

    it('shows RBAC & Akses Menu tab for admin_it, loads matrix, toggles permission, and saves', async () => {
      setAuthUser('admin_it', ['dashboard', 'admin_it', 'profile']);

      render(
        <MemoryRouter>
          <AdminITPage />
        </MemoryRouter>
      );

      const rbacTabBtn = screen.getByRole('button', { name: /RBAC & Akses Menu/i });
      expect(rbacTabBtn).toBeInTheDocument();

      fireEvent.click(rbacTabBtn);

      await waitFor(() => {
        expect(mockedApi.get).toHaveBeenCalledWith('/admin/it/rbac');
      });

      // Verify admin_it -> admin_it lock
      const selfLockCheckbox = screen.getByTestId('rbac-toggle-admin_it-admin_it') as HTMLInputElement;
      expect(selfLockCheckbox.checked).toBe(true);
      expect(selfLockCheckbox).toBeDisabled();

      // Toggle finance -> packages from false to true
      const financePackagesToggle = screen.getByTestId('rbac-toggle-finance-packages') as HTMLInputElement;
      expect(financePackagesToggle.checked).toBe(false);
      fireEvent.click(financePackagesToggle);
      expect(financePackagesToggle.checked).toBe(true);

      // Save changes
      const saveBtn = screen.getByRole('button', { name: /Simpan Perubahan RBAC/i });
      fireEvent.click(saveBtn);

      await waitFor(() => {
        expect(mockedApi.put).toHaveBeenCalledWith(
          '/admin/it/rbac',
          expect.objectContaining({
            permissions: expect.objectContaining({
              finance: expect.objectContaining({ packages: true }),
              admin_it: expect.objectContaining({ admin_it: true }),
            }),
          })
        );
      });

      await waitFor(() => {
        expect(mockedApi.get).toHaveBeenCalledWith('/rbac/my-menus');
      });
    });
  });

  describe('ProtectedRoute dynamic menuKey & allowedMenus enforcement', () => {
    it('blocks super_admin from Mitra route when allowedMenus is null', () => {
      setAuthUser('super_admin', null);

      render(
        <MemoryRouter initialEntries={['/packages']}>
          <Routes>
            <Route element={<ProtectedRoute allowedRoles={['agent', 'jamaah']} menuKey="packages" />}>
              <Route path="/packages" element={<div>Halaman Paket Umroh</div>} />
            </Route>
          </Routes>
        </MemoryRouter>
      );

      expect(screen.queryByText('Halaman Paket Umroh')).not.toBeInTheDocument();
      expect(screen.getByText(/Akses Dibatasi \(RBAC Guard\)/i)).toBeInTheDocument();
    });

    it('allows finance to access packages when allowedMenus dynamically grants packages', () => {
      setAuthUser('finance', ['dashboard', 'packages']);

      render(
        <MemoryRouter initialEntries={['/packages']}>
          <Routes>
            <Route element={<ProtectedRoute allowedRoles={['agent', 'jamaah']} menuKey="packages" />}>
              <Route path="/packages" element={<div>Halaman Paket Umroh</div>} />
            </Route>
          </Routes>
        </MemoryRouter>
      );

      expect(screen.getByText('Halaman Paket Umroh')).toBeInTheDocument();
    });

    it('blocks agent from packages when allowedMenus revokes packages', () => {
      setAuthUser('agent', ['dashboard', 'profile']);

      render(
        <MemoryRouter initialEntries={['/packages']}>
          <Routes>
            <Route element={<ProtectedRoute allowedRoles={['agent', 'jamaah']} menuKey="packages" />}>
              <Route path="/packages" element={<div>Halaman Paket Umroh</div>} />
            </Route>
          </Routes>
        </MemoryRouter>
      );

      expect(screen.queryByText('Halaman Paket Umroh')).not.toBeInTheDocument();
      expect(screen.getByText(/Akses Dibatasi \(RBAC Guard\)/i)).toBeInTheDocument();
    });
  });
});
