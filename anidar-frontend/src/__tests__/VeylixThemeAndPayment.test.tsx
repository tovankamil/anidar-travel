import { describe, it, expect, beforeEach, vi } from 'vitest';
import { render, screen, fireEvent } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import { PaymentPage } from '../pages/payment/PaymentPage';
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

describe('Veylix Hybrid Payment & Disbursement Fee Calculator', () => {
  beforeEach(() => {
    useAuthStore.setState({
      isAuthenticated: true,
      isLoading: false,
      error: null,
      accessToken: 'test-token',
      refreshToken: 'test-refresh',
      user: {
        id: 'u-2',
        name: 'Alumni Umroh',
        email: 'alumni@anidar.id',
        phone: '081234567891',
        role: 'agent',
        is_active: true,
        created_at: '2026-01-01T00:00:00Z',
      },
      agent: {
        id: 'a-2',
        referral_code: 'ANIDAR-002',
        rank_code: 'KD',
        has_completed_umrah: true,
        wallet_balance: 1500000,
        nik: '3271012345670002',
        bank_name: 'BSI',
        bank_account_number: '7009876543',
        bank_account_holder: 'ALUMNI UMROH',
        status: 'active',
        created_at: '2026-01-01T00:00:00Z',
      },
    });
  });

  it('renders VA, Dynamic QRIS, and Manual ATM Receipt payment tabs', () => {
    render(
      <MemoryRouter>
        <PaymentPage />
      </MemoryRouter>
    );

    expect(screen.getByText('Virtual Account')).toBeInTheDocument();
    expect(screen.getByText('Dynamic QRIS')).toBeInTheDocument();
    expect(screen.getByText('Upload Struk ATM')).toBeInTheDocument();

    fireEvent.click(screen.getByText('Dynamic QRIS'));
    expect(screen.getByText('Pembayaran Dynamic QRIS')).toBeInTheDocument();

    fireEvent.click(screen.getByText('Upload Struk ATM'));
    expect(
      screen.getByText(/Upload Foto Struk ATM \/ Bukti Transfer/i)
    ).toBeInTheDocument();
  });

  it('calculates real-time disbursement admin fee: Rp 0 for BSI and Rp 6.500 for BCA', () => {
    render(
      <MemoryRouter>
        <DisbursementPage />
      </MemoryRouter>
    );

    const feeEl = screen.getByTestId('disbursement-admin-fee');
    const netEl = screen.getByTestId('disbursement-net-amount');
    const bankSelect = screen.getByLabelText('Bank Tujuan');

    // Default BSI -> Rp 0 fee, net Rp 100.000
    expect(feeEl.textContent).toMatch(/Rp\s*0/);
    expect(netEl.textContent).toMatch(/100\.000/);

    // Switch to BCA -> Rp 6.500 fee, net Rp 93.500
    fireEvent.change(bankSelect, { target: { value: 'BCA' } });
    expect(feeEl.textContent).toMatch(/6\.500/);
    expect(netEl.textContent).toMatch(/93\.500/);
  });
});
