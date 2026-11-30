import { describe, it, expect, beforeEach } from 'vitest';
import { render, screen } from '@testing-library/react';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { RegisterWelcomePage } from '../pages/auth/RegisterWelcomePage';
import { useAuthStore } from '../store/authStore';
import { useLangStore } from '../store/langStore';

describe('RegisterWelcomePage (CS Welcome Email & Onboarding)', () => {
  beforeEach(() => {
    localStorage.clear();
    useLangStore.setState({ locale: 'id' });
    useAuthStore.setState({
      isAuthenticated: true,
      user: {
        id: 'u-new',
        name: 'Ahmad Fauzi',
        email: 'ahmad@anidar.id',
        phone: '081234567890',
        role: 'agent',
        is_active: true,
        created_at: '2026-11-30T00:00:00Z',
      },
      agent: {
        id: 'ag-new',
        referral_code: 'ANIDAR-FAUZI99',
        rank_code: 'CNPB',
        has_completed_umrah: false,
        wallet_balance: 0,
        savings_balance: 0,
        nik: '3271012345670001',
        bank_name: 'BSI',
        bank_account_number: '7881234567',
        bank_account_holder: 'AHMAD FAUZI',
        status: 'active',
        created_at: '2026-11-30T00:00:00Z',
      },
    });
  });

  it('displays CS welcome email confirmation, referral code, and action links', () => {
    render(
      <MemoryRouter initialEntries={['/register/welcome']}>
        <Routes>
          <Route path="/register/welcome" element={<RegisterWelcomePage />} />
        </Routes>
      </MemoryRouter>
    );

    expect(screen.getByText(/Assalamu'alaikum, Ahmad Fauzi!/i)).toBeInTheDocument();
    expect(screen.getByTestId('cs-email-confirmation')).toHaveTextContent(/cs@anidartravel\.com/i);
    expect(screen.getByTestId('cs-email-confirmation')).toHaveTextContent(/ahmad@anidar\.id/i);
    expect(screen.getByText('ANIDAR-FAUZI99')).toBeInTheDocument();
    expect(screen.getByRole('link', { name: /Masuk ke Dashboard/i })).toHaveAttribute('href', '/dashboard');
    expect(screen.getByRole('link', { name: /Bayar DP Rp 1 Juta/i })).toHaveAttribute('href', '/payment');
  });
});
