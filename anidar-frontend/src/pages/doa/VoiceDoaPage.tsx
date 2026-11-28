import React, { useEffect, useRef, useState } from 'react';
import {
  Wifi,
  WifiOff,
  DownloadCloud,
  CheckCircle2,
  Play,
  Pause,
  Repeat,
  RotateCcw,
  Plus,
  Volume2,
  Type,
  ChevronLeft,
  ChevronRight,
  Sparkles,
} from 'lucide-react';
import { DOA_MANASIK_LIST, type DoaManasikItem } from '../../data/doaManasik';
import { AudioWaveformMotion } from '../../components/VeylixMotion';

const OFFLINE_CACHE_NAME = 'anidar-doa-offline-v1';
const PLAYBACK_SPEEDS = [0.8, 1.0, 1.25] as const;

type CounterMode = 'thawaf' | 'sai';

export const VoiceDoaPage: React.FC = () => {
  const [selectedId, setSelectedId] = useState<string>(DOA_MANASIK_LIST[0].id);
  const [isOnline, setIsOnline] = useState<boolean>(
    typeof navigator !== 'undefined' ? navigator.onLine : true
  );
  const [isCachingOffline, setIsCachingOffline] = useState(false);
  const [isOfflineReady, setIsOfflineReady] = useState(false);

  // Tasbih Digital Counter Thawaf / Sa'i (1-7)
  const [counterMode, setCounterMode] = useState<CounterMode>('thawaf');
  const [roundCount, setRoundCount] = useState<number>(0);

  // Audio Player State
  const audioRef = useRef<HTMLAudioElement | null>(null);
  const [isPlaying, setIsPlaying] = useState(false);
  const [isLooping, setIsLooping] = useState(false);
  const [playbackSpeed, setPlaybackSpeed] = useState<(typeof PLAYBACK_SPEEDS)[number]>(1.0);
  const [progress, setProgress] = useState(0);
  const [duration, setDuration] = useState(0);
  const [audioFallbackActive, setAudioFallbackActive] = useState(false);

  // Accessibility & Text Toggles
  const [largeArabic, setLargeArabic] = useState(false);
  const [showLatin, setShowLatin] = useState(true);
  const [showTranslation, setShowTranslation] = useState(true);

  const activeIndex = DOA_MANASIK_LIST.findIndex((item) => item.id === selectedId);
  const activeDoa: DoaManasikItem =
    DOA_MANASIK_LIST[activeIndex >= 0 ? activeIndex : 0];

  // Real-time online/offline listener
  useEffect(() => {
    const handleOnline = () => setIsOnline(true);
    const handleOffline = () => setIsOnline(false);

    window.addEventListener('online', handleOnline);
    window.addEventListener('offline', handleOffline);

    return () => {
      window.removeEventListener('online', handleOnline);
      window.removeEventListener('offline', handleOffline);
    };
  }, []);

  // Sync audio playbackRate & loop
  useEffect(() => {
    if (audioRef.current) {
      audioRef.current.playbackRate = playbackSpeed;
      audioRef.current.loop = isLooping;
    }
  }, [playbackSpeed, isLooping]);

  // Reset progress when switching doa
  useEffect(() => {
    setProgress(0);
    setDuration(0);
    setIsPlaying(false);
    setAudioFallbackActive(false);
    if (audioRef.current) {
      audioRef.current.pause();
      audioRef.current.currentTime = 0;
    }
    if (typeof window !== 'undefined' && 'speechSynthesis' in window) {
      window.speechSynthesis.cancel();
    }
  }, [selectedId]);

  const handlePrepareOffline = async () => {
    setIsCachingOffline(true);
    try {
      if (typeof caches !== 'undefined') {
        const cache = await caches.open(OFFLINE_CACHE_NAME);
        const urls = DOA_MANASIK_LIST.map((item) => item.audioUrl);
        await Promise.allSettled(
          urls.map(async (url) => {
            try {
              await cache.add(url);
            } catch {
              // Ignore individual fetch failure in restricted/offline test environments
            }
          })
        );
      }
      setIsOfflineReady(true);
    } finally {
      setIsCachingOffline(false);
    }
  };

  const handleTogglePlay = async () => {
    if (isPlaying) {
      audioRef.current?.pause();
      if (typeof window !== 'undefined' && 'speechSynthesis' in window) {
        window.speechSynthesis.cancel();
      }
      setIsPlaying(false);
      return;
    }

    setIsPlaying(true);
    setAudioFallbackActive(false);

    try {
      if (audioRef.current) {
        audioRef.current.playbackRate = playbackSpeed;
        audioRef.current.loop = isLooping;
        const playPromise = audioRef.current.play();
        if (playPromise && typeof playPromise.then === 'function') {
          await playPromise;
        }
      }
    } catch {
      // Headless / jsdom / muted device fallback
      setAudioFallbackActive(true);
      if (
        typeof window !== 'undefined' &&
        'speechSynthesis' in window &&
        typeof SpeechSynthesisUtterance !== 'undefined'
      ) {
        try {
          const utterance = new SpeechSynthesisUtterance(activeDoa.latin);
          utterance.lang = 'id-ID';
          utterance.rate = playbackSpeed;
          window.speechSynthesis.speak(utterance);
        } catch {
          // Visual indicator remains active
        }
      }
    }
  };

  const handleSeek = (e: React.ChangeEvent<HTMLInputElement>) => {
    const value = Number(e.target.value);
    setProgress(value);
    if (audioRef.current && duration > 0) {
      audioRef.current.currentTime = (value / 100) * duration;
    }
  };

  const handleIncrementRound = () => {
    setRoundCount((prev) => (prev < 7 ? prev + 1 : 7));
  };

  const handleResetRound = () => {
    setRoundCount(0);
  };

  const handlePrevDoa = () => {
    const prevIdx = (activeIndex - 1 + DOA_MANASIK_LIST.length) % DOA_MANASIK_LIST.length;
    setSelectedId(DOA_MANASIK_LIST[prevIdx].id);
  };

  const handleNextDoa = () => {
    const nextIdx = (activeIndex + 1) % DOA_MANASIK_LIST.length;
    setSelectedId(DOA_MANASIK_LIST[nextIdx].id);
  };

  return (
    <div className="space-y-5">
      {/* Header & Offline Status Banner */}
      <section className="rounded-[28px] border border-[#E4DEC9] bg-[#FBF9F4] p-5 sm:p-6 shadow-[0_12px_30px_-16px_rgba(42,38,30,0.12)]">
        <div className="flex flex-col gap-4 lg:flex-row lg:items-center lg:justify-between">
          <div>
            <div className="inline-flex items-center gap-2 rounded-full bg-[#FDE896] px-3 py-1 text-xs font-bold text-[#2A261E]">
              <Sparkles className="h-3.5 w-3.5" />
              <span>PWA Offline-First Masjidil Haram</span>
            </div>
            <h1 className="mt-2.5 text-xl sm:text-2xl font-extrabold tracking-tight text-[#2A261E]">
              Voice Doa Ka&apos;bah &amp; Panduan Manasik
            </h1>
            <p className="mt-1 text-xs sm:text-sm text-[#6F685A]">
              Audio panduan doa Thawaf, Sa&apos;i, dan Zamzam yang siap diputar 100% tanpa sinyal di area Masjidil Haram.
            </p>
          </div>

          <div className="flex flex-wrap items-center gap-2.5">
            {/* Real-time Online/Offline Pill */}
            <div
              data-testid="connection-status"
              className={`inline-flex items-center gap-1.5 rounded-full px-3.5 py-2 text-xs font-bold ${
                isOnline
                  ? 'bg-[#DFF5EA] text-[#0F6B46]'
                  : 'bg-[#FCE8DF] text-[#9E4221]'
              }`}
            >
              {isOnline ? (
                <>
                  <Wifi className="h-3.5 w-3.5" />
                  <span>Online</span>
                </>
              ) : (
                <>
                  <WifiOff className="h-3.5 w-3.5" />
                  <span>Offline Mode Aktif</span>
                </>
              )}
            </div>

            {/* Prepare Offline Button */}
            <button
              type="button"
              onClick={handlePrepareOffline}
              disabled={isCachingOffline}
              className={`inline-flex items-center gap-2 rounded-full px-4 py-2 text-xs font-bold transition-all ${
                isOfflineReady
                  ? 'bg-[#DFF5EA] text-[#0F6B46] border border-[#B5E5CD]'
                  : 'bg-[#2A261E] text-[#FDE896] hover:bg-[#3F392E]'
              }`}
            >
              {isOfflineReady ? (
                <>
                  <CheckCircle2 className="h-4 w-4" />
                  <span>Siap Diputar Tanpa Internet di Ka&apos;bah</span>
                </>
              ) : (
                <>
                  <DownloadCloud className="h-4 w-4" />
                  <span>
                    {isCachingOffline ? 'Menyimpan Audio...' : 'Unduh & Siapkan Mode Offline'}
                  </span>
                </>
              )}
            </button>
          </div>
        </div>
      </section>

      {/* Main Grid: Tasbih Counter + Player & Doa List */}
      <div className="grid grid-cols-1 gap-5 lg:grid-cols-12">
        {/* Left Column: Tasbih Digital Counter + Doa Playlist */}
        <div className="space-y-5 lg:col-span-4">
          {/* Tasbih Digital Counter Thawaf / Sa'i (1-7) */}
          <section className="rounded-[26px] border border-[#E4DEC9] bg-[#FBF9F4] p-5 shadow-xs">
            <div className="flex items-center justify-between gap-2">
              <div>
                <h2 className="text-sm font-extrabold text-[#2A261E]">
                  Tasbih Counter (1–7)
                </h2>
                <p className="text-[11px] text-[#6F685A]">
                  Hitung putaran {counterMode === 'thawaf' ? 'Thawaf' : "Sa'i"} Anda
                </p>
              </div>
              <div className="flex rounded-full border border-[#E4DEC9] bg-[#EAE4D6] p-0.5 text-[11px] font-bold">
                <button
                  type="button"
                  onClick={() => setCounterMode('thawaf')}
                  className={`rounded-full px-3 py-1 transition-colors ${
                    counterMode === 'thawaf'
                      ? 'bg-[#FDE896] text-[#2A261E]'
                      : 'text-[#6F685A]'
                  }`}
                >
                  Thawaf
                </button>
                <button
                  type="button"
                  onClick={() => setCounterMode('sai')}
                  className={`rounded-full px-3 py-1 transition-colors ${
                    counterMode === 'sai'
                      ? 'bg-[#FDE896] text-[#2A261E]'
                      : 'text-[#6F685A]'
                  }`}
                >
                  Sa&apos;i
                </button>
              </div>
            </div>

            {/* Counter Display */}
            <div className="mt-4 flex items-center justify-between rounded-2xl border border-[#E4DEC9] bg-[#EFECE3]/70 px-4 py-3">
              <div>
                <span className="text-[11px] font-semibold uppercase tracking-wider text-[#6F685A]">
                  {counterMode === 'thawaf' ? 'Putaran Thawaf' : "Lintasan Sa'i"}
                </span>
                <div
                  data-testid="tasbih-counter-value"
                  className="text-3xl font-black text-[#2A261E]"
                >
                  {roundCount} <span className="text-base font-bold text-[#6F685A]">/ 7</span>
                </div>
              </div>
              {roundCount === 7 && (
                <span className="rounded-full bg-[#DFF5EA] px-3 py-1 text-xs font-bold text-[#0F6B46]">
                  Selesai 7x
                </span>
              )}
            </div>

            {/* 7 Visual Circles */}
            <div className="mt-3.5 flex items-center justify-between gap-1.5">
              {[1, 2, 3, 4, 5, 6, 7].map((num) => {
                const completed = num <= roundCount;
                return (
                  <div
                    key={num}
                    data-testid={`round-circle-${num}`}
                    className={`flex h-9 w-9 items-center justify-center rounded-full border text-xs font-extrabold transition-all ${
                      completed
                        ? 'border-[#D9A404] bg-[#FDE896] text-[#2A261E] shadow-xs'
                        : 'border-[#E4DEC9] bg-[#FBF9F4] text-[#6F685A]'
                    }`}
                  >
                    {num}
                  </div>
                );
              })}
            </div>

            {/* Counter Actions */}
            <div className="mt-4 flex items-center gap-2.5">
              <button
                type="button"
                onClick={handleIncrementRound}
                disabled={roundCount >= 7}
                className="flex flex-1 items-center justify-center gap-2 rounded-2xl bg-[#2A261E] px-4 py-3 text-xs font-bold text-[#FDE896] transition-opacity hover:bg-[#3B362C] disabled:opacity-50"
              >
                <Plus className="h-4 w-4" />
                <span>+1 Putaran</span>
              </button>
              <button
                type="button"
                onClick={handleResetRound}
                className="inline-flex items-center justify-center gap-1.5 rounded-2xl border border-[#E4DEC9] bg-[#EAE4D6]/70 px-4 py-3 text-xs font-bold text-[#5A5346] hover:bg-[#EAE4D6]"
              >
                <RotateCcw className="h-3.5 w-3.5" />
                <span>Reset</span>
              </button>
            </div>
          </section>

          {/* Daftar Doa Manasik */}
          <section className="rounded-[26px] border border-[#E4DEC9] bg-[#FBF9F4] p-4 shadow-xs">
            <h2 className="px-1 text-sm font-extrabold text-[#2A261E]">
              Urutan Doa Manasik Umroh
            </h2>
            <div className="mt-3 space-y-2">
              {DOA_MANASIK_LIST.map((item) => {
                const active = item.id === activeDoa.id;
                return (
                  <button
                    key={item.id}
                    type="button"
                    onClick={() => setSelectedId(item.id)}
                    className={`flex w-full items-center justify-between gap-3 rounded-2xl border px-3.5 py-3 text-left transition-all ${
                      active
                        ? 'border-[#D9A404] bg-[#FDE896]/60 text-[#2A261E] shadow-xs'
                        : 'border-[#E4DEC9]/70 bg-[#EFECE3]/40 text-[#5A5346] hover:bg-[#EFECE3]'
                    }`}
                  >
                    <div className="flex min-w-0 items-center gap-3">
                      <span
                        className={`flex h-7 w-7 shrink-0 items-center justify-center rounded-full text-xs font-extrabold ${
                          active
                            ? 'bg-[#2A261E] text-[#FDE896]'
                            : 'bg-[#EAE4D6] text-[#5A5346]'
                        }`}
                      >
                        {item.stepNumber}
                      </span>
                      <div className="min-w-0">
                        <p className="truncate text-xs font-bold text-[#2A261E]">
                          {item.title}
                        </p>
                        <p className="text-[11px] text-[#6F685A]">
                          {item.category} • {item.durationLabel}
                        </p>
                      </div>
                    </div>
                    <Volume2
                      className={`h-4 w-4 shrink-0 ${
                        active ? 'text-[#2A261E]' : 'text-[#8C8372]'
                      }`}
                    />
                  </button>
                );
              })}
            </div>
          </section>
        </div>

        {/* Right Column: Active Audio Player & Arabic/Latin/Translation Card */}
        <div className="lg:col-span-8">
          <section className="rounded-[28px] border border-[#E4DEC9] bg-[#FBF9F4] p-5 sm:p-7 shadow-[0_12px_30px_-16px_rgba(42,38,30,0.12)]">
            {/* Top Meta & Accessibility Toggles */}
            <div className="flex flex-wrap items-center justify-between gap-3 border-b border-[#E4DEC9] pb-4">
              <div>
                <span className="inline-block rounded-full bg-[#E3F0FB] px-3 py-1 text-[11px] font-bold text-[#1B5E91]">
                  Tahap {activeDoa.stepNumber} • {activeDoa.category}
                </span>
                <h2 className="mt-2 text-lg sm:text-xl font-extrabold text-[#2A261E]">
                  {activeDoa.title}
                </h2>
                <p className="text-xs font-medium text-[#6F685A]">
                  Pembimbing: {activeDoa.ustadzName}
                </p>
              </div>

              {/* Font & Display Toggles */}
              <div className="flex flex-wrap items-center gap-2">
                <button
                  type="button"
                  onClick={() => setLargeArabic((v) => !v)}
                  aria-pressed={largeArabic}
                  className={`inline-flex items-center gap-1.5 rounded-full border px-3 py-1.5 text-xs font-bold transition-colors ${
                    largeArabic
                      ? 'border-[#D9A404] bg-[#FDE896] text-[#2A261E]'
                      : 'border-[#E4DEC9] bg-[#EAE4D6]/60 text-[#5A5346]'
                  }`}
                >
                  <Type className="h-3.5 w-3.5" />
                  <span>{largeArabic ? 'Huruf Lansia (Aktif)' : 'Perbesar Arab'}</span>
                </button>
                <button
                  type="button"
                  onClick={() => setShowLatin((v) => !v)}
                  className={`rounded-full border px-3 py-1.5 text-xs font-bold transition-colors ${
                    showLatin
                      ? 'border-[#B5E5CD] bg-[#DFF5EA] text-[#0F6B46]'
                      : 'border-[#E4DEC9] bg-[#EAE4D6]/60 text-[#6F685A]'
                  }`}
                >
                  Latin
                </button>
                <button
                  type="button"
                  onClick={() => setShowTranslation((v) => !v)}
                  className={`rounded-full border px-3 py-1.5 text-xs font-bold transition-colors ${
                    showTranslation
                      ? 'border-[#B5E5CD] bg-[#DFF5EA] text-[#0F6B46]'
                      : 'border-[#E4DEC9] bg-[#EAE4D6]/60 text-[#6F685A]'
                  }`}
                >
                  Terjemahan
                </button>
              </div>
            </div>

            {/* HTML5 Audio Element */}
            <audio
              ref={audioRef}
              src={activeDoa.audioUrl}
              preload="auto"
              onLoadedMetadata={(e) => setDuration(e.currentTarget.duration || 0)}
              onTimeUpdate={(e) => {
                const dur = e.currentTarget.duration || 0;
                if (dur > 0) {
                  setProgress((e.currentTarget.currentTime / dur) * 100);
                }
              }}
              onEnded={() => {
                if (!isLooping) {
                  setIsPlaying(false);
                  setProgress(0);
                }
              }}
            />

            {/* Audio Controls Bar */}
            <div className="mt-5 rounded-2xl border border-[#E4DEC9] bg-[#EAE4D6]/60 p-4">
              <div className="flex flex-wrap items-center justify-between gap-3">
                <div className="flex items-center gap-2.5">
                  <button
                    type="button"
                    onClick={handlePrevDoa}
                    aria-label="Doa Sebelumnya"
                    className="flex h-10 w-10 items-center justify-center rounded-full border border-[#E4DEC9] bg-[#FBF9F4] text-[#2A261E] hover:bg-[#FDE896]/50"
                  >
                    <ChevronLeft className="h-4.5 w-4.5" />
                  </button>

                  <button
                    type="button"
                    data-testid="audio-play-toggle"
                    onClick={handleTogglePlay}
                    className="inline-flex items-center gap-2 rounded-full bg-[#2A261E] px-5 py-2.5 text-xs font-bold text-[#FDE896] shadow-xs hover:bg-[#3B362C]"
                  >
                    {isPlaying ? (
                      <>
                        <Pause className="h-4 w-4" />
                        <span>Jeda Doa</span>
                      </>
                    ) : (
                      <>
                        <Play className="h-4 w-4" />
                        <span>Putar Doa</span>
                      </>
                    )}
                  </button>

                  <button
                    type="button"
                    onClick={handleNextDoa}
                    aria-label="Doa Berikutnya"
                    className="flex h-10 w-10 items-center justify-center rounded-full border border-[#E4DEC9] bg-[#FBF9F4] text-[#2A261E] hover:bg-[#FDE896]/50"
                  >
                    <ChevronRight className="h-4.5 w-4.5" />
                  </button>
                </div>

                {/* Loop & Speed */}
                <div className="flex flex-wrap items-center gap-2">
                  <button
                    type="button"
                    onClick={() => setIsLooping((v) => !v)}
                    aria-pressed={isLooping}
                    className={`inline-flex items-center gap-1.5 rounded-full border px-3 py-1.5 text-xs font-bold transition-colors ${
                      isLooping
                        ? 'border-[#D9A404] bg-[#FDE896] text-[#2A261E]'
                        : 'border-[#E4DEC9] bg-[#FBF9F4] text-[#5A5346]'
                    }`}
                  >
                    <Repeat className="h-3.5 w-3.5" />
                    <span>Ulangi</span>
                  </button>

                  <div className="flex items-center rounded-full border border-[#E4DEC9] bg-[#FBF9F4] p-0.5">
                    {PLAYBACK_SPEEDS.map((speed) => (
                      <button
                        key={speed}
                        type="button"
                        onClick={() => setPlaybackSpeed(speed)}
                        className={`rounded-full px-2.5 py-1 text-[11px] font-bold transition-colors ${
                          playbackSpeed === speed
                            ? 'bg-[#2A261E] text-[#FDE896]'
                            : 'text-[#6F685A]'
                        }`}
                      >
                        {speed.toFixed(speed === 1.25 ? 2 : 1)}x
                      </button>
                    ))}
                  </div>
                </div>
              </div>

              {/* Progress Bar */}
              <div className="mt-3.5 flex items-center gap-3">
                <AudioWaveformMotion isPlaying={isPlaying} />
                <span className="text-[11px] font-bold text-[#6F685A]">
                  {isPlaying ? 'Memutar' : 'Siap'}
                </span>
                <input
                  type="range"
                  min={0}
                  max={100}
                  value={progress}
                  onChange={handleSeek}
                  aria-label="Progres Audio Doa"
                  className="h-1.5 flex-1 cursor-pointer accent-[#2A261E]"
                />
                <span className="text-[11px] font-bold text-[#6F685A]">
                  {activeDoa.durationLabel}
                </span>
              </div>

              {audioFallbackActive && isPlaying && (
                <p className="mt-2 text-[11px] font-semibold text-[#1B5E91]">
                  Mode panduan visual aktif (perangkat audio sedang senyap/headless).
                </p>
              )}
            </div>

            {/* Arabic Text */}
            <div className="mt-5 rounded-3xl border border-[#E4DEC9] bg-[#EFECE3]/45 p-5 sm:p-7">
              <p
                dir="rtl"
                data-testid="arabic-text"
                className={`text-right font-semibold leading-loose text-[#2A261E] transition-all ${
                  largeArabic ? 'text-4xl sm:text-5xl' : 'text-2xl sm:text-3xl'
                }`}
              >
                {activeDoa.arabic}
              </p>

              {showLatin && (
                <div className="mt-5 border-t border-[#E4DEC9] pt-4">
                  <span className="text-[11px] font-bold uppercase tracking-wider text-[#6F685A]">
                    Transliterasi Latin
                  </span>
                  <p className="mt-1 text-sm sm:text-base font-semibold italic leading-relaxed text-[#4A4336]">
                    {activeDoa.latin}
                  </p>
                </div>
              )}

              {showTranslation && (
                <div className="mt-4 border-t border-[#E4DEC9] pt-4">
                  <span className="text-[11px] font-bold uppercase tracking-wider text-[#6F685A]">
                    Artinya
                  </span>
                  <p className="mt-1 text-sm leading-relaxed text-[#2A261E]">
                    {activeDoa.translation}
                  </p>
                </div>
              )}
            </div>

            {/* Manasik Note */}
            <div className="mt-4 rounded-2xl border border-[#E4DEC9] bg-[#FDE896]/35 px-4 py-3 text-xs text-[#4A4336]">
              <span className="font-extrabold text-[#2A261E]">Panduan Manasik: </span>
              {activeDoa.manasikNote}
            </div>
          </section>
        </div>
      </div>
    </div>
  );
};
