import { create } from 'zustand';

export type AppLocale = 'id' | 'en';

const LANG_STORAGE_KEY = 'anidar_locale';

function getInitialLocale(): AppLocale {
  try {
    const saved = localStorage.getItem(LANG_STORAGE_KEY);
    if (saved === 'en' || saved === 'id') return saved;
  } catch {
    // ignore storage errors in test environments
  }
  return 'id';
}

interface LangState {
  locale: AppLocale;
  setLocale: (locale: AppLocale) => void;
  toggleLocale: () => void;
}

export const useLangStore = create<LangState>((set, get) => ({
  locale: getInitialLocale(),
  setLocale: (locale) => {
    try {
      localStorage.setItem(LANG_STORAGE_KEY, locale);
    } catch {
      // ignore
    }
    set({ locale });
  },
  toggleLocale: () => {
    const next: AppLocale = get().locale === 'id' ? 'en' : 'id';
    get().setLocale(next);
  },
}));
