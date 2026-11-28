import React from 'react';
import { Award, Lock, CheckCircle2, Sparkles } from 'lucide-react';

type BadgeTone = 'mint' | 'ice' | 'lavender' | 'peach' | 'amber';

const TONE_CLASSES: Record<BadgeTone, string> = {
  mint: 'bg-[#DFF5EA] text-[#0F6B46] border-[#BCEAD3]',
  ice: 'bg-[#E3F0FB] text-[#1B5E91] border-[#C5E0F6]',
  lavender: 'bg-[#EEE7FB] text-[#5A3A99] border-[#D8C8F5]',
  peach: 'bg-[#FCE8DF] text-[#9E4221] border-[#F6CCB9]',
  amber: 'bg-[#FDF2C5] text-[#8A6100] border-[#F5DF8A]',
};

export const PastelBadge: React.FC<{
  tone?: BadgeTone;
  children: React.ReactNode;
  className?: string;
}> = ({ tone = 'amber', children, className = '' }) => (
  <span
    className={`inline-flex items-center gap-1.5 rounded-full border px-3 py-1 text-xs font-semibold ${TONE_CLASSES[tone]} ${className}`}
  >
    {children}
  </span>
);

export const KabahBadge: React.FC<{
  hasCompletedUmrah: boolean;
  compact?: boolean;
}> = ({ hasCompletedUmrah, compact = false }) => {
  if (hasCompletedUmrah) {
    return (
      <span
        data-testid="kabah-badge-active"
        className="kabah-shimmer inline-flex items-center gap-1.5 rounded-full border border-[#D9A404]/40 bg-gradient-to-r from-[#FDE896] via-[#FDF2C5] to-[#DFF5EA] px-3 py-1 text-xs font-bold text-[#2A261E] shadow-xs"
      >
        <Award className="h-3.5 w-3.5 text-[#8A6100]" />
        {compact ? "Ka'bah Emas" : "Badge Ka'bah Emas • Alumni Umroh"}
        <CheckCircle2 className="h-3.5 w-3.5 text-[#0F6B46]" />
      </span>
    );
  }

  return (
    <span
      data-testid="kabah-badge-locked"
      className="inline-flex items-center gap-1.5 rounded-full border border-[#E4DEC9] bg-[#EAE4D6] px-3 py-1 text-xs font-semibold text-[#6F685A]"
    >
      <Lock className="h-3.5 w-3.5 text-[#9E4221]" />
      {compact ? 'Belum Umroh' : "Badge Ka'bah Terkunci • Konversi Tabungan"}
    </span>
  );
};

export const RankBadge: React.FC<{ rank: string }> = ({ rank }) => (
  <PastelBadge tone="lavender">
    <Sparkles className="h-3 w-3" />
    <span>{rank || 'CNPB'}</span>
  </PastelBadge>
);
