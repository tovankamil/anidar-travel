import React, { useState } from 'react';
import { Eye, EyeOff } from 'lucide-react';
import { pickLocale, useLangStore } from '../store/langStore';

export interface PasswordInputProps
  extends Omit<React.InputHTMLAttributes<HTMLInputElement>, 'type'> {
  /** Optional leading icon rendered at the inline-start of the input. */
  startIcon?: React.ReactNode;
}

/**
 * Reusable password input with an accessible eye-icon visibility toggle
 * supporting both LTR and RTL layouts.
 */
export const PasswordInput: React.FC<PasswordInputProps> = ({
  startIcon,
  className = 'veylix-input w-full py-2.5 text-sm',
  ...props
}) => {
  const [visible, setVisible] = useState(false);
  const { locale } = useLangStore();

  const toggleLabel = visible
    ? pickLocale(locale, 'Sembunyikan kata sandi', 'Hide password', 'إخفاء كلمة المرور')
    : pickLocale(locale, 'Tampilkan kata sandi', 'Show password', 'إظهار كلمة المرور');

  const paddingClass = startIcon ? 'ps-10 pe-10' : 'ps-3.5 pe-10';

  return (
    <div className="relative">
      {startIcon && (
        <span className="pointer-events-none absolute start-3.5 top-1/2 -translate-y-1/2 text-[#6F685A]">
          {startIcon}
        </span>
      )}
      <input
        {...props}
        type={visible ? 'text' : 'password'}
        className={`${className} ${paddingClass}`}
      />
      <button
        type="button"
        aria-label={toggleLabel}
        title={toggleLabel}
        onClick={() => setVisible((prev) => !prev)}
        className="absolute end-3 top-1/2 -translate-y-1/2 rounded-md p-1 text-[#6F685A] transition-colors hover:text-[#2A261E] focus:outline-none focus:ring-2 focus:ring-[#2A261E]/20"
      >
        {visible ? <EyeOff className="h-4 w-4" /> : <Eye className="h-4 w-4" />}
      </button>
    </div>
  );
};
