import axios, { AxiosError, InternalAxiosRequestConfig } from 'axios';
import type { ApiEnvelope, TokenPair } from '../types/api';

const BASE_URL = '/api/v1';

export const api = axios.create({
  baseURL: BASE_URL,
  timeout: 15000,
  headers: {
    'Content-Type': 'application/json',
  },
});

const TOKEN_STORAGE_KEY = 'anidar_auth_tokens';
const DEVICE_FP_STORAGE_KEY = 'anidar_device_fp';

export function getDeviceFingerprint(): string {
  try {
    const existing = localStorage.getItem(DEVICE_FP_STORAGE_KEY);
    if (existing && existing.trim().length > 0) {
      return existing;
    }

    const randomPart =
      typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function'
        ? crypto.randomUUID().replace(/-/g, '')
        : `${Date.now().toString(36)}${Math.random().toString(36).slice(2, 12)}`;

    const fingerprint = `anidar-fp-${randomPart}`;
    localStorage.setItem(DEVICE_FP_STORAGE_KEY, fingerprint);
    return fingerprint;
  } catch {
    return 'anidar-fp-fallback';
  }
}

export function getStoredTokens(): { accessToken: string | null; refreshToken: string | null } {
  try {
    const raw = localStorage.getItem(TOKEN_STORAGE_KEY);
    if (!raw) return { accessToken: null, refreshToken: null };
    const parsed = JSON.parse(raw);
    return {
      accessToken: parsed.accessToken ?? null,
      refreshToken: parsed.refreshToken ?? null,
    };
  } catch {
    return { accessToken: null, refreshToken: null };
  }
}

export function setStoredTokens(accessToken: string | null, refreshToken: string | null) {
  if (!accessToken && !refreshToken) {
    localStorage.removeItem(TOKEN_STORAGE_KEY);
    return;
  }
  localStorage.setItem(
    TOKEN_STORAGE_KEY,
    JSON.stringify({ accessToken, refreshToken })
  );
}

const IDEMPOTENT_POST_PATHS = [
  '/transactions/dp',
  '/payments/',
  '/disbursements/',
  '/packages/book',
  '/shop/orders',
];

function generateIdempotencyKey(): string {
  if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
    return crypto.randomUUID();
  }
  return `${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 12)}`;
}

api.interceptors.request.use((config: InternalAxiosRequestConfig) => {
  const { accessToken } = getStoredTokens();
  if (config.headers) {
    if (accessToken) {
      config.headers.Authorization = `Bearer ${accessToken}`;
    }
    config.headers['X-Device-Fingerprint'] = getDeviceFingerprint();

    const method = config.method?.toUpperCase();
    const url = config.url ?? '';
    if (
      method === 'POST' &&
      IDEMPOTENT_POST_PATHS.some((path) => url.includes(path)) &&
      !config.headers['Idempotency-Key'] &&
      !config.headers['idempotency-key']
    ) {
      config.headers['Idempotency-Key'] = generateIdempotencyKey();
    }
  }
  return config;
});

let isRefreshing = false;
let failedQueue: Array<{
  resolve: (token: string) => void;
  reject: (err: unknown) => void;
}> = [];

function processQueue(error: unknown, token: string | null = null) {
  failedQueue.forEach((prom) => {
    if (error) {
      prom.reject(error);
    } else if (token) {
      prom.resolve(token);
    }
  });
  failedQueue = [];
}

api.interceptors.response.use(
  (response) => response,
  async (error: AxiosError) => {
    const originalRequest = error.config as (InternalAxiosRequestConfig & { _retry?: boolean }) | undefined;
    if (!originalRequest) return Promise.reject(error);

    const isAuthEndpoint =
      originalRequest.url?.includes('/auth/login') ||
      originalRequest.url?.includes('/auth/register') ||
      originalRequest.url?.includes('/auth/refresh');

    if (error.response?.status === 401 && !originalRequest._retry && !isAuthEndpoint) {
      const { refreshToken } = getStoredTokens();
      if (!refreshToken) {
        setStoredTokens(null, null);
        return Promise.reject(error);
      }

      if (isRefreshing) {
        return new Promise((resolve, reject) => {
          failedQueue.push({
            resolve: (token: string) => {
              if (originalRequest.headers) {
                originalRequest.headers.Authorization = `Bearer ${token}`;
              }
              resolve(api(originalRequest));
            },
            reject,
          });
        });
      }

      originalRequest._retry = true;
      isRefreshing = true;

      try {
        const res = await axios.post<ApiEnvelope<TokenPair>>(`${BASE_URL}/auth/refresh`, {
          refresh_token: refreshToken,
        });
        const pair = res.data.data;
        if (!pair?.access_token) {
          throw new Error('Refresh token response invalid');
        }
        setStoredTokens(pair.access_token, pair.refresh_token);
        processQueue(null, pair.access_token);
        if (originalRequest.headers) {
          originalRequest.headers.Authorization = `Bearer ${pair.access_token}`;
        }
        return api(originalRequest);
      } catch (refreshError) {
        processQueue(refreshError, null);
        setStoredTokens(null, null);
        return Promise.reject(refreshError);
      } finally {
        isRefreshing = false;
      }
    }

    return Promise.reject(error);
  }
);

export function extractErrorMessage(err: unknown, fallback = 'Terjadi kesalahan pada server'): string {
  if (axios.isAxiosError(err)) {
    const data = err.response?.data as ApiEnvelope<unknown> | undefined;
    if (data?.message) return data.message;
    if (typeof data?.error === 'string') return data.error;
  }
  if (err instanceof Error) return err.message;
  return fallback;
}
