import React, { useEffect, useState } from 'react';
import { Crown, Flame, ListOrdered, RefreshCw, Trophy, Users } from 'lucide-react';
import { api } from '../../lib/api';
import { pickLocale, useLangStore } from '../../store/langStore';
import { RankBadge } from '../../components/VeylixBadges';
import type { ApiEnvelope, LeaderboardEntry, LeaderboardResponse } from '../../types/api';

type LeaderboardTab = 'top_sponsors' | 'top_leg_agents' | 'top_generasi';

export const LeaderboardPage: React.FC = () => {
  const { locale } = useLangStore();
  const [activeTab, setActiveTab] = useState<LeaderboardTab>('top_sponsors');
  const [data, setData] = useState<LeaderboardResponse | null>(null);
  const [loading, setLoading] = useState(false);

  const loadLeaderboard = async () => {
    setLoading(true);
    try {
      const res = await api.get<ApiEnvelope<LeaderboardResponse>>('/agents/leaderboard');
      if (res.data?.data) {
        setData(res.data.data);
      }
    } catch {
      // Keep graceful empty state
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadLeaderboard();
  }, []);

  const currentList: LeaderboardEntry[] =
    activeTab === 'top_sponsors'
      ? data?.top_sponsors ?? []
      : activeTab === 'top_leg_agents'
      ? data?.top_leg_agents ?? []
      : data?.top_generasi ?? [];

  const leader = currentList[0] ?? null;
  const restList = currentList.slice(1);

  const formatAchievement = (entry: LeaderboardEntry): string => {
    if (activeTab === 'top_sponsors') {
      return `${entry.direct_sponsors_count} ${pickLocale(locale, 'Sponsor Langsung', 'Direct Sponsors', 'إحالة مباشرة')}`;
    }
    if (activeTab === 'top_leg_agents') {
      return `${entry.total_leg_agents} ${pickLocale(locale, 'Agen Leg', 'Leg Agents', 'وكيل في الشبكة')}`;
    }
    return `${entry.max_generation} ${pickLocale(locale, 'Generasi', 'Generations', 'جيل')}`;
  };

  const tabTitle =
    activeTab === 'top_sponsors'
      ? pickLocale(locale, 'Top Sponsor Langsung', 'Top Direct Sponsors', 'أفضل الراعين المباشرين')
      : activeTab === 'top_leg_agents'
      ? pickLocale(locale, 'Top Pengembangan Agen Leg', 'Top Leg Development', 'أفضل تطوير للشبكة')
      : pickLocale(locale, 'Top Generasi', 'Top Generations', 'أعلى الأجيال');

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex flex-col items-center justify-between gap-4 sm:flex-row">
        <div className="flex items-center gap-3">
          <div className="flex h-11 w-11 items-center justify-center rounded-2xl bg-[#FDF2C5] text-[#D9A404]">
            <Trophy className="h-6 w-6" />
          </div>
          <div>
            <h1 className="text-2xl font-extrabold tracking-tight text-[#2A261E]">
              Leader Board
            </h1>
            <p className="text-xs text-[#6F685A]">
              {pickLocale(
                locale,
                'Peringkat Mitra berdasarkan Sponsor Langsung, Pengembangan Agen Leg, dan Kedalaman Generasi.',
                'Partner rankings by Direct Sponsors, Leg Agent Development, and Generation Depth.',
                'تصنيف الشركاء حسب الإحالات المباشرة وتطوير الوكلاء وعمق الأجيال.'
              )}
            </p>
          </div>
        </div>
        <button
          type="button"
          onClick={loadLeaderboard}
          disabled={loading}
          className="inline-flex items-center gap-1.5 rounded-full border border-[#E4DEC9] bg-white px-4 py-2 text-xs font-bold text-[#2A261E] hover:bg-[#FAF7EE] disabled:opacity-50"
        >
          <RefreshCw className={`h-3.5 w-3.5 ${loading ? 'animate-spin' : ''}`} />
          <span>{pickLocale(locale, 'Muat Ulang', 'Refresh', 'تحديث')}</span>
        </button>
      </div>

      {/* Category Pill Tabs */}
      <div className="flex justify-center">
        <div className="inline-flex flex-wrap items-center gap-1.5 rounded-full border border-[#E4DEC9] bg-white p-1.5 shadow-xs">
          <button
            type="button"
            onClick={() => setActiveTab('top_sponsors')}
            className={`rounded-full px-4 py-2 text-xs font-bold transition-colors ${
              activeTab === 'top_sponsors'
                ? 'bg-[#2A261E] text-[#FDE896] shadow-xs'
                : 'text-[#6F685A] hover:text-[#2A261E]'
            }`}
          >
            TOP SPONSOR
          </button>
          <button
            type="button"
            onClick={() => setActiveTab('top_leg_agents')}
            className={`rounded-full px-4 py-2 text-xs font-bold transition-colors ${
              activeTab === 'top_leg_agents'
                ? 'bg-[#2A261E] text-[#FDE896] shadow-xs'
                : 'text-[#6F685A] hover:text-[#2A261E]'
            }`}
          >
            TOP PENGEMBANGAN LEG
          </button>
          <button
            type="button"
            onClick={() => setActiveTab('top_generasi')}
            className={`rounded-full px-4 py-2 text-xs font-bold transition-colors ${
              activeTab === 'top_generasi'
                ? 'bg-[#2A261E] text-[#FDE896] shadow-xs'
                : 'text-[#6F685A] hover:text-[#2A261E]'
            }`}
          >
            TOP GENERASI
          </button>
        </div>
      </div>

      {/* #1 Winner Spotlight Card */}
      {leader && (
        <div className="mx-auto max-w-md rounded-3xl border-2 border-[#F5C542] bg-gradient-to-b from-[#FFFDF3] to-[#FFF7D6] p-6 text-center shadow-sm">
          <div className="mx-auto flex h-14 w-14 items-center justify-center rounded-full bg-white shadow-xs">
            <Crown className="h-7 w-7 text-[#E09F00]" />
          </div>
          <h2 className="mt-3 text-lg font-extrabold text-[#2A261E]">{leader.name}</h2>
          <p className="font-mono text-xs text-[#6F685A]">{leader.referral_code}</p>
          <div className="mt-2 flex items-center justify-center gap-2">
            <RankBadge rank={leader.rank_code} />
          </div>
          <div className="mt-4 inline-flex w-full items-center justify-center gap-1.5 rounded-full bg-[#F5B301] px-4 py-2 text-xs font-extrabold text-[#2A261E] shadow-xs">
            <Flame className="h-4 w-4 text-[#9E4221]" />
            <span>{formatAchievement(leader)}</span>
          </div>
          <p className="mt-2.5 text-[11px] text-[#6F685A]">
            <Users className="mr-1 inline h-3 w-3" />
            {leader.direct_sponsors_count} Sponsor Langsung • {leader.total_leg_agents} Total Agen Leg • {leader.max_generation} Generasi
          </p>
        </div>
      )}

      {/* Full Rankings Table */}
      <section className="veylix-card p-6">
        <div className="flex items-center gap-2">
          <ListOrdered className="h-4 w-4 text-[#5A3A99]" />
          <div>
            <h3 className="text-base font-extrabold text-[#2A261E]">
              {pickLocale(locale, 'Peringkat Lengkap', 'Full Rankings', 'الترتيب الكامل')}
            </h3>
            <p className="text-xs text-[#6F685A]">
              {pickLocale(locale, 'Kategori:', 'Category:', 'الفئة:')} {tabTitle}
            </p>
          </div>
        </div>

        {currentList.length === 0 ? (
          <p className="py-8 text-center text-xs text-[#6F685A]">
            {loading
              ? pickLocale(locale, 'Memuat leaderboard...', 'Loading leaderboard...', 'جارٍ التحميل...')
              : pickLocale(locale, 'Belum ada data peringkat.', 'No ranking data yet.', 'لا توجد بيانات بعد.')}
          </p>
        ) : (
          <div className="mt-4 overflow-x-auto">
            <table className="w-full text-left text-xs">
              <thead>
                <tr className="border-b border-[#E4DEC9] text-[#6F685A]">
                  <th className="py-2.5 pr-3 font-semibold">POSISI</th>
                  <th className="py-2.5 pr-3 font-semibold">PESERTA</th>
                  <th className="py-2.5 pr-3 font-semibold">SPONSOR LANGSUNG</th>
                  <th className="py-2.5 pr-3 font-semibold">PENGEMBANGAN LEG</th>
                  <th className="py-2.5 text-right font-semibold">PENCAPAIAN</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-[#F3EFE4]">
                {(restList.length > 0 ? restList : currentList).map((entry, idx) => {
                  const position = restList.length > 0 ? idx + 2 : idx + 1;
                  return (
                    <tr key={entry.agent_id} className="hover:bg-[#FAF7EE]">
                      <td className="py-3 pr-3 font-bold text-[#6F685A]">{position}</td>
                      <td className="py-3 pr-3">
                        <p className="font-bold text-[#2A261E]">{entry.name}</p>
                        <p className="font-mono text-[11px] text-[#6F685A]">
                          ID: {entry.referral_code}
                        </p>
                      </td>
                      <td className="py-3 pr-3 font-semibold text-[#2A261E]">
                        {entry.direct_sponsors_count} Mitra
                      </td>
                      <td className="py-3 pr-3 font-semibold text-[#0F6B46]">
                        {entry.total_leg_agents} Agen
                      </td>
                      <td className="py-3 text-right font-extrabold text-[#2A261E]">
                        {formatAchievement(entry)}
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        )}
      </section>
    </div>
  );
};
