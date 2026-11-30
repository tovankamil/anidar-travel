import { describe, it, expect, beforeEach, vi } from 'vitest';
import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { ProtectedRoute } from '../components/ProtectedRoute';
import { PassportOcrPage } from '../pages/passport/PassportOcrPage';
import { FraudMonitorPage } from '../pages/admin/FraudMonitorPage';
import { useAuthStore } from '../store/authStore';
import { api, getDeviceFingerprint } from '../lib/api';

vi.mock('../lib/api', async (importOriginal) => {
  const actual = await importOriginal<typeof import('../lib/api')>();
  return {
    ...actual,
    api: {
      get: vi.fn(),
      post: vi.fn(),
    },
  };
});

const mockedApi = vi.mocked(api, true);

describe('AI OCR Paspor (MRZ) & Fraud Control Monitor', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    localStorage.clear();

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
      agent: null,
    });
  });

  it('generates and persists a stable device fingerprint in localStorage', () => {
    const fp1 = getDeviceFingerprint();
    const fp2 = getDeviceFingerprint();

    expect(fp1).toMatch(/^anidar-fp-/);
    expect(fp2).toBe(fp1);
    expect(localStorage.getItem('anidar_device_fp')).toBe(fp1);
  });

  it('fills sample MRZ, submits POST /passports/parse-mrz, and renders extracted name & >= 6 months compliance', async () => {
    mockedApi.get.mockResolvedValue({
      data: { success: true, data: [] },
    });

    mockedApi.post.mockResolvedValue({
      data: {
        success: true,
        data: {
          id: 'pass-1',
          passport_number: 'C12345678',
          full_name: 'BUDI SANTOSO',
          nationality: 'IDN',
          date_of_birth: '1985-04-12',
          gender: 'M',
          expiry_date: '2030-12-31',
          mrz_line1: 'P<IDNSANTOSO<<BUDI<<<<<<<<<<<<<<<<<<<<<<<<<<',
          mrz_line2: 'C123456788IDN8504124M3012316<<<<<<<<<<<<<<00',
          icao_check_digit_valid: true,
          is_umrah_compliant: true,
          months_remaining: 49,
          compliance_message: 'Masa berlaku paspor 49 bulan (memenuhi syarat minimal 6 bulan).',
          created_at: '2026-11-25T10:00:00Z',
        },
      },
    });

    render(
      <MemoryRouter>
        <PassportOcrPage />
      </MemoryRouter>
    );

    const sampleBtn = screen.getByRole('button', {
      name: /Isi Contoh MRZ Paspor RI/i,
    });
    fireEvent.click(sampleBtn);

    const submitBtn = screen.getByRole('button', {
      name: /Analisis & Simpan Paspor/i,
    });
    fireEvent.click(submitBtn);

    await waitFor(() => {
      expect(mockedApi.post).toHaveBeenCalledWith('/passports/parse-mrz', {
        mrz_text:
          'P<IDNSANTOSO<<BUDI<<<<<<<<<<<<<<<<<<<<<<<<<<\nC123456788IDN8504124M3012316<<<<<<<<<<<<<<00',
      });
    });

    const resultCard = await screen.findByTestId('ocr-result-card');
    expect(resultCard).toHaveTextContent('BUDI SANTOSO');
    expect(resultCard).toHaveTextContent('C12345678');
    expect(screen.getByTestId('umrah-compliance-badge')).toHaveTextContent(
      /Memenuhi Syarat ≥ 6 Bulan/i
    );
  });

  it('blocks regular agent from accessing /admin/fraud via ProtectedRoute', () => {
    render(
      <MemoryRouter initialEntries={['/admin/fraud']}>
        <Routes>
          <Route element={<ProtectedRoute allowedRoles={['super_admin']} />}>
            <Route path="/admin/fraud" element={<FraudMonitorPage />} />
          </Route>
        </Routes>
      </MemoryRouter>
    );

    expect(screen.queryByText('Fraud Control Monitor')).not.toBeInTheDocument();
    expect(screen.getByText(/Akses Dibatasi \(RBAC Guard\)/i)).toBeInTheDocument();
  });

  it('allows super_admin to view fraud logs table and click Unblock', async () => {
    useAuthStore.setState({
      user: {
        id: 'u-admin',
        name: 'Super Admin',
        email: 'admin@anidar.id',
        phone: '081111111111',
        role: 'super_admin',
        is_active: true,
        created_at: '2026-01-01T00:00:00Z',
      },
    });

    mockedApi.get.mockResolvedValue({
      data: {
        success: true,
        data: [
          {
            id: 'fraud-1',
            device_fingerprint: 'anidar-fp-99887766',
            ip_address: '103.145.22.10',
            attempted_nik: '3271012345670099',
            event_type: 'duplicate_nik_attempt',
            risk_score: 92,
            status: 'Blocked',
            created_at: '2026-11-25T09:30:00Z',
          },
        ],
      },
    });

    mockedApi.post.mockResolvedValue({
      data: { success: true, data: { id: 'fraud-1', status: 'Resolved' } },
    });

    render(
      <MemoryRouter initialEntries={['/admin/fraud']}>
        <Routes>
          <Route element={<ProtectedRoute allowedRoles={['super_admin']} />}>
            <Route path="/admin/fraud" element={<FraudMonitorPage />} />
          </Route>
        </Routes>
      </MemoryRouter>
    );

    expect(await screen.findByText('anidar-fp-99887766')).toBeInTheDocument();
    expect(screen.getByText('103.145.22.10')).toBeInTheDocument();
    expect(screen.getByText('3271012345670099')).toBeInTheDocument();
    expect(screen.getByText('Blocked')).toBeInTheDocument();

    const unblockBtn = screen.getByRole('button', {
      name: /Buka Blokir \(Unblock\)/i,
    });
    fireEvent.click(unblockBtn);

    await waitFor(() => {
      expect(mockedApi.post).toHaveBeenCalledWith(
        '/admin/fraud-logs/fraud-1/unblock'
      );
    });

    expect(await screen.findByText('Resolved')).toBeInTheDocument();
  });

  it('renders backend FraudLog shape (is_blocked & nik without status field) without crashing', async () => {
    useAuthStore.setState({
      user: {
        id: 'u-admin',
        name: 'Super Admin',
        email: 'admin@anidar.id',
        phone: '081111111111',
        role: 'super_admin',
        is_active: true,
        created_at: '2026-01-01T00:00:00Z',
      },
    });

    mockedApi.get.mockResolvedValue({
      data: {
        success: true,
        data: {
          items: [
            {
              id: 'fraud-be-1',
              device_fingerprint: 'fp-backend-live-01',
              ip_address: '103.121.17.24',
              nik: '3201010101010001',
              event_type: 'device_limit_exceeded',
              risk_score: 88,
              is_blocked: true,
              reason: 'Melebihi batas perangkat',
              created_at: '2026-11-30T00:10:00Z',
            },
          ],
          count: 1,
        },
      },
    });

    render(
      <MemoryRouter initialEntries={['/admin/fraud']}>
        <Routes>
          <Route element={<ProtectedRoute allowedRoles={['super_admin']} />}>
            <Route path="/admin/fraud" element={<FraudMonitorPage />} />
          </Route>
        </Routes>
      </MemoryRouter>
    );

    expect(await screen.findByText('fp-backend-live-01')).toBeInTheDocument();
    expect(screen.getByText('3201010101010001')).toBeInTheDocument();
    expect(screen.getByText('Blocked')).toBeInTheDocument();
  });
});
