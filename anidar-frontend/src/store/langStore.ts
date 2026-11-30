import { create } from 'zustand';
import { api } from '../lib/api';
import type { ApiEnvelope } from '../types/api';

export type AppLocale = 'id' | 'en' | 'ar';

const LANG_STORAGE_KEY = 'anidar_locale';
const LANG_MANUAL_KEY = 'anidar_locale_manual';

function isValidLocale(val: unknown): val is AppLocale {
  return val === 'id' || val === 'en' || val === 'ar';
}

export function applyDocumentLocale(locale: AppLocale): void {
  if (typeof document !== 'undefined' && document.documentElement) {
    document.documentElement.dir = locale === 'ar' ? 'rtl' : 'ltr';
    document.documentElement.lang = locale;
  }
}

export function pickLocale<T>(locale: AppLocale, idText: T, enText: T, arText: T): T {
  if (locale === 'en') return enText;
  if (locale === 'ar') return arText;
  return idText;
}

export const tr = pickLocale;

function getInitialLocale(): AppLocale {
  let initial: AppLocale = 'id';
  try {
    const saved = localStorage.getItem(LANG_STORAGE_KEY);
    if (isValidLocale(saved)) {
      initial = saved;
    }
  } catch {
    // ignore storage errors in test environments
  }
  applyDocumentLocale(initial);
  return initial;
}

interface LangState {
  locale: AppLocale;
  setLocale: (locale: AppLocale) => void;
  toggleLocale: () => void;
  detectLocaleFromIP: () => Promise<void>;
}

export const useLangStore = create<LangState>((set, get) => ({
  locale: getInitialLocale(),
  setLocale: (locale) => {
    try {
      localStorage.setItem(LANG_STORAGE_KEY, locale);
      localStorage.setItem(LANG_MANUAL_KEY, '1');
    } catch {
      // ignore
    }
    applyDocumentLocale(locale);
    set({ locale });
  },
  toggleLocale: () => {
    const current = get().locale;
    const next: AppLocale = current === 'id' ? 'en' : current === 'en' ? 'ar' : 'id';
    get().setLocale(next);
  },
  detectLocaleFromIP: async () => {
    try {
      if (localStorage.getItem(LANG_MANUAL_KEY) === '1') {
        return;
      }
    } catch {
      // ignore storage errors
    }

    try {
      const res = await api.get<ApiEnvelope<{ default_locale: AppLocale }>>('/public/locale');
      const detected = res.data?.data?.default_locale;
      if (isValidLocale(detected)) {
        try {
          localStorage.setItem(LANG_STORAGE_KEY, detected);
        } catch {
          // ignore
        }
        applyDocumentLocale(detected);
        set({ locale: detected });
      }
    } catch {
      // silently ignore errors in offline/test mode
    }
  },
}));
