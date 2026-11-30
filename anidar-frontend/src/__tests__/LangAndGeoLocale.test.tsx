import { describe, it, expect, beforeEach, vi } from 'vitest';
import { render, screen } from '@testing-library/react';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { api } from '../lib/api';
import { useLangStore } from '../store/langStore';
import { useAuthStore } from '../store/authStore';
import { LoginPage } from '../pages/auth/LoginPage';
import { VeylixLayout } from '../layouts/VeylixLayout';

vi.mock('../lib/api', () => ({
  api: {
    get: vi.fn(),
    post: vi.fn(),
  },
  extractErrorMessage: (_err: unknown, fallback: string) => fallback,
  getStoredTokens: () => ({ accessToken: 'test-token', refreshToken: 'test-refresh' }),
  setStoredTokens: vi.fn(),
}));

describe('IP-Based Geo Locale, Arabic (ar) & RTL Support', () => {
  beforeEach(() => {
    localStorage.clear();
    vi.clearAllMocks();
    document.documentElement.dir = 'ltr';
    document.documentElement.lang = 'id';
    useLangStore.setState({ locale: 'id' });
  });

  it('detectLocaleFromIP sets id for Indonesia, ar + dir=rtl for Saudi/Madinah, en for other countries, and respects manual override', async () => {
    const mockGet = vi.mocked(api.get);

    // 1. Indonesia -> 'id'
    mockGet.mockResolvedValueOnce({ data: { success: true, data: { default_locale: 'id' } } });
    await useLangStore.getState().detectLocaleFromIP();
    expect(useLangStore.getState().locale).toBe('id');
    expect(document.documentElement.dir).toBe('ltr');
    expect(document.documentElement.lang).toBe('id');

    // 2. Saudi Arabia / Madinah -> 'ar' + dir='rtl'
    mockGet.mockResolvedValueOnce({ data: { success: true, data: { default_locale: 'ar' } } });
    await useLangStore.getState().detectLocaleFromIP();
    expect(useLangStore.getState().locale).toBe('ar');
    expect(document.documentElement.dir).toBe('rtl');
    expect(document.documentElement.lang).toBe('ar');

    // 3. Other countries -> 'en' + dir='ltr'
    mockGet.mockResolvedValueOnce({ data: { success: true, data: { default_locale: 'en' } } });
    await useLangStore.getState().detectLocaleFromIP();
    expect(useLangStore.getState().locale).toBe('en');
    expect(document.documentElement.dir).toBe('ltr');
    expect(document.documentElement.lang).toBe('en');

    // 4. Manual setLocale override blocks subsequent IP auto-detection
    useLangStore.getState().setLocale('ar');
    expect(useLangStore.getState().locale).toBe('ar');
    expect(document.documentElement.dir).toBe('rtl');

    mockGet.mockResolvedValueOnce({ data: { success: true, data: { default_locale: 'en' } } });
    await useLangStore.getState().detectLocaleFromIP();
    expect(useLangStore.getState().locale).toBe('ar');
    expect(document.documentElement.dir).toBe('rtl');
  });

  it('renders LoginPage and VeylixLayout in Arabic (العربية) when locale is ar', () => {
    useLangStore.getState().setLocale('ar');

    const { unmount } = render(
      <MemoryRouter>
        <LoginPage />
      </MemoryRouter>
    );

    expect(screen.getByText('أنيدار ترافل')).toBeInTheDocument();
    expect(screen.getByText('تسجيل الدخول إلى البوابة')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'العربية' })).toHaveAttribute('aria-pressed', 'true');
    unmount();

    useAuthStore.setState({
      isAuthenticated: true,
      isLoading: false,
      error: null,
      accessToken: 'test-token',
      refreshToken: 'test-refresh',
      allowedMenus: ['dashboard', 'packages', 'payment', 'disbursement'],
      user: {
        id: 'u-ar',
        name: 'أحمد فوزي',
        email: 'ahmad@anidar.id',
        phone: '081234567890',
        role: 'agent',
        is_active: true,
        created_at: '2026-01-01T00:00:00Z',
      },
      agent: {
        id: 'a-ar',
        referral_code: 'ANIDAR-AR1',
        rank_code: 'PB',
        has_completed_umrah: false,
        wallet_balance: 1500000,
        nik: '3271012345670001',
        bank_name: 'BSI',
        bank_account_number: '7001234567',
        bank_account_holder: 'AHMAD FAUZI',
        status: 'active',
        created_at: '2026-01-01T00:00:00Z',
      },
    });

    render(
      <MemoryRouter initialEntries={['/dashboard']}>
        <Routes>
          <Route element={<VeylixLayout />}>
            <Route path="/dashboard" element={<div>محتوى لوحة التحكم</div>} />
          </Route>
        </Routes>
      </MemoryRouter>
    );

    expect(screen.getByText('أنيدار ترافل')).toBeInTheDocument();
    expect(screen.getByText('نظرة عامة')).toBeInTheDocument();
    expect(screen.getByText('باقات العمرة')).toBeInTheDocument();
  });
});
