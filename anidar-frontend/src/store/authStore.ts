import { create } from 'zustand';
import { api, extractErrorMessage, getStoredTokens, setStoredTokens } from '../lib/api';
import type {
  AgentProfile,
  ApiEnvelope,
  LoginResponse,
  RegisterPayload,
  UserProfile,
} from '../types/api';

interface AuthState {
  user: UserProfile | null;
  agent: AgentProfile | null;
  accessToken: string | null;
  refreshToken: string | null;
  isAuthenticated: boolean;
  isLoading: boolean;
  error: string | null;
  login: (identifier: string, password: string) => Promise<void>;
  register: (payload: RegisterPayload) => Promise<void>;
  logout: () => void;
  fetchProfile: () => Promise<void>;
  setSession: (user: UserProfile, accessToken: string, refreshToken: string) => void;
  clearError: () => void;
}

const initialTokens = getStoredTokens();

export const useAuthStore = create<AuthState>((set) => ({
  user: null,
  agent: null,
  accessToken: initialTokens.accessToken,
  refreshToken: initialTokens.refreshToken,
  isAuthenticated: Boolean(initialTokens.accessToken),
  isLoading: Boolean(initialTokens.accessToken),
  error: null,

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
        isLoading: false,
      });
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
      set({ user: null, agent: null, isAuthenticated: false });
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
        isLoading: false,
      });
    } catch {
      setStoredTokens(null, null);
      set({
        user: null,
        agent: null,
        accessToken: null,
        refreshToken: null,
        isAuthenticated: false,
        isLoading: false,
      });
    }
  },

  logout: () => {
    setStoredTokens(null, null);
    set({
      user: null,
      agent: null,
      accessToken: null,
      refreshToken: null,
      isAuthenticated: false,
      error: null,
    });
  },

  clearError: () => set({ error: null }),
}));
