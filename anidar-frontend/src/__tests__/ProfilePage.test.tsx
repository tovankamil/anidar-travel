import { describe, it, expect, beforeEach, vi } from 'vitest';
import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import { ProfilePage } from '../pages/profile/ProfilePage';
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

describe('Halaman Profil & Keamanan (ProfilePage)', () => {
  const fetchProfileMock = vi.fn().mockResolvedValue(undefined);

  beforeEach(() => {
    vi.clearAllMocks();
    fetchProfileMock.mockResolvedValue(undefined);

    useAuthStore.setState({
      isAuthenticated: true,
      isLoading: false,
      error: null,
      accessToken: 'test-token',
      refreshToken: 'test-refresh',
      fetchProfile: fetchProfileMock,
      user: {
        id: 'u-1',
        name: 'Ahmad Fauzi',
        email: 'ahmad@anidar.id',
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
        wallet_balance: 1500000,
        nik: '3271012345670001',
        bank_name: 'BSI',
        bank_account_number: '7001234567',
        bank_account_holder: 'AHMAD FAUZI',
        status: 'active',
        created_at: '2026-01-01T00:00:00Z',
      },
    });
  });

  it('renders user profile and bank account data with read-only email', () => {
    render(
      <MemoryRouter>
        <ProfilePage />
      </MemoryRouter>
    );

    expect(screen.getByText(/Data Diri & Rekening Bank/i)).toBeInTheDocument();
    expect(screen.getByText(/Keamanan & Ubah Kata Sandi/i)).toBeInTheDocument();

    expect(screen.getByLabelText(/Nama Lengkap/i)).toHaveValue('Ahmad Fauzi');
    const emailInput = screen.getByLabelText(/Email/i);
    expect(emailInput).toHaveValue('ahmad@anidar.id');
    expect(emailInput).toHaveAttribute('readonly');
    expect(emailInput).toBeDisabled();

    expect(screen.getByLabelText(/No\. HP \/ WhatsApp/i)).toHaveValue('081234567890');
    expect(screen.getByLabelText(/NIK/i)).toHaveValue('3271012345670001');
    expect(screen.getByLabelText(/Nama Bank/i)).toHaveValue('BSI');
    expect(screen.getByLabelText(/Nomor Rekening/i)).toHaveValue('7001234567');
    expect(screen.getByLabelText(/Nama Pemilik Rekening/i)).toHaveValue('AHMAD FAUZI');
  });

  it('submits PUT /auth/profile and calls fetchProfile() on success', async () => {
    mockedApi.put.mockResolvedValueOnce({ data: { success: true, message: 'OK' } });

    render(
      <MemoryRouter>
        <ProfilePage />
      </MemoryRouter>
    );

    fireEvent.change(screen.getByLabelText(/Nama Lengkap/i), {
      target: { value: 'Ahmad Fauzi Baru' },
    });
    fireEvent.change(screen.getByLabelText(/Nama Bank/i), {
      target: { value: 'BCA' },
    });
    fireEvent.change(screen.getByLabelText(/Nomor Rekening/i), {
      target: { value: '8800112233' },
    });

    fireEvent.click(screen.getByRole('button', { name: /Simpan Perubahan Profil/i }));

    await waitFor(() => {
      expect(mockedApi.put).toHaveBeenCalledWith('/auth/profile', {
        name: 'Ahmad Fauzi Baru',
        phone: '081234567890',
        nik: '3271012345670001',
        bank_name: 'BCA',
        bank_account_number: '8800112233',
        bank_account_holder: 'AHMAD FAUZI',
      });
    });

    await waitFor(() => {
      expect(fetchProfileMock).toHaveBeenCalledTimes(1);
    });

    expect(
      screen.getByText(/Data diri dan rekening bank berhasil diperbarui/i)
    ).toBeInTheDocument();
  });

  it('validates password mismatch and min 8 chars before calling PUT /auth/password', async () => {
    render(
      <MemoryRouter>
        <ProfilePage />
      </MemoryRouter>
    );

    fireEvent.change(screen.getByLabelText(/Kata Sandi Saat Ini/i), {
      target: { value: 'oldpass123' },
    });
    fireEvent.change(screen.getByLabelText(/^Kata Sandi Baru$/i), {
      target: { value: 'short' },
    });
    fireEvent.change(screen.getByLabelText(/Konfirmasi Kata Sandi Baru/i), {
      target: { value: 'short' },
    });
    fireEvent.click(screen.getByRole('button', { name: /Ubah Kata Sandi/i }));

    expect(screen.getByText(/Kata sandi baru minimal 8 karakter/i)).toBeInTheDocument();
    expect(mockedApi.put).not.toHaveBeenCalled();

    fireEvent.change(screen.getByLabelText(/^Kata Sandi Baru$/i), {
      target: { value: 'newpassword123' },
    });
    fireEvent.change(screen.getByLabelText(/Konfirmasi Kata Sandi Baru/i), {
      target: { value: 'different123' },
    });
    fireEvent.click(screen.getByRole('button', { name: /Ubah Kata Sandi/i }));

    expect(screen.getByText(/Konfirmasi kata sandi baru tidak cocok/i)).toBeInTheDocument();
    expect(mockedApi.put).not.toHaveBeenCalled();
  });

  it('submits PUT /auth/password when validation passes', async () => {
    mockedApi.put.mockResolvedValueOnce({ data: { success: true, message: 'OK' } });

    render(
      <MemoryRouter>
        <ProfilePage />
      </MemoryRouter>
    );

    fireEvent.change(screen.getByLabelText(/Kata Sandi Saat Ini/i), {
      target: { value: 'oldpassword123' },
    });
    fireEvent.change(screen.getByLabelText(/^Kata Sandi Baru$/i), {
      target: { value: 'newpassword123' },
    });
    fireEvent.change(screen.getByLabelText(/Konfirmasi Kata Sandi Baru/i), {
      target: { value: 'newpassword123' },
    });

    fireEvent.click(screen.getByRole('button', { name: /Ubah Kata Sandi/i }));

    await waitFor(() => {
      expect(mockedApi.put).toHaveBeenCalledWith('/auth/password', {
        current_password: 'oldpassword123',
        new_password: 'newpassword123',
      });
    });

    expect(screen.getByText(/Kata sandi berhasil diubah/i)).toBeInTheDocument();
  });

  it('toggles password visibility via eye icon buttons', () => {
    render(
      <MemoryRouter>
        <ProfilePage />
      </MemoryRouter>
    );

    const currentInput = screen.getByLabelText(/Kata Sandi Saat Ini/i) as HTMLInputElement;
    expect(currentInput.type).toBe('password');

    const toggleButtons = screen.getAllByRole('button', { name: /Tampilkan kata sandi/i });
    expect(toggleButtons.length).toBe(3);

    fireEvent.click(toggleButtons[0]);
    expect(currentInput.type).toBe('text');

    const hideButton = screen.getByRole('button', { name: /Sembunyikan kata sandi/i });
    fireEvent.click(hideButton);
    expect(currentInput.type).toBe('password');
  });
});
