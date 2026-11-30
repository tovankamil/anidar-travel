import React from 'react';
import { Globe } from 'lucide-react';
import { useLangStore, type AppLocale } from '../store/langStore';

interface LanguageSwitcherProps {
  compact?: boolean;
}

const LOCALE_OPTIONS: ReadonlyArray<{ code: AppLocale; label: string; title: string }> = [
  { code: 'id', label: 'ID', title: 'Bahasa Indonesia' },
  { code: 'en', label: 'EN', title: 'English' },
  { code: 'ar', label: 'العربية', title: 'العربية (Arabic)' },
];

export const LanguageSwitcher: React.FC<LanguageSwitcherProps> = ({ compact = false }) => {
  const { locale, setLocale } = useLangStore();

  return (
    <div
      role="group"
      aria-label="Language switcher"
      className={`inline-flex shrink-0 items-center rounded-full border border-[#E4DEC9] bg-[#EFECE3] p-0.5 font-bold ${
        compact ? 'text-[10px]' : 'text-[11px]'
      }`}
    >
      <Globe className={`text-[#8A6100] ${compact ? 'ms-1.5 me-1 h-3 w-3' : 'ms-1.5 me-1 h-3.5 w-3.5'}`} />
      {LOCALE_OPTIONS.map((opt) => {
        const active = locale === opt.code;
        return (
          <button
            key={opt.code}
            type="button"
            title={opt.title}
            aria-pressed={active}
            onClick={() => setLocale(opt.code)}
            className={`rounded-full transition ${
              compact ? 'px-2 py-0.5' : 'px-2.5 py-1'
            } ${
              active
                ? 'bg-[#2A261E] text-[#FDE896] shadow-xs'
                : 'text-[#6F685A] hover:text-[#2A261E]'
            }`}
          >
            {opt.label}
          </button>
        );
      })}
    </div>
  );
};
