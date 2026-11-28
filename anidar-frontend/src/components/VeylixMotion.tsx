import React, { useEffect, useState } from 'react';
import { motion } from 'framer-motion';
import { formatIDR } from '../lib/format';

/**
 * AnimatedIDR — smooth count-up currency display for dashboard & wallet balances.
 */
export const AnimatedIDR: React.FC<{ value: number; className?: string }> = ({
  value,
  className,
}) => {
  const [displayValue, setDisplayValue] = useState(value);

  useEffect(() => {
    const prefersReduced =
      typeof window !== 'undefined' &&
      typeof window.matchMedia === 'function' &&
      window.matchMedia('(prefers-reduced-motion: reduce)').matches;

    if (prefersReduced || value === 0 || typeof requestAnimationFrame === 'undefined') {
      setDisplayValue(value);
      return;
    }

    const startValue = 0;
    const duration = 520;
    let startTime: number | null = null;
    let rafId = 0;

    const tick = (now: number) => {
      if (startTime === null) startTime = now;
      const elapsed = now - startTime;
      const progress = Math.min(1, elapsed / duration);
      // Ease-out cubic
      const eased = 1 - Math.pow(1 - progress, 3);
      setDisplayValue(Math.round(startValue + (value - startValue) * eased));
      if (progress < 1) {
        rafId = requestAnimationFrame(tick);
      }
    };

    rafId = requestAnimationFrame(tick);
    return () => cancelAnimationFrame(rafId);
  }, [value]);

  return <span className={className}>{formatIDR(displayValue)}</span>;
};

/**
 * SuccessMotionSeal — lightweight SVG + Framer Motion animated seal for invoices & confirmations.
 */
export const SuccessMotionSeal: React.FC<{ size?: number }> = ({ size = 40 }) => (
  <motion.div
    initial={{ scale: 0.65, opacity: 0 }}
    animate={{ scale: 1, opacity: 1 }}
    transition={{ type: 'spring', stiffness: 360, damping: 22 }}
    className="relative inline-flex shrink-0 items-center justify-center"
    style={{ width: size, height: size }}
  >
    <motion.span
      initial={{ scale: 0.8, opacity: 0.7 }}
      animate={{ scale: 1.35, opacity: 0 }}
      transition={{ duration: 1.1, repeat: Infinity, repeatDelay: 1.4, ease: 'easeOut' }}
      className="absolute inset-0 rounded-full bg-[#0F6B46]/20"
    />
    <svg
      viewBox="0 0 40 40"
      width={size}
      height={size}
      className="relative drop-shadow-xs"
      aria-hidden="true"
    >
      <circle cx="20" cy="20" r="18" fill="#DFF5EA" stroke="#0F6B46" strokeWidth="2" />
      <motion.path
        d="M12.5 20.5 L17.5 25.5 L28 14.5"
        fill="none"
        stroke="#0F6B46"
        strokeWidth="2.8"
        strokeLinecap="round"
        strokeLinejoin="round"
        initial={{ pathLength: 0 }}
        animate={{ pathLength: 1 }}
        transition={{ duration: 0.45, delay: 0.12, ease: 'easeOut' }}
      />
    </svg>
  </motion.div>
);

/**
 * AudioWaveformMotion — animated 5-bar equalizer waveform for Voice Doa Ka'bah audio player.
 */
export const AudioWaveformMotion: React.FC<{ isPlaying: boolean }> = ({ isPlaying }) => {
  const bars = [0.45, 0.9, 0.65, 1, 0.55];
  return (
    <div
      className="inline-flex h-5 items-end gap-0.5 px-1"
      aria-hidden="true"
      title={isPlaying ? 'Audio sedang diputar' : 'Audio dijeda'}
    >
      {bars.map((peak, idx) => (
        <motion.span
          key={idx}
          className="w-1 rounded-full bg-[#0F6B46]"
          animate={
            isPlaying
              ? {
                  height: ['25%', `${Math.round(peak * 100)}%`, '30%'],
                }
              : { height: '25%' }
          }
          transition={
            isPlaying
              ? {
                  duration: 0.65 + idx * 0.09,
                  repeat: Infinity,
                  repeatType: 'reverse',
                  ease: 'easeInOut',
                }
              : { duration: 0.2 }
          }
        />
      ))}
    </div>
  );
};
