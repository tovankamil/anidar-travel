import { create } from 'zustand';
import { api, extractErrorMessage, getStoredTokens, setStoredTokens } from '../lib/api';
import type {
  AgentProfile,
  ApiEnvelope,
  LoginResponse,
  MyMenusResponse,
  RegisterPayload,
  UserProfile,
} from '../types/api';

interface AuthState {
  user: UserProfile | null;
  agent: AgentProfile | null;
  allowedMenus: string[] | null;
  accessToken: string | null;
  refreshToken: string | null;
  isAuthenticated: boolean;
  isLoading: boolean;
  error: string | null;
  login: (identifier: string, password: string) => Promise<void>;
  register: (payload: RegisterPayload) => Promise<void>;
  logout: () => void;
  fetchProfile: () => Promise<void>;
  refreshMyMenus: () => Promise<void>;
  setSession: (user: UserProfile, accessToken: string, refreshToken: string) => void;
  clearError: () => void;
}

const initialTokens = getStoredTokens();

export const useAuthStore = create<AuthState>((set, get) => ({
  user: null,
  agent: null,
  allowedMenus: null,
  accessToken: initialTokens.accessToken,
  refreshToken: initialTokens.refreshToken,
  isAuthenticated: Boolean(initialTokens.accessToken),
  isLoading: Boolean(initialTokens.accessToken),
  error: null,

  refreshMyMenus: async () => {
    try {
      const res = await api.get<ApiEnvelope<MyMenusResponse>>('/rbac/my-menus');
      const menus = res.data.data?.allowed_menus;
      set({ allowedMenus: Array.isArray(menus) ? menus : null });
    } catch {
      set({ allowedMenus: null });
    }
  },

  setSession: (user, accessToken, refreshToken) => {
    setStoredTokens(accessToken, refreshToken);
    set({
      user,
      agent: user.agent ?? null,
      accessToken,
      refreshToken,
      isAuthenticated: true,
      error: null,
    });
  },

  login: async (identifier, password) => {
    set({ isLoading: true, error: null });
    try {
      const res = await api.post<ApiEnvelope<LoginResponse>>('/auth/login', {
        identifier,
        password,
      });
      const data = res.data.data;
      if (!data) throw new Error('Respon login kosong');
      setStoredTokens(data.access_token, data.refresh_token);
      set({
        user: data.user,
        agent: data.user.agent ?? null,
        accessToken: data.access_token,
        refreshToken: data.refresh_token,
        isAuthenticated: true,
      });
      await get().refreshMyMenus();
      set({ isLoading: false });
    } catch (err) {
      set({
        isLoading: false,
        error: extractErrorMessage(err, 'Email/No HP atau kata sandi salah'),
      });
      throw err;
    }
  },

  register: async (payload) => {
    set({ isLoading: true, error: null });
    try {
      const res = await api.post<ApiEnvelope<LoginResponse>>('/auth/register', payload);
      const data = res.data.data;
      if (data?.access_token) {
        setStoredTokens(data.access_token, data.refresh_token);
        set({
          user: data.user,
          agent: data.user.agent ?? null,
          accessToken: data.access_token,
          refreshToken: data.refresh_token,
          isAuthenticated: true,
          isLoading: false,
        });
      } else {
        set({ isLoading: false });
      }
    } catch (err) {
      set({
        isLoading: false,
        error: extractErrorMessage(err, 'Registrasi mitra gagal'),
      });
      throw err;
    }
  },

  fetchProfile: async () => {
    const { accessToken } = getStoredTokens();
    if (!accessToken) {
      set({ user: null, agent: null, allowedMenus: null, isAuthenticated: false });
      return;
    }
    set({ isLoading: true });
    try {
      const res = await api.get<ApiEnvelope<UserProfile>>('/auth/me');
      const user = res.data.data ?? null;
      set({
        user,
        agent: user?.agent ?? null,
        accessToken,
        isAuthenticated: Boolean(user),
      });
      if (user) {
        await get().refreshMyMenus();
      } else {
        set({ allowedMenus: null });
      }
      set({ isLoading: false });
    } catch {
      setStoredTokens(null, null);
      set({
        user: null,
        agent: null,
        allowedMenus: null,
        accessToken: null,
        refreshToken: null,
        isAuthenticated: false,
        isLoading: false,
      });
    }
  },

  logout: () => {
    const token = getStoredTokens().accessToken;
    if (token) {
      api.post('/auth/logout').catch(() => {
        // Best-effort Redis session revocation
      });
    }
    setStoredTokens(null, null);
    set({
      user: null,
      agent: null,
      allowedMenus: null,
      accessToken: null,
      refreshToken: null,
      isAuthenticated: false,
      error: null,
    });
  },

  clearError: () => set({ error: null }),
}));
