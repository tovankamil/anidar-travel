import React, { useEffect, useMemo, useState } from 'react';
import {
  Award,
  GitFork,
  RefreshCw,
  AlertCircle,
  CheckCircle2,
  Search,
  ChevronLeft,
  ChevronRight,
  Eye,
  EyeOff,
  UserCog,
  X,
  Phone,
  CreditCard,
  Users,
  ArrowUpDown,
} from 'lucide-react';
import { api, extractErrorMessage } from '../../lib/api';
import { formatDateTime, formatIDR } from '../../lib/format';
import { KabahBadge, PastelBadge, RankBadge } from '../../components/VeylixBadges';
import type { AgentAdminItem, ApiEnvelope, GenealogyNode } from '../../types/api';

const PAGE_SIZE_OPTIONS = [10, 25, 50, 100, 250] as const;

const RANK_ORDER: Record<string, number> = {
  GM: 6,
  ME: 5,
  M: 4,
  KD: 3,
  PB: 2,
  CNPB: 1,
};

const RANK_OPTIONS = ['CNPB', 'PB', 'KD', 'M', 'ME', 'GM'] as const;

interface FlattenedDownline {
  relativeLevel: number;
  node: GenealogyNode;
}

function flattenDownlinesSorted(root: GenealogyNode): FlattenedDownline[] {
  const result: FlattenedDownline[] = [];

  const traverse = (children: GenealogyNode[] | undefined, level: number) => {
    if (!children || children.length === 0) return;
    const sorted = [...children].sort((a, b) => {
      const rankDiff = (RANK_ORDER[b.rank_code] || 0) - (RANK_ORDER[a.rank_code] || 0);
      if (rankDiff !== 0) return rankDiff;
      return a.name.localeCompare(b.name);
    });
    for (const child of sorted) {
      result.push({ relativeLevel: level, node: child });
      traverse(child.children, level + 1);
    }
  };

  traverse(root.children, 1);

  // Ensure primary sort by relativeLevel ascending, then rank descending
  result.sort((a, b) => {
    if (a.relativeLevel !== b.relativeLevel) {
      return a.relativeLevel - b.relativeLevel;
    }
    const rankDiff = (RANK_ORDER[b.node.rank_code] || 0) - (RANK_ORDER[a.node.rank_code] || 0);
    if (rankDiff !== 0) return rankDiff;
    return a.node.name.localeCompare(b.node.name);
  });

  return result;
}

const TreeNodeItem: React.FC<{
  node: GenealogyNode;
  forceExpandAll?: boolean;
  defaultExpanded?: boolean;
}> = ({ node, forceExpandAll = false, defaultExpanded = false }) => {
  const [expanded, setExpanded] = useState(defaultExpanded);
  const [visibleLimit, setVisibleLimit] = useState(20);
  const isExpanded = forceExpandAll || expanded;
  const children = useMemo(() => {
    if (!node.children) return [];
    return [...node.children].sort(
      (a, b) => (RANK_ORDER[b.rank_code] || 0) - (RANK_ORDER[a.rank_code] || 0)
    );
  }, [node.children]);
  const visibleChildren = children.slice(0, visibleLimit);
  const remainingCount = children.length - visibleChildren.length;

  return (
    <div className="ml-4 border-l-2 border-[#E4DEC9] pl-4 pt-2">
      <div className="flex flex-wrap items-center justify-between gap-2 rounded-2xl border border-[#E4DEC9] bg-white p-3">
        <div className="flex items-center gap-2.5">
          <div className="flex h-8 w-8 items-center justify-center rounded-full bg-[#FDE896] text-xs font-extrabold text-[#2A261E]">
            {node.name.charAt(0).toUpperCase()}
          </div>
          <div>
            <p className="text-xs font-bold text-[#2A261E]">{node.name}</p>
            <p className="font-mono text-[11px] text-[#6F685A]">
              {node.referral_code} • {node.phone || node.email}
            </p>
          </div>
        </div>
        <div className="flex items-center gap-2">
          {children.length > 0 && (
            <button
              type="button"
              onClick={() => setExpanded((prev) => !prev)}
              className="rounded-full border border-[#E4DEC9] bg-[#FBF9F4] px-2.5 py-0.5 text-[10px] font-bold text-[#6F685A]"
            >
              {isExpanded ? 'Tutup' : `Lihat ${children.length} Mitra`}
            </button>
          )}
          <RankBadge rank={node.rank_code} />
          <KabahBadge hasCompletedUmrah={node.has_completed_umrah} compact />
        </div>
      </div>
      {isExpanded && visibleChildren.length > 0 && (
        <div className="mt-1">
          {visibleChildren.map((child) => (
            <TreeNodeItem
              key={child.agent_id}
              node={child}
              forceExpandAll={forceExpandAll}
            />
          ))}
          {remainingCount > 0 && (
            <button
              type="button"
              onClick={() => setVisibleLimit((prev) => prev + 20)}
              className="ml-4 mt-2 rounded-full border border-[#E4DEC9] bg-[#FBF9F4] px-3 py-1 text-[11px] font-bold text-[#2A261E] hover:bg-[#FDE896]"
            >
              Muat +20 Mitra Berikutnya (Tersisa {remainingCount})
            </button>
          )}
        </div>
      )}
    </div>
  );
};

export const GenealogyAdminPage: React.FC = () => {
  const [agents, setAgents] = useState<AgentAdminItem[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [feedback, setFeedback] = useState<string | null>(null);

  // Search, filter, sort & pagination
  const [searchQuery, setSearchQuery] = useState('');
  const [umrahFilter, setUmrahFilter] = useState<'all' | 'alumni' | 'pending' | 'kd'>('all');
  const [sortOrder, setSortOrder] = useState<'default' | 'level_desc' | 'level_asc' | 'downline_desc'>('level_desc');
  const [pageSize, setPageSize] = useState<number>(50);
  const [currentPage, setCurrentPage] = useState(1);
  const [pageInput, setPageInput] = useState('1');

  // Optional hidden tree view (loaded only on demand)
  const [showTree, setShowTree] = useState(false);
  const [expandAllLevels, setExpandAllLevels] = useState(false);
  const [tree, setTree] = useState<GenealogyNode[]>([]);
  const [loadingTree, setLoadingTree] = useState(false);

  // Downline Modal (Level di Bawahnya pada KD / Mitra)
  const [downlineTarget, setDownlineTarget] = useState<AgentAdminItem | null>(null);
  const [downlineRootNode, setDownlineRootNode] = useState<GenealogyNode | null>(null);

  // Direct Sponsor Detail Modal (Daftar Mitra yang Disponsori Langsung G1)
  const [sponsorTarget, setSponsorTarget] = useState<AgentAdminItem | null>(null);
  const [sponsorVisibleLimit, setSponsorVisibleLimit] = useState<number>(50);
  const [loadingDownlines, setLoadingDownlines] = useState(false);
  const [downlineViewMode, setDownlineViewMode] = useState<'table' | 'tree'>('table');
  const [downlineLevelFilter, setDownlineLevelFilter] = useState<'all' | number>('all');
  const [downlineSearch, setDownlineSearch] = useState('');
  const [downlinePage, setDownlinePage] = useState(1);
  const DOWNLINE_PAGE_SIZE = 25;

  // Profile & Edit Modal
  const [editTarget, setEditTarget] = useState<AgentAdminItem | null>(null);
  const [editForm, setEditForm] = useState({
    name: '',
    email: '',
    phone: '',
    rank_code: 'PB',
    nik: '',
    bank_name: '',
    bank_account_number: '',
    bank_account_holder: '',
    status: 'active',
    has_completed_umrah: false,
    new_password: '',
  });
  const [showNewPassword, setShowNewPassword] = useState(false);
  const [savingProfile, setSavingProfile] = useState(false);

  const loadAgents = async () => {
    setLoading(true);
    setError(null);
    try {
      const agentsRes = await api.get<ApiEnvelope<AgentAdminItem[]>>('/admin/agents', {
        timeout: 30000,
      });
      setAgents(Array.isArray(agentsRes.data.data) ? agentsRes.data.data : []);
    } catch (err) {
      setError(extractErrorMessage(err, 'Gagal memuat daftar mitra'));
    } finally {
      setLoading(false);
    }
  };

  const handleToggleTree = async () => {
    const next = !showTree;
    setShowTree(next);
    if (next && tree.length === 0) {
      setLoadingTree(true);
      try {
        const treeRes = await api.get<ApiEnvelope<GenealogyNode[]>>('/admin/genealogy/tree', {
          timeout: 30000,
        });
        setTree(Array.isArray(treeRes.data.data) ? treeRes.data.data : []);
      } catch (err) {
        setError(extractErrorMessage(err, 'Gagal memuat struktur pohon jaringan'));
      } finally {
        setLoadingTree(false);
      }
    }
  };

  useEffect(() => {
    loadAgents();
  }, []);

  const filteredAgents = useMemo(() => {
    const q = searchQuery.trim().toLowerCase();
    const list = agents.filter((ag) => {
      const matchesFilter =
        umrahFilter === 'all' ||
        (umrahFilter === 'alumni' && ag.has_completed_umrah) ||
        (umrahFilter === 'pending' && !ag.has_completed_umrah) ||
        (umrahFilter === 'kd' && ag.rank_code === 'KD');
      const matchesQuery =
        !q ||
        ag.name.toLowerCase().includes(q) ||
        ag.email.toLowerCase().includes(q) ||
        ag.phone.toLowerCase().includes(q) ||
        ag.referral_code.toLowerCase().includes(q) ||
        (ag.nik && ag.nik.toLowerCase().includes(q));
      return matchesFilter && matchesQuery;
    });

    if (sortOrder === 'level_desc') {
      return [...list].sort((a, b) => {
        const diff = (RANK_ORDER[b.rank_code] || 0) - (RANK_ORDER[a.rank_code] || 0);
        if (diff !== 0) return diff;
        return (b.direct_downlines || 0) - (a.direct_downlines || 0);
      });
    }
    if (sortOrder === 'level_asc') {
      return [...list].sort((a, b) => {
        const diff = (RANK_ORDER[a.rank_code] || 0) - (RANK_ORDER[b.rank_code] || 0);
        if (diff !== 0) return diff;
        return a.name.localeCompare(b.name);
      });
    }
    if (sortOrder === 'downline_desc') {
      return [...list].sort((a, b) => (b.direct_downlines || 0) - (a.direct_downlines || 0));
    }
    return list;
  }, [agents, searchQuery, umrahFilter, sortOrder]);

  const totalPages = Math.max(1, Math.ceil(filteredAgents.length / pageSize));
  const safePage = Math.min(currentPage, totalPages);

  const paginatedAgents = useMemo(() => {
    const start = (safePage - 1) * pageSize;
    return filteredAgents.slice(start, start + pageSize);
  }, [filteredAgents, safePage, pageSize]);

  useEffect(() => {
    setCurrentPage(1);
  }, [searchQuery, umrahFilter, sortOrder, pageSize]);

  useEffect(() => {
    setPageInput(String(safePage));
  }, [safePage]);

  const applyManualPage = () => {
    const parsed = parseInt(pageInput, 10);
    if (Number.isNaN(parsed) || parsed < 1) {
      setCurrentPage(1);
      setPageInput('1');
      return;
    }
    const clamped = Math.min(parsed, totalPages);
    setCurrentPage(clamped);
    setPageInput(String(clamped));
  };

  const handleToggleUmrah = async (agentItem: AgentAdminItem) => {
    setError(null);
    setFeedback(null);
    const nextStatus = !agentItem.has_completed_umrah;
    try {
      await api.patch(`/admin/agents/${agentItem.agent_id}/verify-umrah`, {
        has_completed_umrah: nextStatus,
      });
      setFeedback(
        `Badge Ka'bah Emas untuk ${agentItem.name} ${nextStatus ? 'diaktifkan' : 'dinonaktifkan'}.`
      );
      await loadAgents();
    } catch (err) {
      setError(extractErrorMessage(err, "Gagal memperbarui status Badge Ka'bah Emas"));
    }
  };

  const handleOpenDownlines = async (ag: AgentAdminItem) => {
    setDownlineTarget(ag);
    setDownlineRootNode(null);
    setDownlineViewMode('table');
    setDownlineLevelFilter('all');
    setDownlineSearch('');
    setDownlinePage(1);
    setLoadingDownlines(true);
    setError(null);
    try {
      const res = await api.get<ApiEnvelope<GenealogyNode[]>>(
        `/admin/genealogy/tree?root_id=${ag.agent_id}`
      );
      const nodes = Array.isArray(res.data.data) ? res.data.data : [];
      setDownlineRootNode(nodes[0] ?? null);
    } catch (err) {
      setError(extractErrorMessage(err, `Gagal memuat level di bawah ${ag.name}`));
    } finally {
      setLoadingDownlines(false);
    }
  };

  const flattenedDownlines = useMemo(() => {
    if (!downlineRootNode) return [];
    return flattenDownlinesSorted(downlineRootNode);
  }, [downlineRootNode]);

  const levelSummary = useMemo(() => {
    const counts: Record<number, number> = {};
    for (const item of flattenedDownlines) {
      counts[item.relativeLevel] = (counts[item.relativeLevel] || 0) + 1;
    }
    return Object.entries(counts)
      .map(([lvl, count]) => ({ level: Number(lvl), count }))
      .sort((a, b) => a.level - b.level);
  }, [flattenedDownlines]);

  const handleOpenEditProfile = (ag: AgentAdminItem) => {
    setEditTarget(ag);
    setEditForm({
      name: ag.name || '',
      email: ag.email || '',
      phone: ag.phone || '',
      rank_code: ag.rank_code || 'PB',
      nik: ag.nik || '',
      bank_name: ag.bank_name || '',
      bank_account_number: ag.bank_account_number || '',
      bank_account_holder: ag.bank_account_holder || '',
      status: ag.status || 'active',
      has_completed_umrah: Boolean(ag.has_completed_umrah),
      new_password: '',
    });
    setShowNewPassword(false);
  };

  const handleSaveProfile = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!editTarget) return;
    const trimmedPassword = editForm.new_password.trim();
    if (trimmedPassword.length > 0 && trimmedPassword.length < 8) {
      setError('Password baru minimal harus 8 karakter.');
      return;
    }
    setSavingProfile(true);
    setError(null);
    setFeedback(null);
    try {
      const payload = {
        name: editForm.name,
        email: editForm.email,
        phone: editForm.phone,
        rank_code: editForm.rank_code,
        nik: editForm.nik,
        bank_name: editForm.bank_name,
        bank_account_number: editForm.bank_account_number,
        bank_account_holder: editForm.bank_account_holder,
        status: editForm.status,
        has_completed_umrah: editForm.has_completed_umrah,
        ...(trimmedPassword ? { new_password: trimmedPassword } : {}),
      };
      await api.put(`/admin/agents/${editTarget.agent_id}`, payload);
      setFeedback(
        trimmedPassword
          ? `Profil & password baru mitra ${editForm.name} berhasil diperbarui.`
          : `Profil & level mitra ${editForm.name} berhasil diperbarui.`
      );
      setEditTarget(null);
      await loadAgents();
    } catch (err) {
      setError(extractErrorMessage(err, 'Gagal menyimpan perubahan profil mitra'));
    } finally {
      setSavingProfile(false);
    }
  };

  return (
    <div className="space-y-5">
      {/* Header */}
      <section className="veylix-card p-6">
        <div className="flex flex-wrap items-center justify-between gap-4">
          <div>
            <PastelBadge tone="lavender">Super Admin Only</PastelBadge>
            <h1 className="mt-2 text-2xl font-extrabold text-[#2A261E]">
              Manajemen Mitra, Level Jaringan &amp; Profil
            </h1>
            <p className="mt-1 text-sm text-[#6F685A]">
              Kelola profil mitra, urutkan peringkat karir (GM–CNPB), lihat seluruh level di bawah KD, dan aktivasi Badge Ka&apos;bah Emas.
            </p>
          </div>
          <div className="flex flex-wrap items-center gap-2">
            <button
              type="button"
              onClick={handleToggleTree}
              className="inline-flex items-center gap-2 rounded-full border border-[#E4DEC9] bg-[#FBF9F4] px-4 py-2 text-xs font-bold text-[#2A261E] hover:bg-[#EAE4D6]"
            >
              {showTree ? <EyeOff className="h-3.5 w-3.5" /> : <Eye className="h-3.5 w-3.5" />}
              {showTree ? 'Sembunyikan Pohon Global' : 'Lihat Pohon Global'}
            </button>
            <button
              type="button"
              onClick={loadAgents}
              disabled={loading}
              className="inline-flex items-center gap-2 rounded-full border border-[#E4DEC9] bg-white px-4 py-2 text-xs font-bold text-[#2A261E] hover:bg-[#EAE4D6]"
            >
              <RefreshCw className={`h-3.5 w-3.5 ${loading ? 'animate-spin' : ''}`} />
              Refresh
            </button>
          </div>
        </div>

        {error && (
          <div className="mt-4 flex items-center gap-2 rounded-2xl border border-[#F6CCB9] bg-[#FCE8DF] p-3.5 text-xs font-medium text-[#9E4221]">
            <AlertCircle className="h-4 w-4 shrink-0" />
            <span>{error}</span>
          </div>
        )}

        {feedback && (
          <div className="mt-4 flex items-center gap-2 rounded-2xl border border-[#BCEAD3] bg-[#DFF5EA] p-3.5 text-xs font-semibold text-[#0F6B46]">
            <CheckCircle2 className="h-4 w-4 shrink-0" />
            <span>{feedback}</span>
          </div>
        )}
      </section>

      {/* Optional Hidden Global Genealogy Tree */}
      {showTree && (
        <section className="veylix-card p-6">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div className="flex items-center gap-2">
              <GitFork className="h-4.5 w-4.5 text-[#5A3A99]" />
              <h2 className="text-base font-bold text-[#2A261E]">Struktur Pohon Jaringan Global</h2>
            </div>
            <div className="flex items-center gap-2">
              {loadingTree && <span className="text-xs text-[#6F685A]">Memuat pohon...</span>}
              {tree.length > 0 && (
                <button
                  type="button"
                  onClick={() => setExpandAllLevels((prev) => !prev)}
                  className="rounded-full border border-[#E4DEC9] bg-[#FBF9F4] px-3 py-1 text-[11px] font-bold text-[#2A261E] hover:bg-[#FDE896]"
                >
                  {expandAllLevels ? 'Tutup Semua Level' : 'Tampilkan Semua Level'}
                </button>
              )}
            </div>
          </div>

          <div className="mt-4">
            {tree.length === 0 ? (
              <p className="text-xs text-[#6F685A]">
                {loadingTree ? 'Sedang memuat data hierarki...' : 'Belum ada data hierarki jaringan.'}
              </p>
            ) : (
              <div className="-ml-4">
                {tree.map((root) => (
                  <TreeNodeItem
                    key={root.agent_id}
                    node={root}
                    forceExpandAll={expandAllLevels}
                  />
                ))}
              </div>
            )}
          </div>
        </section>
      )}

      {/* Simple Paginated Agent Table + Profile + Downline Viewer */}
      <section className="veylix-card p-6">
        <div className="flex flex-col gap-3 xl:flex-row xl:items-center xl:justify-between">
          <div>
            <h2 className="text-base font-bold text-[#2A261E]">
              Daftar Mitra, Profil &amp; Aktivasi Badge Ka&apos;bah Emas
            </h2>
            <p className="text-xs text-[#6F685A]">
              Total {filteredAgents.length} mitra • Terurut berdasarkan{' '}
              <span className="font-semibold text-[#2A261E]">
                {sortOrder === 'level_desc'
                  ? 'Level Tertinggi (GM → CNPB)'
                  : sortOrder === 'level_asc'
                    ? 'Level Terendah (CNPB → GM)'
                    : sortOrder === 'downline_desc'
                      ? 'Downline Terbanyak'
                      : 'Urutan Pendaftaran'}
              </span>
            </p>
          </div>

          <div className="flex flex-wrap items-center gap-2">
            {/* Filter Status & KD */}
            <div className="flex flex-wrap items-center gap-1 rounded-full border border-[#E4DEC9] bg-[#FBF9F4] p-1">
              {(
                [
                  { key: 'all', label: 'Semua' },
                  { key: 'kd', label: 'Khusus KD' },
                  { key: 'alumni', label: 'Alumni Umroh' },
                  { key: 'pending', label: 'Belum Umroh' },
                ] as const
              ).map((tab) => (
                <button
                  key={tab.key}
                  type="button"
                  onClick={() => setUmrahFilter(tab.key)}
                  className={`rounded-full px-3 py-1 text-[11px] font-bold transition-colors ${
                    umrahFilter === tab.key
                      ? 'bg-[#FDE896] text-[#2A261E]'
                      : 'text-[#6F685A] hover:text-[#2A261E]'
                  }`}
                >
                  {tab.label}
                </button>
              ))}
            </div>

            {/* Sort Level */}
            <label className="inline-flex items-center gap-1.5 rounded-full border border-[#E4DEC9] bg-white px-3 py-1.5 text-[11px] font-bold text-[#2A261E]">
              <ArrowUpDown className="h-3.5 w-3.5 text-[#8A6100]" />
              <select
                aria-label="Urutkan level mitra"
                value={sortOrder}
                onChange={(e) =>
                  setSortOrder(
                    e.target.value as 'default' | 'level_desc' | 'level_asc' | 'downline_desc'
                  )
                }
                className="bg-transparent focus:outline-none"
              >
                <option value="level_desc">Urut Level: Tertinggi (GM → CNPB)</option>
                <option value="level_asc">Urut Level: Terendah (CNPB → GM)</option>
                <option value="downline_desc">Downline Terbanyak</option>
                <option value="default">Urutan Default</option>
              </select>
            </label>

            {/* Search */}
            <div className="relative w-full sm:w-56">
              <Search className="pointer-events-none absolute left-3 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-[#6F685A]" />
              <input
                type="text"
                value={searchQuery}
                onChange={(e) => setSearchQuery(e.target.value)}
                placeholder="Cari nama, HP, NIK, kode..."
                className="veylix-input w-full py-1.5 pl-8 pr-3 text-xs"
              />
            </div>
          </div>
        </div>

        <div className="mt-4 overflow-x-auto">
          <table className="w-full text-left text-xs">
            <thead>
              <tr className="border-b border-[#E4DEC9] text-[#6F685A]">
                <th className="pb-3 font-semibold">Mitra &amp; Kontak</th>
                <th className="pb-3 font-semibold">Profil NIK &amp; Bank</th>
                <th className="pb-3 font-semibold">Referral &amp; Upline</th>
                <th className="pb-3 font-semibold">Level / Downline</th>
                <th className="pb-3 font-semibold">Saldo &amp; Status</th>
                <th className="pb-3 text-right font-semibold">Aksi</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-[#E4DEC9]/60">
              {loading && paginatedAgents.length === 0 ? (
                <tr>
                  <td colSpan={6} className="py-8 text-center text-[#6F685A]">
                    Memuat daftar mitra...
                  </td>
                </tr>
              ) : paginatedAgents.length === 0 ? (
                <tr>
                  <td colSpan={6} className="py-8 text-center text-[#6F685A]">
                    Tidak ada mitra yang cocok dengan pencarian.
                  </td>
                </tr>
              ) : (
                paginatedAgents.map((ag) => (
                  <tr key={ag.agent_id} className="hover:bg-[#FBF9F4]/60">
                    <td className="py-3 pr-3">
                      <p className="font-bold text-[#2A261E]">{ag.name}</p>
                      <p className="text-[11px] text-[#6F685A]">{ag.email}</p>
                      <p className="mt-0.5 inline-flex items-center gap-1 text-[11px] font-medium text-[#5A5346]">
                        <Phone className="h-3 w-3 text-[#8A6100]" />
                        {ag.phone || '-'}
                      </p>
                    </td>
                    <td className="py-3 pr-3">
                      <p className="font-mono text-[11px] font-semibold text-[#2A261E]">
                        NIK: {ag.nik || '-'}
                      </p>
                      <p className="mt-0.5 inline-flex items-center gap-1 text-[11px] text-[#6F685A]">
                        <CreditCard className="h-3 w-3" />
                        {ag.bank_name ? `${ag.bank_name} • ${ag.bank_account_number || '-'}` : 'Belum ada bank'}
                      </p>
                    </td>
                    <td className="py-3 pr-3">
                      <p className="font-mono font-semibold text-[#2A261E]">{ag.referral_code}</p>
                      <p className="mt-0.5 text-[11px] text-[#6F685A]">
                        Upline: {ag.upline_name || 'Root Pusat'}
                      </p>
                    </td>
                    <td className="py-3 pr-3">
                      <div className="flex flex-col items-start gap-1">
                        <RankBadge rank={ag.rank_code} />
                        <button
                          type="button"
                          onClick={() => {
                            setSponsorVisibleLimit(50);
                            setSponsorTarget(ag);
                          }}
                          className="inline-flex items-center gap-1 rounded-full border border-[#E4DEC9] bg-[#FBF9F4] px-2.5 py-0.5 text-[11px] font-semibold text-[#2A261E] hover:bg-[#FDE896] transition-colors"
                          title="Lihat detail mitra yang disponsori langsung"
                        >
                          <Users className="h-3 w-3 text-[#8A6100]" />
                          <span>{ag.direct_downlines} Sponsor Langsung</span>
                          <span className="text-[#8A6100] underline">Detail</span>
                        </button>
                        <span className="text-[10px] font-medium text-[#6F685A]">
                          Pengembangan Leg: <strong className="text-[#2A261E]">{ag.total_leg_agents ?? ag.direct_downlines} Agen</strong>
                        </span>
                      </div>
                    </td>
                    <td className="py-3 pr-3">
                      <p className="font-bold text-[#2A261E]">{formatIDR(ag.wallet_balance)}</p>
                      <div className="mt-1 flex flex-wrap items-center gap-1">
                        <KabahBadge hasCompletedUmrah={ag.has_completed_umrah} compact />
                        <PastelBadge
                          tone={ag.status === 'active' ? 'mint' : 'peach'}
                        >
                          {ag.status}
                        </PastelBadge>
                      </div>
                    </td>
                    <td className="py-3 text-right">
                      <div className="flex flex-wrap items-center justify-end gap-1.5">
                        <button
                          type="button"
                          onClick={() => handleOpenDownlines(ag)}
                          className="inline-flex items-center gap-1 rounded-full border border-[#E4DEC9] bg-white px-3 py-1.5 text-[11px] font-bold text-[#5A3A99] hover:bg-[#EEE7FB]"
                        >
                          <GitFork className="h-3.5 w-3.5" />
                          Level Bawah
                        </button>
                        <button
                          type="button"
                          onClick={() => handleOpenEditProfile(ag)}
                          className="inline-flex items-center gap-1 rounded-full border border-[#E4DEC9] bg-[#FBF9F4] px-3 py-1.5 text-[11px] font-bold text-[#2A261E] hover:bg-[#FDE896]"
                        >
                          <UserCog className="h-3.5 w-3.5" />
                          Profil &amp; Edit
                        </button>
                        <button
                          type="button"
                          onClick={() => handleToggleUmrah(ag)}
                          className={`inline-flex items-center gap-1 rounded-full px-3 py-1.5 text-[11px] font-bold transition-colors ${
                            ag.has_completed_umrah
                              ? 'bg-[#EAE4D6] text-[#6F685A] hover:bg-[#FCE8DF] hover:text-[#9E4221]'
                              : 'bg-[#FDE896] text-[#2A261E] hover:bg-[#f7dc70]'
                          }`}
                        >
                          <Award className="h-3.5 w-3.5" />
                          {ag.has_completed_umrah ? 'Cabut' : 'Ka\'bah'}
                        </button>
                      </div>
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>

        {/* Pagination Bar */}
        {filteredAgents.length > 0 && (
          <div className="mt-4 flex flex-wrap items-center justify-between gap-3 border-t border-[#E4DEC9] pt-4 text-xs">
            <div className="flex flex-wrap items-center gap-3">
              <p className="text-[#6F685A]">
                Menampilkan{' '}
                <span className="font-bold text-[#2A261E]">
                  {(safePage - 1) * pageSize + 1}–{Math.min(safePage * pageSize, filteredAgents.length)}
                </span>{' '}
                dari <span className="font-bold text-[#2A261E]">{filteredAgents.length}</span> mitra
              </p>

              <label className="inline-flex items-center gap-1.5 text-[#6F685A]">
                <span>Tampilkan</span>
                <select
                  aria-label="Jumlah data per halaman"
                  value={pageSize}
                  onChange={(e) => setPageSize(Number(e.target.value))}
                  className="veylix-input rounded-full px-2.5 py-1 text-xs font-bold text-[#2A261E]"
                >
                  {PAGE_SIZE_OPTIONS.map((opt) => (
                    <option key={opt} value={opt}>
                      {opt}
                    </option>
                  ))}
                </select>
                <span>data</span>
              </label>
            </div>

            <div className="flex flex-wrap items-center gap-1.5">
              <button
                type="button"
                onClick={() => setCurrentPage((p) => Math.max(1, p - 1))}
                disabled={safePage <= 1}
                className="inline-flex items-center gap-1 rounded-full border border-[#E4DEC9] bg-white px-3 py-1.5 font-bold text-[#2A261E] disabled:opacity-40"
              >
                <ChevronLeft className="h-3.5 w-3.5" />
                Sebelumnya
              </button>
              <form
                onSubmit={(e) => {
                  e.preventDefault();
                  applyManualPage();
                }}
                className="inline-flex items-center gap-1.5 px-2 font-bold text-[#2A261E]"
              >
                <span>Halaman</span>
                <input
                  type="number"
                  min={1}
                  max={totalPages}
                  aria-label="Nomor halaman"
                  value={pageInput}
                  onChange={(e) => setPageInput(e.target.value)}
                  onBlur={applyManualPage}
                  className="veylix-input w-14 rounded-full px-2 py-1 text-center text-xs font-extrabold text-[#2A261E]"
                />
                <span>/ {totalPages}</span>
              </form>
              <button
                type="button"
                onClick={() => setCurrentPage((p) => Math.min(totalPages, p + 1))}
                disabled={safePage >= totalPages}
                className="inline-flex items-center gap-1 rounded-full border border-[#E4DEC9] bg-white px-3 py-1.5 font-bold text-[#2A261E] disabled:opacity-40"
              >
                Berikutnya
                <ChevronRight className="h-3.5 w-3.5" />
              </button>
            </div>
          </div>
        )}
      </section>

      {/* Modal 1: Level di Bawahnya (khususnya untuk KD / Mitra mana pun, terurut per Level) */}
      {downlineTarget && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4 backdrop-blur-xs">
          <div className="max-h-[90vh] w-full max-w-4xl overflow-y-auto rounded-[28px] border border-[#E4DEC9] bg-[#FBF9F4] p-6 shadow-2xl">
            <div className="flex flex-wrap items-start justify-between gap-3 border-b border-[#E4DEC9] pb-4">
              <div>
                <div className="flex items-center gap-2">
                  <RankBadge rank={downlineTarget.rank_code} />
                  <span className="font-mono text-xs font-bold text-[#6F685A]">
                    {downlineTarget.referral_code}
                  </span>
                </div>
                <h3 className="mt-1.5 text-lg font-extrabold text-[#2A261E]">
                  Hierarki Level di Bawah: {downlineTarget.name}
                </h3>
                <p className="text-xs text-[#6F685A]">
                  Menampilkan seluruh jaringan downline terurut dari Level 1 (G1) hingga generasi terbawah.
                </p>
              </div>

              <div className="flex items-center gap-2">
                <div className="flex rounded-full border border-[#E4DEC9] bg-white p-1 text-[11px] font-bold">
                  <button
                    type="button"
                    onClick={() => setDownlineViewMode('table')}
                    className={`rounded-full px-3 py-1 ${
                      downlineViewMode === 'table'
                        ? 'bg-[#FDE896] text-[#2A261E]'
                        : 'text-[#6F685A]'
                    }`}
                  >
                    Tabel Terurut
                  </button>
                  <button
                    type="button"
                    onClick={() => setDownlineViewMode('tree')}
                    className={`rounded-full px-3 py-1 ${
                      downlineViewMode === 'tree'
                        ? 'bg-[#FDE896] text-[#2A261E]'
                        : 'text-[#6F685A]'
                    }`}
                  >
                    Pohon Hierarki
                  </button>
                </div>
                <button
                  type="button"
                  aria-label="Tutup modal downline"
                  onClick={() => setDownlineTarget(null)}
                  className="flex h-8 w-8 items-center justify-center rounded-full border border-[#E4DEC9] bg-white text-[#2A261E] hover:bg-[#EAE4D6]"
                >
                  <X className="h-4 w-4" />
                </button>
              </div>
            </div>

            {/* Level Summary Pills (Clickable Filter) + Search */}
            {flattenedDownlines.length > 0 && (
              <div className="mt-4 flex flex-wrap items-center justify-between gap-2">
                <div className="flex flex-wrap gap-1.5">
                  <button
                    type="button"
                    onClick={() => {
                      setDownlineLevelFilter('all');
                      setDownlinePage(1);
                    }}
                    className={`rounded-full px-3 py-1 text-[11px] font-bold transition-colors ${
                      downlineLevelFilter === 'all'
                        ? 'bg-[#2A261E] text-[#FDE896]'
                        : 'border border-[#E4DEC9] bg-white text-[#6F685A]'
                    }`}
                  >
                    Semua Level ({flattenedDownlines.length})
                  </button>
                  {levelSummary.map((item) => (
                    <button
                      key={item.level}
                      type="button"
                      onClick={() => {
                        setDownlineLevelFilter(item.level);
                        setDownlinePage(1);
                      }}
                      className={`rounded-full px-3 py-1 text-[11px] font-bold transition-colors ${
                        downlineLevelFilter === item.level
                          ? 'bg-[#FDE896] text-[#2A261E]'
                          : 'border border-[#E4DEC9] bg-[#E3F0FB] text-[#1B5E91]'
                      }`}
                    >
                      Level {item.level} (G{item.level}): {item.count}
                    </button>
                  ))}
                </div>

                {downlineViewMode === 'table' && (
                  <div className="relative w-full sm:w-52">
                    <Search className="pointer-events-none absolute left-3 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-[#6F685A]" />
                    <input
                      type="text"
                      value={downlineSearch}
                      onChange={(e) => {
                        setDownlineSearch(e.target.value);
                        setDownlinePage(1);
                      }}
                      placeholder="Cari di level bawah..."
                      className="veylix-input w-full py-1.5 pl-8 pr-3 text-xs"
                    />
                  </div>
                )}
              </div>
            )}

            <div className="mt-4">
              {loadingDownlines ? (
                <p className="py-10 text-center text-xs text-[#6F685A]">
                  Memuat struktur level di bawah {downlineTarget.name}...
                </p>
              ) : flattenedDownlines.length === 0 ? (
                <div className="rounded-2xl border border-dashed border-[#E4DEC9] bg-white p-8 text-center text-xs text-[#6F685A]">
                  Belum ada mitra downline di bawah {downlineTarget.name}.
                </div>
              ) : downlineViewMode === 'table' ? (
                (() => {
                  const dq = downlineSearch.trim().toLowerCase();
                  const filteredDown = flattenedDownlines.filter(({ relativeLevel, node }) => {
                    const matchLvl =
                      downlineLevelFilter === 'all' || relativeLevel === downlineLevelFilter;
                    const matchQ =
                      !dq ||
                      node.name.toLowerCase().includes(dq) ||
                      node.referral_code.toLowerCase().includes(dq) ||
                      (node.phone && node.phone.toLowerCase().includes(dq));
                    return matchLvl && matchQ;
                  });
                  const totalDownPages = Math.max(
                    1,
                    Math.ceil(filteredDown.length / DOWNLINE_PAGE_SIZE)
                  );
                  const safeDownPage = Math.min(downlinePage, totalDownPages);
                  const pagedDown = filteredDown.slice(
                    (safeDownPage - 1) * DOWNLINE_PAGE_SIZE,
                    safeDownPage * DOWNLINE_PAGE_SIZE
                  );

                  return (
                    <div className="overflow-x-auto rounded-2xl border border-[#E4DEC9] bg-white p-4">
                      <table className="w-full text-left text-xs">
                        <thead>
                          <tr className="border-b border-[#E4DEC9] text-[#6F685A]">
                            <th className="pb-2.5 font-semibold">Level / Gen</th>
                            <th className="pb-2.5 font-semibold">Nama &amp; Kontak</th>
                            <th className="pb-2.5 font-semibold">Kode Referral</th>
                            <th className="pb-2.5 font-semibold">Peringkat</th>
                            <th className="pb-2.5 font-semibold">Saldo Ujroh</th>
                            <th className="pb-2.5 font-semibold">Status Umroh</th>
                          </tr>
                        </thead>
                        <tbody className="divide-y divide-[#E4DEC9]/60">
                          {pagedDown.map(({ relativeLevel, node }) => (
                            <tr key={node.agent_id}>
                              <td className="py-2.5">
                                <PastelBadge tone="lavender">Level {relativeLevel}</PastelBadge>
                              </td>
                              <td className="py-2.5">
                                <p className="font-bold text-[#2A261E]">{node.name}</p>
                                <p className="text-[11px] text-[#6F685A]">
                                  {node.phone || node.email}
                                </p>
                              </td>
                              <td className="py-2.5 font-mono font-semibold">{node.referral_code}</td>
                              <td className="py-2.5">
                                <RankBadge rank={node.rank_code} />
                              </td>
                              <td className="py-2.5 font-bold">{formatIDR(node.wallet_balance)}</td>
                              <td className="py-2.5">
                                <KabahBadge hasCompletedUmrah={node.has_completed_umrah} compact />
                              </td>
                            </tr>
                          ))}
                        </tbody>
                      </table>

                      {filteredDown.length > DOWNLINE_PAGE_SIZE && (
                        <div className="mt-3 flex flex-wrap items-center justify-between gap-2 border-t border-[#E4DEC9] pt-3 text-xs">
                          <span className="text-[#6F685A]">
                            Menampilkan {(safeDownPage - 1) * DOWNLINE_PAGE_SIZE + 1}–
                            {Math.min(safeDownPage * DOWNLINE_PAGE_SIZE, filteredDown.length)} dari{' '}
                            {filteredDown.length} mitra
                          </span>
                          <div className="flex items-center gap-1.5">
                            <button
                              type="button"
                              disabled={safeDownPage <= 1}
                              onClick={() => setDownlinePage((p) => Math.max(1, p - 1))}
                              className="rounded-full border border-[#E4DEC9] bg-[#FBF9F4] px-3 py-1 font-bold disabled:opacity-40"
                            >
                              Sebelumnya
                            </button>
                            <span className="font-bold">
                              {safeDownPage} / {totalDownPages}
                            </span>
                            <button
                              type="button"
                              disabled={safeDownPage >= totalDownPages}
                              onClick={() =>
                                setDownlinePage((p) => Math.min(totalDownPages, p + 1))
                              }
                              className="rounded-full border border-[#E4DEC9] bg-[#FBF9F4] px-3 py-1 font-bold disabled:opacity-40"
                            >
                              Berikutnya
                            </button>
                          </div>
                        </div>
                      )}
                    </div>
                  );
                })()
              ) : (
                downlineRootNode && (
                  <div className="-ml-4 rounded-2xl border border-[#E4DEC9] bg-[#EFECE3]/40 p-4">
                    <TreeNodeItem node={downlineRootNode} defaultExpanded />
                  </div>
                )
              )}
            </div>
          </div>
        </div>
      )}

      {/* Modal 2: Detail Profil & Edit Profil Mitra oleh Admin */}
      {editTarget && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4 backdrop-blur-xs">
          <div className="max-h-[90vh] w-full max-w-2xl overflow-y-auto rounded-[28px] border border-[#E4DEC9] bg-[#FBF9F4] p-6 shadow-2xl">
            <div className="flex items-start justify-between gap-3 border-b border-[#E4DEC9] pb-4">
              <div>
                <PastelBadge tone="amber">Detail &amp; Edit Profil Mitra</PastelBadge>
                <h3 className="mt-1.5 text-lg font-extrabold text-[#2A261E]">
                  {editTarget.name}
                </h3>
                <p className="font-mono text-xs text-[#6F685A]">
                  {editTarget.referral_code} • Bergabung {formatDateTime(editTarget.created_at)}
                </p>
              </div>
              <button
                type="button"
                aria-label="Tutup modal profil"
                onClick={() => setEditTarget(null)}
                className="flex h-8 w-8 items-center justify-center rounded-full border border-[#E4DEC9] bg-white text-[#2A261E] hover:bg-[#EAE4D6]"
              >
                <X className="h-4 w-4" />
              </button>
            </div>

            {/* Ringkasan Read-only */}
            <div className="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-3">
              <div className="rounded-2xl border border-[#E4DEC9] bg-white p-3">
                <p className="text-[11px] text-[#6F685A]">Saldo Dompet Ujroh</p>
                <p className="mt-0.5 text-sm font-extrabold text-[#0F6B46]">
                  {formatIDR(editTarget.wallet_balance)}
                </p>
              </div>
              <div className="rounded-2xl border border-[#E4DEC9] bg-white p-3">
                <p className="text-[11px] text-[#6F685A]">Upline / Sponsor</p>
                <p className="mt-0.5 text-sm font-bold text-[#2A261E]">
                  {editTarget.upline_name || 'Root Pusat'}
                </p>
              </div>
              <div className="rounded-2xl border border-[#E4DEC9] bg-white p-3">
                <p className="text-[11px] text-[#6F685A]">Downline Langsung</p>
                <p className="mt-0.5 text-sm font-extrabold text-[#2A261E]">
                  {editTarget.direct_downlines} Mitra
                </p>
              </div>
            </div>

            {/* Editable Form */}
            <form onSubmit={handleSaveProfile} className="mt-5 space-y-4">
              <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                <div>
                  <label className="mb-1 block text-xs font-bold text-[#2A261E]">
                    Nama Lengkap
                  </label>
                  <input
                    type="text"
                    required
                    value={editForm.name}
                    onChange={(e) => setEditForm((f) => ({ ...f, name: e.target.value }))}
                    className="veylix-input w-full px-3 py-2 text-xs"
                  />
                </div>
                <div>
                  <label className="mb-1 block text-xs font-bold text-[#2A261E]">
                    Email
                  </label>
                  <input
                    type="email"
                    required
                    value={editForm.email}
                    onChange={(e) => setEditForm((f) => ({ ...f, email: e.target.value }))}
                    className="veylix-input w-full px-3 py-2 text-xs"
                  />
                </div>
                <div>
                  <label className="mb-1 block text-xs font-bold text-[#2A261E]">
                    No. WhatsApp / HP
                  </label>
                  <input
                    type="text"
                    required
                    value={editForm.phone}
                    onChange={(e) => setEditForm((f) => ({ ...f, phone: e.target.value }))}
                    className="veylix-input w-full px-3 py-2 text-xs"
                  />
                </div>
                <div>
                  <label className="mb-1 block text-xs font-bold text-[#2A261E]">
                    NIK KTP
                  </label>
                  <input
                    type="text"
                    value={editForm.nik}
                    onChange={(e) => setEditForm((f) => ({ ...f, nik: e.target.value }))}
                    className="veylix-input w-full px-3 py-2 font-mono text-xs"
                  />
                </div>
                <div>
                  <label className="mb-1 block text-xs font-bold text-[#2A261E]">
                    Peringkat / Level Karir
                  </label>
                  <select
                    value={editForm.rank_code}
                    onChange={(e) => setEditForm((f) => ({ ...f, rank_code: e.target.value }))}
                    className="veylix-input w-full px-3 py-2 text-xs font-bold"
                  >
                    {RANK_OPTIONS.map((r) => (
                      <option key={r} value={r}>
                        {r}
                      </option>
                    ))}
                  </select>
                </div>
                <div>
                  <label className="mb-1 block text-xs font-bold text-[#2A261E]">
                    Status Akun
                  </label>
                  <select
                    value={editForm.status}
                    onChange={(e) => setEditForm((f) => ({ ...f, status: e.target.value }))}
                    className="veylix-input w-full px-3 py-2 text-xs font-bold"
                  >
                    <option value="active">active</option>
                    <option value="suspended">suspended</option>
                    <option value="inactive">inactive</option>
                  </select>
                </div>
                <div>
                  <label className="mb-1 block text-xs font-bold text-[#2A261E]">
                    Nama Bank Pencairan
                  </label>
                  <input
                    type="text"
                    value={editForm.bank_name}
                    onChange={(e) => setEditForm((f) => ({ ...f, bank_name: e.target.value }))}
                    placeholder="BSI / BCA / Mandiri"
                    className="veylix-input w-full px-3 py-2 text-xs"
                  />
                </div>
                <div>
                  <label className="mb-1 block text-xs font-bold text-[#2A261E]">
                    Nomor Rekening
                  </label>
                  <input
                    type="text"
                    value={editForm.bank_account_number}
                    onChange={(e) =>
                      setEditForm((f) => ({ ...f, bank_account_number: e.target.value }))
                    }
                    className="veylix-input w-full px-3 py-2 font-mono text-xs"
                  />
                </div>
                <div className="sm:col-span-2">
                  <label className="mb-1 block text-xs font-bold text-[#2A261E]">
                    Atas Nama Rekening
                  </label>
                  <input
                    type="text"
                    value={editForm.bank_account_holder}
                    onChange={(e) =>
                      setEditForm((f) => ({ ...f, bank_account_holder: e.target.value }))
                    }
                    className="veylix-input w-full px-3 py-2 text-xs"
                  />
                </div>
                <div className="sm:col-span-2">
                  <label className="mb-1 block text-xs font-bold text-[#2A261E]">
                    Update Password Baru (Opsional)
                  </label>
                  <div className="relative">
                    <input
                      type={showNewPassword ? 'text' : 'password'}
                      minLength={8}
                      value={editForm.new_password}
                      onChange={(e) =>
                        setEditForm((f) => ({ ...f, new_password: e.target.value }))
                      }
                      placeholder="Kosongkan jika tidak ingin mengubah password (min. 8 karakter)"
                      className="veylix-input w-full py-2 pl-3 pr-10 text-xs"
                    />
                    <button
                      type="button"
                      aria-label="Tampilkan atau sembunyikan password baru"
                      onClick={() => setShowNewPassword((prev) => !prev)}
                      className="absolute right-2.5 top-1/2 -translate-y-1/2 text-[#6F685A] hover:text-[#2A261E]"
                    >
                      {showNewPassword ? (
                        <EyeOff className="h-4 w-4" />
                      ) : (
                        <Eye className="h-4 w-4" />
                      )}
                    </button>
                  </div>
                </div>
              </div>

              <label className="flex items-center gap-2.5 rounded-2xl border border-[#E4DEC9] bg-white p-3.5 text-xs font-bold text-[#2A261E]">
                <input
                  type="checkbox"
                  checked={editForm.has_completed_umrah}
                  onChange={(e) =>
                    setEditForm((f) => ({ ...f, has_completed_umrah: e.target.checked }))
                  }
                  className="h-4 w-4 accent-[#D9A404]"
                />
                <span>Alumni Umroh (Aktifkan Badge Ka&apos;bah Emas &amp; Pencairan 24/7)</span>
              </label>

              <div className="flex items-center justify-end gap-2 pt-2">
                <button
                  type="button"
                  onClick={() => setEditTarget(null)}
                  className="rounded-full border border-[#E4DEC9] bg-white px-5 py-2 text-xs font-bold text-[#2A261E] hover:bg-[#EAE4D6]"
                >
                  Batal
                </button>
                <button
                  type="submit"
                  disabled={savingProfile}
                  className="rounded-full bg-[#2A261E] px-6 py-2 text-xs font-bold text-[#FDE896] hover:bg-[#3B362C] disabled:opacity-50"
                >
                  {savingProfile ? 'Menyimpan...' : 'Simpan Perubahan'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}

      {/* Modal Detail Sponsor Langsung (G1) */}
      {sponsorTarget && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4 backdrop-blur-xs">
          <div className="max-h-[85vh] w-full max-w-2xl overflow-y-auto rounded-3xl border border-[#E4DEC9] bg-[#FBF9F4] p-6 shadow-xl">
            <div className="flex items-start justify-between gap-3">
              <div>
                <h3 className="text-lg font-extrabold text-[#2A261E]">
                  Detail Sponsor Langsung (G1) — {sponsorTarget.name}
                </h3>
                <p className="mt-0.5 text-xs text-[#6F685A]">
                  Kode Referral:{' '}
                  <span className="font-mono font-bold text-[#2A261E]">
                    {sponsorTarget.referral_code}
                  </span>{' '}
                  • Total Sponsor Langsung:{' '}
                  <span className="font-bold text-[#2A261E]">
                    {sponsorTarget.direct_downlines} Mitra
                  </span>{' '}
                  • Total Pengembangan Agen Leg:{' '}
                  <span className="font-bold text-[#0F6B46]">
                    {sponsorTarget.total_leg_agents ?? sponsorTarget.direct_downlines} Agen
                  </span>
                </p>
              </div>
              <button
                type="button"
                aria-label="Tutup modal detail sponsor langsung"
                onClick={() => setSponsorTarget(null)}
                className="rounded-full border border-[#E4DEC9] bg-white p-1.5 text-[#6F685A] hover:text-[#2A261E]"
              >
                <X className="h-4 w-4" />
              </button>
            </div>

            {(() => {
              const directChildren = agents.filter(
                (item) => item.upline_id === sponsorTarget.agent_id
              );
              if (directChildren.length === 0) {
                return (
                  <div className="mt-5 rounded-2xl border border-dashed border-[#E4DEC9] bg-white p-6 text-center text-xs text-[#6F685A]">
                    Belum ada mitra yang disponsori langsung oleh {sponsorTarget.name}.
                  </div>
                );
              }
              const visibleChildren = directChildren.slice(0, sponsorVisibleLimit);
              return (
                <>
                <div className="mt-4 overflow-x-auto rounded-2xl border border-[#E4DEC9] bg-white">
                  <table className="w-full text-left text-xs">
                    <thead>
                      <tr className="border-b border-[#E4DEC9] bg-[#FAF7EE] text-[#6F685A]">
                        <th className="px-3 py-2.5 font-semibold">Mitra &amp; Kontak</th>
                        <th className="px-3 py-2.5 font-semibold">Kode Referral</th>
                        <th className="px-3 py-2.5 font-semibold">Level</th>
                        <th className="px-3 py-2.5 font-semibold">Pengembangan Leg</th>
                        <th className="px-3 py-2.5 font-semibold">Status &amp; Ka&apos;bah</th>
                        <th className="px-3 py-2.5 font-semibold">Tanggal Daftar</th>
                      </tr>
                    </thead>
                    <tbody className="divide-y divide-[#F3EFE4]">
                      {visibleChildren.map((child) => (
                        <tr key={child.agent_id} className="hover:bg-[#FBF9F4]">
                          <td className="px-3 py-2.5">
                            <p className="font-bold text-[#2A261E]">{child.name}</p>
                            <p className="text-[11px] text-[#6F685A]">{child.email}</p>
                            <p className="text-[11px] text-[#5A5346]">{child.phone || '-'}</p>
                          </td>
                          <td className="px-3 py-2.5 font-mono font-semibold text-[#2A261E]">
                            {child.referral_code}
                          </td>
                          <td className="px-3 py-2.5">
                            <RankBadge rank={child.rank_code} />
                          </td>
                          <td className="px-3 py-2.5 font-semibold text-[#0F6B46]">
                            {1 + (child.total_leg_agents ?? 0)} Agen
                          </td>
                          <td className="px-3 py-2.5">
                            <div className="flex flex-wrap items-center gap-1">
                              <KabahBadge hasCompletedUmrah={child.has_completed_umrah} compact />
                              <PastelBadge tone={child.status === 'active' ? 'mint' : 'peach'}>
                                {child.status}
                              </PastelBadge>
                            </div>
                          </td>
                          <td className="px-3 py-2.5 text-[11px] text-[#6F685A]">
                            {new Date(child.created_at).toLocaleDateString('id-ID', {
                              day: '2-digit',
                              month: 'short',
                              year: 'numeric',
                            })}
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
                {directChildren.length > sponsorVisibleLimit && (
                  <div className="mt-3 flex items-center justify-between text-xs text-[#6F685A]">
                    <span>
                      Menampilkan {visibleChildren.length} dari {directChildren.length} mitra sponsor langsung
                    </span>
                    <button
                      type="button"
                      onClick={() => setSponsorVisibleLimit((prev) => prev + 50)}
                      className="rounded-full border border-[#E4DEC9] bg-white px-4 py-1.5 font-bold text-[#2A261E] hover:bg-[#FDE896]"
                    >
                      Muat +50 Mitra Berikutnya
                    </button>
                  </div>
                )}
                </>
              );
            })()}
          </div>
        </div>
      )}
    </div>
  );
};
