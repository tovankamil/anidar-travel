import { describe, it, expect, beforeEach, vi } from 'vitest';
import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import { OverviewPage } from '../pages/dashboard/OverviewPage';
import { FinanceApprovalPage } from '../pages/admin/FinanceApprovalPage';
import { useAuthStore } from '../store/authStore';
import { api } from '../lib/api';

vi.mock('../lib/api', () => ({
  api: {
    get: vi.fn(),
    post: vi.fn(),
  },
  extractErrorMessage: (_err: unknown, fallback: string) => fallback,
  getStoredTokens: () => ({ accessToken: 'test-token', refreshToken: 'test-refresh' }),
  setStoredTokens: vi.fn(),
}));

const mockedGet = vi.mocked(api.get);
const mockedPost = vi.mocked(api.post);

describe('Commission History & 5-Pos Zero-Deficit Audit', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it('renders official 5-Pos Zero-Deficit rules (no wrong 300k/Margin 200k) and Admin DP Bonus History with modal', async () => {
    useAuthStore.setState({
      isAuthenticated: true,
      isLoading: false,
      error: null,
      accessToken: 'test-token',
      refreshToken: 'test-refresh',
      user: {
        id: 'admin-1',
        name: 'Super Admin',
        email: 'superadmin@anidartravel.com',
        phone: '08111111111',
        role: 'super_admin',
        is_active: true,
        created_at: '2026-01-01T00:00:00Z',
      },
      agent: null,
    });

    mockedGet.mockResolvedValueOnce({
      data: {
        success: true,
        data: {
          total: 2,
          summary: {
            total_paid_dp_count: 2,
            total_dp_amount: 2000000,
            total_pos1_savings: 200000,
            total_pos2_merchandise: 700000,
            total_pos3_reward_pool: 100000,
            total_pos45_commissions: 1000000,
          },
          items: [
            {
              transaction_id: 'tx-1',
              invoice_no: 'INV-DP-20261127-10001',
              amount: 1000000,
              payment_method: 'gateway_va',
              payment_channel: 'BSI_VA',
              payment_source_label: 'Otomatis Sistem (VA/QRIS)',
              paid_at: '2026-11-27T10:00:00Z',
              payer_user_id: 'u-10',
              payer_name: 'Ahmad Jamaah',
              payer_email: 'ahmad@anidar.id',
              payer_phone: '081234567890',
              pos1_savings: 100000,
              pos2_merchandise: 350000,
              pos3_reward_pool: 50000,
              total_commissions: 500000,
              commissions: [
                {
                  beneficiary_agent_id: 'ag-1',
                  beneficiary_name: 'Ustadz Hasan',
                  beneficiary_referral_code: 'REF-HASAN',
                  generation_level: 1,
                  rank_code: 'PB',
                  amount: 250000,
                  is_rank_upgraded: false,
                },
              ],
            },
            {
              transaction_id: 'tx-2',
              invoice_no: 'INV-DP-20261127-10002',
              amount: 1000000,
              payment_method: 'manual_atm',
              payment_channel: 'MANUAL_BSI',
              payment_source_label: 'Manual (Approval Finance: Siti Finance)',
              verified_by_name: 'Siti Finance',
              paid_at: '2026-11-27T11:00:00Z',
              payer_user_id: 'u-11',
              payer_name: 'Budi Santoso',
              payer_email: 'budi@anidar.id',
              payer_phone: '081298765432',
              pos1_savings: 100000,
              pos2_merchandise: 350000,
              pos3_reward_pool: 50000,
              total_commissions: 500000,
              commissions: [],
            },
          ],
        },
      },
    } as never);

    render(
      <MemoryRouter>
        <OverviewPage />
      </MemoryRouter>
    );

    // Verify official 5-Pos rules
    expect(screen.getByText(/Pos 1: Tabungan Umroh Jamaah/i)).toBeInTheDocument();
    expect(screen.getByText('Rp 100.000')).toBeInTheDocument();
    expect(screen.getByText(/Pos 2: Merchandise Starter Kit/i)).toBeInTheDocument();
    expect(screen.getByText('Rp 200.000 – Rp 350.000')).toBeInTheDocument();
    expect(screen.getByText(/Pos 3: Cadangan Reward Pool/i)).toBeInTheDocument();
    expect(screen.getByText('Rp 50.000')).toBeInTheDocument();
    expect(screen.getByText(/Pos 4: Ujroh Sponsor Langsung \(G1\)/i)).toBeInTheDocument();
    expect(screen.getByText('Rp 250.000')).toBeInTheDocument();
    expect(screen.getByText(/Pos 5: Royalti Upline \(G2–G5\)/i)).toBeInTheDocument();
    expect(screen.getByText('Rp 250.000 – Rp 400.000')).toBeInTheDocument();

    // Ensure wrong hardcoded labels/values are gone
    expect(screen.queryByText(/Margin Bersih Perusahaan/i)).not.toBeInTheDocument();
    expect(screen.queryByText(/Tabungan Umroh Virtual/i)).not.toBeInTheDocument();

    // Wait for Admin DP Bonus History table
    await waitFor(() => {
      expect(screen.getByText('INV-DP-20261127-10001')).toBeInTheDocument();
    });

    expect(screen.getByText('Ahmad Jamaah')).toBeInTheDocument();
    expect(screen.getByText('Otomatis Sistem (VA/QRIS)')).toBeInTheDocument();
    expect(screen.getByText('INV-DP-20261127-10002')).toBeInTheDocument();
    expect(screen.getByText('Budi Santoso')).toBeInTheDocument();
    expect(
      screen.getByText('Manual (Approval Finance: Siti Finance)')
    ).toBeInTheDocument();

    // Click "Lihat Detail Bonus" on first row
    const detailButtons = screen.getAllByRole('button', { name: /Lihat Detail Bonus/i });
    fireEvent.click(detailButtons[0]);

    expect(screen.getByText('Detail Distribusi Bonus 5 Pos')).toBeInTheDocument();
    expect(screen.getByText('Ustadz Hasan')).toBeInTheDocument();
  });

  it('renders Agent personal bonus history with invoice, payer, and source label', async () => {
    useAuthStore.setState({
      isAuthenticated: true,
      isLoading: false,
      error: null,
      accessToken: 'test-token',
      refreshToken: 'test-refresh',
      user: {
        id: 'u-agent-1',
        name: 'Ustadz Hasan',
        email: 'hasan@anidar.id',
        phone: '081234567891',
        role: 'agent',
        is_active: true,
        created_at: '2026-01-01T00:00:00Z',
      },
      agent: {
        id: 'ag-1',
        referral_code: 'REF-HASAN',
        rank_code: 'PB',
        has_completed_umrah: true,
        wallet_balance: 500000,
        nik: '3271012345670002',
        bank_name: 'BSI',
        bank_account_number: '7009876543',
        bank_account_holder: 'USTADZ HASAN',
        status: 'active',
        created_at: '2026-01-01T00:00:00Z',
      },
    });

    mockedGet.mockImplementation((url: string) => {
      if (url === '/agents/dashboard') {
        return Promise.resolve({
          data: {
            success: true,
            data: {
              agent_id: 'ag-1',
              name: 'Ustadz Hasan',
              referral_code: 'REF-HASAN',
              referral_link: 'https://anidar.id/register?ref=REF-HASAN',
              rank_code: 'PB',
              has_completed_umrah: true,
              wallet_balance: 500000,
              total_direct_syiar: 2,
              status: 'active',
              can_withdraw: true,
            },
          },
        } as never);
      }
      return Promise.resolve({
        data: {
          success: true,
          data: {
            total: 2,
            items: [
              {
                commission_id: 'c-1',
                transaction_id: 'tx-1',
                invoice_no: 'INV-DP-20261127-10001',
                payer_name: 'Ahmad Jamaah',
                payer_phone: '081234567890',
                payment_method: 'gateway_va',
                payment_source_label: 'Otomatis Sistem',
                generation_level: 1,
                commission_type: 'direct_sponsor',
                amount: 250000,
                is_rank_upgraded: false,
                status: 'credited',
                created_at: '2026-11-27T10:00:00Z',
                paid_at: '2026-11-27T10:00:00Z',
              },
              {
                commission_id: 'c-2',
                transaction_id: 'tx-2',
                invoice_no: 'INV-DP-20261127-10002',
                payer_name: 'Budi Santoso',
                payer_phone: '081298765432',
                payment_method: 'manual_atm',
                payment_source_label: 'Manual Transfer',
                generation_level: 1,
                commission_type: 'direct_sponsor',
                amount: 250000,
                is_rank_upgraded: false,
                status: 'credited',
                created_at: '2026-11-27T11:00:00Z',
                paid_at: '2026-11-27T11:00:00Z',
              },
            ],
          },
        },
      } as never);
    });

    render(
      <MemoryRouter>
        <OverviewPage />
      </MemoryRouter>
    );

    await waitFor(() => {
      expect(screen.getByText('Riwayat Bonus Ujroh Saya')).toBeInTheDocument();
      expect(screen.getByText('INV-DP-20261127-10001')).toBeInTheDocument();
    });

    expect(screen.getByText('Ahmad Jamaah')).toBeInTheDocument();
    expect(screen.getByText('Otomatis Sistem')).toBeInTheDocument();
    expect(screen.getByText('INV-DP-20261127-10002')).toBeInTheDocument();
    expect(screen.getByText('Manual Transfer')).toBeInTheDocument();
  });

  it('shows 5-Pos split & G1-G5 beneficiaries after approving manual payment in FinanceApprovalPage', async () => {
    mockedGet.mockResolvedValueOnce({
      data: {
        success: true,
        data: [
          {
            id: 'conf-1',
            transaction_id: 'tx-manual-1',
            invoice_no: 'INV-DP-20261127-20001',
            sender_bank_name: 'BSI',
            sender_account_name: 'Budi Santoso',
            transfer_amount: 1000000,
            transfer_time: '2026-11-27T09:00:00Z',
            receipt_image_url: '/receipt.jpg',
            status: 'pending',
            created_at: '2026-11-27T09:00:00Z',
          },
        ],
      },
    } as never);

    mockedPost.mockResolvedValueOnce({
      data: {
        success: true,
        data: {
          transaction_id: 'tx-manual-1',
          invoice_no: 'INV-DP-20261127-20001',
          package_code: 'DP-UMROH-1JT',
          total_paid: 1000000,
          total_spent: 1000000,
          is_zero_deficit: true,
          pos_1_savings: { account_number: 'SAV-100', amount: 100000, total_balance: 100000 },
          pos_2_merchandise: {
            budget_allocated: 350000,
            upgrade_count: 0,
            package_items: 'Starter Kit',
            shipping_status: 'processing',
          },
          pos_3_reward_pool: { base_amount: 50000, undistributed_amount: 0, total_amount: 50000 },
          pos_4_5_commissions: [
            {
              generation_level: 1,
              agent_name: 'Ustadz Hasan',
              rank_code: 'PB',
              base_amount: 250000,
              final_amount: 250000,
              is_rank_upgraded: false,
              status: 'credited',
            },
          ],
          total_commission: 500000,
          upgrade_count: 0,
        },
      },
    } as never);

    mockedGet.mockResolvedValueOnce({ data: { success: true, data: [] } } as never);

    render(
      <MemoryRouter>
        <FinanceApprovalPage />
      </MemoryRouter>
    );

    await waitFor(() => {
      expect(screen.getByText('INV-DP-20261127-20001')).toBeInTheDocument();
    });

    fireEvent.click(screen.getByRole('button', { name: /Approve \(Auto-Split 5 Pos\)/i }));

    await waitFor(() => {
      expect(
        screen.getByText(/Rincian Auto-Split 5 Pos — INV-DP-20261127-20001/i)
      ).toBeInTheDocument();
    });

    expect(screen.getByText(/Ustadz Hasan \(PB\)/i)).toBeInTheDocument();
  });
});
