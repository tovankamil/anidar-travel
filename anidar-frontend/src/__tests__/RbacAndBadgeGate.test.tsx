import { describe, it, expect, beforeEach, vi } from 'vitest';
import { render, screen } from '@testing-library/react';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { ProtectedRoute } from '../components/ProtectedRoute';
import { DisbursementPage } from '../pages/disbursement/DisbursementPage';
import { useAuthStore } from '../store/authStore';

vi.mock('../lib/api', () => ({
  api: {
    get: vi.fn().mockResolvedValue({ data: { success: true, data: [] } }),
    post: vi.fn().mockResolvedValue({ data: { success: true, data: {} } }),
  },
  extractErrorMessage: (_err: unknown, fallback: string) => fallback,
  getStoredTokens: () => ({ accessToken: 'test-token', refreshToken: 'test-refresh' }),
  setStoredTokens: vi.fn(),
}));

describe('RBAC ProtectedRoute & Golden Ka\'bah Badge Gate', () => {
  beforeEach(() => {
    useAuthStore.setState({
      isAuthenticated: true,
      isLoading: false,
      error: null,
      accessToken: 'test-token',
      refreshToken: 'test-refresh',
      user: {
        id: 'u-1',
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
        has_completed_umrah: false,
        wallet_balance: 500000,
        nik: '3271012345670001',
        bank_name: 'BSI',
        bank_account_number: '7001234567',
        bank_account_holder: 'MITRA UJI',
        status: 'active',
        created_at: '2026-01-01T00:00:00Z',
      },
    });
  });

  it('blocks agent from accessing super_admin/finance routes via ProtectedRoute RBAC', () => {
    render(
      <MemoryRouter initialEntries={['/admin/genealogy']}>
        <Routes>
          <Route element={<ProtectedRoute allowedRoles={['super_admin']} />}>
            <Route path="/admin/genealogy" element={<div>Halaman Rahasia Admin</div>} />
          </Route>
        </Routes>
      </MemoryRouter>
    );

    expect(screen.queryByText('Halaman Rahasia Admin')).not.toBeInTheDocument();
    expect(screen.getByText(/Akses Dibatasi \(RBAC Guard\)/i)).toBeInTheDocument();
  });

  it('locks cash withdrawal and shows Umrah savings conversion when has_completed_umrah is false', () => {
    render(
      <MemoryRouter>
        <DisbursementPage />
      </MemoryRouter>
    );

    expect(screen.getByTestId('kabah-badge-locked')).toBeInTheDocument();
    expect(screen.getByTestId('withdraw-locked-panel')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: /Tarik Tunai Terkunci/i })).toBeDisabled();
    expect(screen.getByRole('button', { name: /Konversi ke Tabungan Umroh/i })).toBeEnabled();
  });

  it('unlocks 24/7 withdrawal form when has_completed_umrah is true (Golden Ka\'bah Badge)', () => {
    useAuthStore.setState((state) => ({
      agent: state.agent ? { ...state.agent, has_completed_umrah: true } : null,
    }));

    render(
      <MemoryRouter>
        <DisbursementPage />
      </MemoryRouter>
    );

    expect(screen.getByTestId('kabah-badge-active')).toBeInTheDocument();
    expect(screen.getByTestId('withdraw-unlocked-panel')).toBeInTheDocument();
    expect(
      screen.getByRole('button', { name: /Ajukan Pencairan Otomatis 24\/7/i })
    ).toBeEnabled();
  });
});
