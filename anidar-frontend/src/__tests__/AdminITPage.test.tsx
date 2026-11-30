import { describe, it, expect, beforeEach, vi } from 'vitest';
import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { ProtectedRoute } from '../components/ProtectedRoute';
import { AdminITPage } from '../pages/admin/AdminITPage';
import { useAuthStore } from '../store/authStore';
import { useLangStore } from '../store/langStore';
import { api } from '../lib/api';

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

const mockTelemetry = {
  cpu_percent: 42.5,
  num_cpu: 4,
  num_goroutines: 64,
  memory_alloc_mb: 128,
  host_mem_used_mb: 2048,
  host_mem_total_mb: 8192,
  host_mem_percent: 25.0,
  requests_per_sec: 315,
  total_requests: 125000,
  active_blocked_ips: 420,
  ddos_alert: true,
  ddos_message: 'Spike detected from 185.220.101.1',
  traffic_history: [
    { timestamp: '10:00', requests: 120, blocked: 2 },
    { timestamp: '10:01', requests: 315, blocked: 45 },
  ],
  top_ips: [
    { ip_address: '185.220.101.1', requests_last_10s: 550, requests_last_60s: 950, is_blocked: false },
    {
      ip_address: '103.10.20.30',
      requests_last_10s: 20,
      requests_last_60s: 40,
      is_blocked: false,
      country: 'Indonesia',
      country_code: 'ID',
      region: 'DKI Jakarta',
      city: 'Jakarta',
      isp: 'PT Telkom Indonesia',
    },
  ],
};

const mockWafEvents = [
  {
    id: 'waf-1',
    ip_address: '185.220.101.1',
    threat_type: 'SQLi',
    severity: 'critical',
    method: 'POST',
    path: '/api/v1/auth/login',
    created_at: '2026-11-28T19:00:00Z',
  },
  {
    id: 'waf-2',
    ip_address: '103.10.20.30',
    user_id: 'u-mitra-1',
    username: 'nakal@mitra.id',
    role: 'agent',
    country: 'Indonesia',
    country_code: 'ID',
    region: 'DKI Jakarta',
    city: 'Jakarta',
    isp: 'PT Telkom Indonesia',
    threat_type: 'PRIVILEGE_ESCALATION',
    severity: 'critical',
    method: 'POST',
    path: '/api/v1/admin/users',
    created_at: '2026-11-28T19:05:00Z',
  },
];

const mockBlockedIps = [
  {
    id: 'blk-1',
    ip_address: '192.168.99.99',
    reason: 'Brute force attempt',
    created_at: '2026-11-28T18:00:00Z',
  },
];

describe('AdminITPage', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    localStorage.clear();
    useLangStore.setState({ locale: 'id' });
    useAuthStore.setState({
      isAuthenticated: true,
      isLoading: false,
      error: null,
      accessToken: 'test-token',
      refreshToken: 'test-refresh',
      user: {
        id: 'u-it',
        name: 'Admin IT',
        email: 'it@anidar.id',
        phone: '08123456789',
        role: 'admin_it',
        is_active: true,
        created_at: '2026-01-01T00:00:00Z',
      },
      agent: null,
    });

    mockedApi.get.mockImplementation(async (url: string) => {
      if (url === '/admin/it/telemetry') {
        return { data: { success: true, data: mockTelemetry } };
      }
      if (url === '/admin/it/waf/events') {
        return { data: { success: true, data: mockWafEvents } };
      }
      if (url === '/admin/it/waf/blocked-ips') {
        return { data: { success: true, data: mockBlockedIps } };
      }
      if (url === '/admin/it/activity-logs') {
        return {
          data: {
            success: true,
            data: {
              items: [
                {
                  id: 'act-1',
                  username: 'budi_syiar',
                  role: 'agent',
                  ip_address: '103.55.12.8',
                  method: 'GET',
                  path: '/api/v1/agent/dashboard',
                  status_code: 200,
                  latency_ms: 14,
                  user_agent: 'Mozilla/5.0',
                  created_at: '2026-11-28T19:10:00Z',
                },
              ],
              total: 1,
            },
          },
        };
      }
      if (url === '/admin/it/db/tables') {
        return {
          data: {
            success: true,
            data: [
              { name: 'users', row_count: 1 },
              { name: 'umroh_packages', row_count: 4 },
            ],
          },
        };
      }
      if (url.startsWith('/admin/it/db/tables/')) {
        return {
          data: {
            success: true,
            data: {
              table: 'users',
              columns: ['id', 'name', 'email', 'role'],
              primary_key: 'id',
              rows: [
                {
                  id: 'u-1',
                  name: 'Ahmad Fauzi',
                  email: 'ahmad@anidar.id',
                  role: 'agent',
                },
              ],
              total: 1,
              page: 1,
              limit: 15,
            },
          },
        };
      }
      return { data: { success: true, data: null } };
    });
  });

  it('renders Telemetry KPIs (CPU, Memory, RPS), DDoS warning banner, and supports Block/Unblock IP', async () => {
    mockedApi.post.mockResolvedValue({ data: { success: true, data: {} } });
    mockedApi.delete.mockResolvedValue({ data: { success: true, data: {} } });

    render(
      <MemoryRouter>
        <AdminITPage />
      </MemoryRouter>
    );

    expect(await screen.findByText('42.5%')).toBeInTheDocument();
    expect(screen.getByText('128 MB')).toBeInTheDocument();
    expect(screen.getByText('315 RPS')).toBeInTheDocument();

    const banner = screen.getByTestId('ddos-warning-banner');
    expect(banner).toHaveTextContent(/Spike detected from 185\.220\.101\.1/i);

    // Quick block IP from Top IPs table
    const blockButtons = screen.getAllByRole('button', { name: /Blokir IP/i });
    fireEvent.click(blockButtons[0]);

    await waitFor(() => {
      expect(mockedApi.post).toHaveBeenCalledWith('/admin/it/waf/blocked-ips', {
        ip_address: '185.220.101.1',
        reason: 'Quick block from Top IPs (warning)',
      });
    });

    // Switch to Blocked IPs Manager sub-tab and unblock IP
    fireEvent.click(screen.getByRole('button', { name: /Manajer IP Diblokir/i }));
    const unblockBtn = await screen.findByRole('button', { name: /Buka Blokir/i });
    fireEvent.click(unblockBtn);

    await waitFor(() => {
      expect(mockedApi.delete).toHaveBeenCalledWith(
        '/admin/it/waf/blocked-ips/192.168.99.99'
      );
    });
  });

  it('displays GeoIP location, ISP, Mitra offender attribution, and supports suspending offending account', async () => {
    mockedApi.post.mockResolvedValue({ data: { success: true, data: {} } });

    render(
      <MemoryRouter>
        <AdminITPage />
      </MemoryRouter>
    );

    expect(await screen.findByText('42.5%')).toBeInTheDocument();
    expect(screen.getAllByText('Jakarta, DKI Jakarta, Indonesia').length).toBeGreaterThanOrEqual(1);
    expect(screen.getByText('PT Telkom Indonesia')).toBeInTheDocument();
    expect(screen.getByText('nakal@mitra.id')).toBeInTheDocument();
    expect(screen.getByText('PRIVILEGE_ESCALATION')).toBeInTheDocument();

    const suspendBtn = screen.getByRole('button', { name: /Suspend Akun/i });
    fireEvent.click(suspendBtn);

    await waitFor(() => {
      expect(mockedApi.post).toHaveBeenCalledWith('/admin/it/security/suspend-user', {
        user_id: 'u-mitra-1',
        reason: 'Suspended from WAF Event (PRIVILEGE_ESCALATION) on /api/v1/admin/users',
      });
    });

    expect(
      await screen.findByText(/Akun nakal@mitra\.id berhasil disuspend\./i)
    ).toBeInTheDocument();
  });

  it('switches to Activity Log tab and displays username & IP address', async () => {
    render(
      <MemoryRouter>
        <AdminITPage />
      </MemoryRouter>
    );

    await screen.findByText('42.5%');
    fireEvent.click(screen.getByRole('button', { name: /Log Aktivitas/i }));

    expect(await screen.findByText('budi_syiar')).toBeInTheDocument();
    expect(screen.getByText('103.55.12.8')).toBeInTheDocument();
    expect(screen.getByText('/api/v1/agent/dashboard')).toBeInTheDocument();
  });

  it('switches to Database Explorer & CRUD tab, loads table rows, and opens Add Row modal', async () => {
    render(
      <MemoryRouter>
        <AdminITPage />
      </MemoryRouter>
    );

    await screen.findByText('42.5%');
    fireEvent.click(screen.getByRole('button', { name: /Eksplorasi & CRUD Database/i }));

    expect(await screen.findByText('Ahmad Fauzi')).toBeInTheDocument();
    expect(screen.getByText('ahmad@anidar.id')).toBeInTheDocument();

    const tableSelect = screen.getByLabelText(/Pilih Tabel Database/i);
    expect(tableSelect).toHaveValue('users');

    fireEvent.click(screen.getByRole('button', { name: /\+ Tambah Baris/i }));
    expect(await screen.findByText(/Tambah Baris ke users/i)).toBeInTheDocument();
  });

  it('allows admin_it and blocks agent on ProtectedRoute for /admin/it', async () => {
    useAuthStore.setState({
      user: {
        id: 'u-agent',
        name: 'Regular Agent',
        email: 'agent@anidar.id',
        phone: '08123456789',
        role: 'agent',
        is_active: true,
        created_at: '2026-01-01T00:00:00Z',
      },
    });

    render(
      <MemoryRouter initialEntries={['/admin/it']}>
        <Routes>
          <Route element={<ProtectedRoute allowedRoles={['admin_it', 'super_admin']} />}>
            <Route path="/admin/it" element={<AdminITPage />} />
          </Route>
        </Routes>
      </MemoryRouter>
    );

    expect(screen.getByText(/Akses Dibatasi \(RBAC Guard\)/i)).toBeInTheDocument();
    expect(screen.queryByText(/Pusat IT, WAF & Database/i)).not.toBeInTheDocument();
  });
});
