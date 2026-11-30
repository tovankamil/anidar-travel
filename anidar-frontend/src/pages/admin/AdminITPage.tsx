import React, { useCallback, useEffect, useMemo, useState } from 'react';
import {
  Activity,
  AlertCircle,
  AlertTriangle,
  Ban,
  CheckCircle2,
  ChevronLeft,
  ChevronRight,
  Cpu,
  Database,
  HardDrive,
  KeyRound,
  Lock,
  Pencil,
  Plus,
  RefreshCw,
  RotateCcw,
  Save,
  Search,
  ServerCog,
  ShieldAlert,
  ShieldCheck,
  Trash2,
  Unlock,
  Users,
  UserX,
  X,
} from 'lucide-react';
import { api, extractErrorMessage } from '../../lib/api';
import { formatDateTime } from '../../lib/format';
import { PastelBadge } from '../../components/VeylixBadges';
import { useAuthStore } from '../../store/authStore';
import { pickLocale, useLangStore } from '../../store/langStore';
import type {
  ActivityLogItem,
  ApiEnvelope,
  BlockedIP,
  DBTableRowsResponse,
  OnlineUsersResponse,
  RBACMatrixResponse,
  ServerTelemetry,
  WafEvent,
} from '../../types/api';

type AdminITTab = 'telemetry' | 'activity' | 'database' | 'rbac';

const DEFAULT_MITRA_MENUS = new Set([
  'dashboard',
  'packages',
  'payment',
  'disbursement',
  'voice_doa',
  'passport_ocr',
  'shop',
  'profile',
]);

function unwrapList<T>(payload: T[] | { items?: T[] } | undefined | null): T[] {
  if (Array.isArray(payload)) return payload;
  if (payload && Array.isArray(payload.items)) return payload.items;
  return [];
}

function getIpStatusTone(status: string): 'mint' | 'amber' | 'peach' {
  const s = status.toLowerCase();
  if (s === 'blocked') return 'peach';
  if (s === 'warning') return 'amber';
  return 'mint';
}

function getSeverityTone(severity: string): 'peach' | 'amber' | 'ice' {
  const s = severity.toLowerCase();
  if (s === 'critical' || s === 'high') return 'peach';
  if (s === 'medium') return 'amber';
  return 'ice';
}

function getHttpStatusTone(code: number): 'mint' | 'amber' | 'peach' {
  if (code >= 500) return 'peach';
  if (code >= 400) return 'amber';
  return 'mint';
}

function formatGeoLocation(item: {
  city?: string;
  region?: string;
  country?: string;
}): string {
  const parts = [item.city, item.region, item.country]
    .map((p) => p?.trim())
    .filter((p): p is string => Boolean(p));
  return parts.length > 0 ? parts.join(', ') : '-';
}

function getThreatTone(threat: string): 'peach' | 'amber' | 'lavender' {
  const t = threat.toUpperCase();
  if (
    t.includes('PRIVILEGE_ESCALATION') ||
    t.includes('JWT_TAMPER') ||
    t.includes('SQL') ||
    t.includes('BRUTE_FORCE')
  ) {
    return 'peach';
  }
  if (t.includes('XSS') || t.includes('PATH_TRAVERSAL') || t.includes('DDOS')) {
    return 'amber';
  }
  return 'lavender';
}

export const AdminITPage: React.FC = () => {
  const { user, refreshMyMenus } = useAuthStore();
  const { locale } = useLangStore();
  const isEn = locale === 'en';
  const isAdminIT = user?.role === 'admin_it';

  const [activeTab, setActiveTab] = useState<AdminITTab>('telemetry');
  const [wafSubTab, setWafSubTab] = useState<'events' | 'blocked'>('events');
  const [error, setError] = useState<string | null>(null);
  const [successMsg, setSuccessMsg] = useState<string | null>(null);

  // Tab 4: RBAC Matrix (admin_it only)
  const [rbacMatrix, setRbacMatrix] = useState<RBACMatrixResponse | null>(null);
  const [rbacPermissions, setRbacPermissions] = useState<Record<string, Record<string, boolean>>>({});
  const [rbacLoading, setRbacLoading] = useState(false);
  const [rbacSaving, setRbacSaving] = useState(false);

  // Tab 1: Telemetry, WAF & DDoS Monitor
  const [telemetry, setTelemetry] = useState<ServerTelemetry | null>(null);
  const [wafEvents, setWafEvents] = useState<WafEvent[]>([]);
  const [blockedIps, setBlockedIps] = useState<BlockedIP[]>([]);
  const [onlineUsers, setOnlineUsers] = useState<OnlineUsersResponse | null>(null);
  const [telemetryLoading, setTelemetryLoading] = useState(false);
  const [autoRefresh, setAutoRefresh] = useState(true);
  const [blockIpInput, setBlockIpInput] = useState('');
  const [blockReasonInput, setBlockReasonInput] = useState('');
  const [blockingIp, setBlockingIp] = useState<string | null>(null);
  const [unblockingIp, setUnblockingIp] = useState<string | null>(null);
  const [suspendingUserId, setSuspendingUserId] = useState<string | null>(null);
  const [suspendedUserIds, setSuspendedUserIds] = useState<Record<string, boolean>>({});

  // Tab 2: Activity Log
  const [activityLogs, setActivityLogs] = useState<ActivityLogItem[]>([]);
  const [activitySearch, setActivitySearch] = useState('');
  const [activityPage, setActivityPage] = useState(1);
  const [activityTotal, setActivityTotal] = useState(0);
  const [activityLoading, setActivityLoading] = useState(false);
  const activityLimit = 15;

  // Tab 3: Database Explorer & CRUD
  const [dbTables, setDbTables] = useState<string[]>([]);
  const [selectedTable, setSelectedTable] = useState<string>('');
  const [dbRowsData, setDbRowsData] = useState<DBTableRowsResponse | null>(null);
  const [dbPage, setDbPage] = useState(1);
  const [dbLoading, setDbLoading] = useState(false);
  const [dbModalMode, setDbModalMode] = useState<'create' | 'edit' | null>(null);
  const [dbEditingId, setDbEditingId] = useState<string | null>(null);
  const [dbFormValues, setDbFormValues] = useState<Record<string, string>>({});
  const [dbSaving, setDbSaving] = useState(false);
  const [dbDeletingId, setDbDeletingId] = useState<string | null>(null);
  const dbLimit = 15;

  const loadTelemetryAndWaf = useCallback(async () => {
    setTelemetryLoading(true);
    try {
      const [telRes, wafRes, blockedRes, onlineRes] = await Promise.all([
        api.get<ApiEnvelope<ServerTelemetry>>('/admin/it/telemetry'),
        api.get<ApiEnvelope<WafEvent[] | { items: WafEvent[] }>>('/admin/it/waf/events'),
        api.get<ApiEnvelope<BlockedIP[] | { items: BlockedIP[] }>>('/admin/it/waf/blocked-ips'),
        api
          .get<ApiEnvelope<OnlineUsersResponse>>('/admin/online-users')
          .catch(() => ({ data: { data: null } })),
      ]);
      if (telRes.data.data) setTelemetry(telRes.data.data);
      setWafEvents(unwrapList(wafRes.data.data));
      setBlockedIps(unwrapList(blockedRes.data.data));
      if (onlineRes.data?.data) setOnlineUsers(onlineRes.data.data);
      setError(null);
    } catch (err) {
      setError(
        extractErrorMessage(
          err,
          isEn ? 'Failed to load server telemetry & WAF data' : 'Gagal memuat telemetri server & data WAF'
        )
      );
    } finally {
      setTelemetryLoading(false);
    }
  }, [isEn]);

  const loadActivityLogs = useCallback(
    async (page = activityPage, search = activitySearch) => {
      setActivityLoading(true);
      try {
        const res = await api.get<
          ApiEnvelope<ActivityLogItem[] | { items: ActivityLogItem[]; total?: number }>
        >('/admin/it/activity-logs', {
          params: { search: search.trim() || undefined, page, limit: activityLimit },
        });
        const payload = res.data.data;
        if (Array.isArray(payload)) {
          setActivityLogs(payload);
          setActivityTotal(payload.length);
        } else if (payload && Array.isArray(payload.items)) {
          setActivityLogs(payload.items);
          setActivityTotal(payload.total ?? payload.items.length);
        } else {
          setActivityLogs([]);
          setActivityTotal(0);
        }
        setError(null);
      } catch (err) {
        setError(
          extractErrorMessage(
            err,
            isEn ? 'Failed to load activity logs' : 'Gagal memuat log aktivitas'
          )
        );
      } finally {
        setActivityLoading(false);
      }
    },
    [activityPage, activitySearch, isEn]
  );

  const loadDbTables = useCallback(async () => {
    setDbLoading(true);
    try {
      const res = await api.get<
        ApiEnvelope<Array<string | { name: string; row_count?: number }> | { tables: string[] }>
      >('/admin/it/db/tables');
      const payload = res.data.data;
      const rawList = Array.isArray(payload)
        ? payload
        : payload && Array.isArray(payload.tables)
          ? payload.tables
          : [];
      const list = rawList
        .map((item) => (typeof item === 'string' ? item : item?.name))
        .filter((name): name is string => Boolean(name));
      setDbTables(list);
      if (list.length > 0 && !selectedTable) {
        setSelectedTable(list[0]);
      }
      setError(null);
    } catch (err) {
      setError(
        extractErrorMessage(
          err,
          isEn ? 'Failed to load database tables' : 'Gagal memuat daftar tabel database'
        )
      );
    } finally {
      setDbLoading(false);
    }
  }, [isEn, selectedTable]);

  const loadDbRows = useCallback(
    async (table: string, page = 1) => {
      if (!table) return;
      setDbLoading(true);
      try {
        const res = await api.get<ApiEnvelope<DBTableRowsResponse>>(
          `/admin/it/db/tables/${encodeURIComponent(table)}`,
          { params: { page, limit: dbLimit } }
        );
        if (res.data.data) {
          setDbRowsData(res.data.data);
        }
        setError(null);
      } catch (err) {
        setError(
          extractErrorMessage(
            err,
            isEn ? `Failed to load rows for ${table}` : `Gagal memuat baris tabel ${table}`
          )
        );
      } finally {
        setDbLoading(false);
      }
    },
    [isEn]
  );

  const loadRbacMatrix = useCallback(async () => {
    if (!isAdminIT) return;
    setRbacLoading(true);
    try {
      const res = await api.get<ApiEnvelope<RBACMatrixResponse>>('/admin/it/rbac');
      const data = res.data.data;
      if (data) {
        const normalized: Record<string, Record<string, boolean>> = {};
        for (const role of data.roles) {
          normalized[role.key] = { ...(data.permissions?.[role.key] ?? {}) };
        }
        if (!normalized.admin_it) normalized.admin_it = {};
        normalized.admin_it.admin_it = true;
        setRbacMatrix(data);
        setRbacPermissions(normalized);
      }
      setError(null);
    } catch (err) {
      setError(
        extractErrorMessage(
          err,
          isEn ? 'Failed to load RBAC matrix' : 'Gagal memuat matriks RBAC'
        )
      );
    } finally {
      setRbacLoading(false);
    }
  }, [isAdminIT, isEn]);

  useEffect(() => {
    if (!isAdminIT && activeTab === 'rbac') {
      setActiveTab('telemetry');
    }
  }, [isAdminIT, activeTab]);

  useEffect(() => {
    if (isAdminIT && activeTab === 'rbac') {
      loadRbacMatrix();
    }
  }, [isAdminIT, activeTab, loadRbacMatrix]);

  const handleToggleRbac = (roleKey: string, menuKey: string) => {
    if (roleKey === 'admin_it' && menuKey === 'admin_it') return;
    setRbacPermissions((prev) => ({
      ...prev,
      [roleKey]: {
        ...(prev[roleKey] ?? {}),
        [menuKey]: !prev[roleKey]?.[menuKey],
      },
    }));
  };

  const handleResetDefaultMitra = () => {
    if (!rbacMatrix) return;
    const nextAgentPerms: Record<string, boolean> = {};
    for (const menu of rbacMatrix.menus) {
      nextAgentPerms[menu.key] = DEFAULT_MITRA_MENUS.has(menu.key);
    }
    setRbacPermissions((prev) => ({
      ...prev,
      agent: nextAgentPerms,
    }));
    setSuccessMsg(
      isEn
        ? 'Mitra (agent) permissions reset to default. Click Save Changes to apply.'
        : 'Akses default Mitra direset. Klik Simpan Perubahan RBAC untuk menerapkan.'
    );
  };

  const handleSaveRbac = async () => {
    if (!isAdminIT) return;
    setRbacSaving(true);
    setError(null);
    setSuccessMsg(null);
    try {
      const payloadPermissions: Record<string, Record<string, boolean>> = {
        ...rbacPermissions,
        admin_it: {
          ...(rbacPermissions.admin_it ?? {}),
          admin_it: true,
        },
      };
      await api.put('/admin/it/rbac', { permissions: payloadPermissions });
      await refreshMyMenus();
      setSuccessMsg(
        isEn
          ? 'RBAC menu permissions saved and applied.'
          : 'Perubahan RBAC & akses menu berhasil disimpan dan diterapkan.'
      );
    } catch (err) {
      setError(
        extractErrorMessage(
          err,
          isEn ? 'Failed to save RBAC permissions' : 'Gagal menyimpan perubahan RBAC'
        )
      );
    } finally {
      setRbacSaving(false);
    }
  };

  // Initial load for telemetry
  useEffect(() => {
    if (activeTab === 'telemetry') {
      loadTelemetryAndWaf();
    }
  }, [activeTab, loadTelemetryAndWaf]);

  // 3-second auto-refresh when on telemetry tab
  useEffect(() => {
    if (activeTab !== 'telemetry' || !autoRefresh) return;
    const timer = window.setInterval(() => {
      loadTelemetryAndWaf();
    }, 3000);
    return () => window.clearInterval(timer);
  }, [activeTab, autoRefresh, loadTelemetryAndWaf]);

  useEffect(() => {
    if (activeTab === 'activity') {
      loadActivityLogs(activityPage, activitySearch);
    }
  }, [activeTab, activityPage, loadActivityLogs]);

  useEffect(() => {
    if (activeTab === 'database' && dbTables.length === 0) {
      loadDbTables();
    }
  }, [activeTab, dbTables.length, loadDbTables]);

  useEffect(() => {
    if (activeTab === 'database' && selectedTable) {
      loadDbRows(selectedTable, dbPage);
    }
  }, [activeTab, selectedTable, dbPage, loadDbRows]);

  const hasSevereWafEvent = useMemo(
    () =>
      wafEvents.some((ev) => {
        const sev = ev.severity.toLowerCase();
        return sev === 'critical' || sev === 'high';
      }),
    [wafEvents]
  );

  const showDdosBanner = Boolean(telemetry?.ddos_alert) || hasSevereWafEvent;

  const blockedIpSet = useMemo(
    () => new Set(blockedIps.map((b) => b.ip_address)),
    [blockedIps]
  );

  const handleBlockIp = async (ip: string, reason: string) => {
    const cleanIp = ip.trim();
    if (!cleanIp) return;
    setBlockingIp(cleanIp);
    setError(null);
    setSuccessMsg(null);
    try {
      await api.post('/admin/it/waf/blocked-ips', {
        ip_address: cleanIp,
        reason: reason.trim() || 'Manual block by Admin IT',
      });
      setBlockIpInput('');
      setBlockReasonInput('');
      setSuccessMsg(
        isEn ? `IP ${cleanIp} has been blocked.` : `IP ${cleanIp} berhasil diblokir.`
      );
      await loadTelemetryAndWaf();
    } catch (err) {
      setError(
        extractErrorMessage(err, isEn ? 'Failed to block IP' : 'Gagal memblokir IP')
      );
    } finally {
      setBlockingIp(null);
    }
  };

  const handleUnblockIp = async (ip: string) => {
    setUnblockingIp(ip);
    setError(null);
    setSuccessMsg(null);
    try {
      await api.delete(`/admin/it/waf/blocked-ips/${encodeURIComponent(ip)}`);
      setBlockedIps((prev) => prev.filter((item) => item.ip_address !== ip));
      setSuccessMsg(
        isEn ? `IP ${ip} has been unblocked.` : `Blokir IP ${ip} berhasil dibuka.`
      );
    } catch (err) {
      setError(
        extractErrorMessage(err, isEn ? 'Failed to unblock IP' : 'Gagal membuka blokir IP')
      );
    } finally {
      setUnblockingIp(null);
    }
  };

  const handleSuspendUser = async (ev: WafEvent) => {
    if (!ev.user_id) return;
    const uid = ev.user_id;
    const threat = ev.threat_type ?? ev.attack_type ?? 'WAF_ATTACK';
    setSuspendingUserId(uid);
    setError(null);
    setSuccessMsg(null);
    try {
      await api.post('/admin/it/security/suspend-user', {
        user_id: uid,
        reason: `Suspended from WAF Event (${threat}) on ${ev.path}`,
      });
      setSuspendedUserIds((prev) => ({ ...prev, [uid]: true }));
      const actorLabel = ev.username || uid;
      setSuccessMsg(
        isEn
          ? `Account ${actorLabel} has been suspended.`
          : `Akun ${actorLabel} berhasil disuspend.`
      );
    } catch (err) {
      setError(
        extractErrorMessage(
          err,
          isEn ? 'Failed to suspend account' : 'Gagal melakukan suspend akun'
        )
      );
    } finally {
      setSuspendingUserId(null);
    }
  };

  const dbColumns = useMemo(() => {
    if (dbRowsData?.columns && dbRowsData.columns.length > 0) return dbRowsData.columns;
    if (dbRowsData?.rows && dbRowsData.rows.length > 0) {
      return Object.keys(dbRowsData.rows[0]);
    }
    return [];
  }, [dbRowsData]);

  const primaryKey = dbRowsData?.primary_key || 'id';

  const openCreateModal = () => {
    const initial: Record<string, string> = {};
    dbColumns.forEach((col) => {
      if (col !== 'created_at' && col !== 'updated_at') {
        initial[col] = '';
      }
    });
    setDbFormValues(initial);
    setDbEditingId(null);
    setDbModalMode('create');
  };

  const openEditModal = (row: Record<string, unknown>) => {
    const pkVal = String(row[primaryKey] ?? '');
    const initial: Record<string, string> = {};
    dbColumns.forEach((col) => {
      const val = row[col];
      initial[col] = val === null || val === undefined ? '' : String(val);
    });
    setDbFormValues(initial);
    setDbEditingId(pkVal);
    setDbModalMode('edit');
  };

  const handleSaveDbRow = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!selectedTable) return;
    setDbSaving(true);
    setError(null);
    setSuccessMsg(null);

    const payload: Record<string, unknown> = {};
    Object.entries(dbFormValues).forEach(([k, v]) => {
      if (dbModalMode === 'create' && k === primaryKey && v.trim() === '') return;
      if (k === 'created_at' || k === 'updated_at') return;
      payload[k] = v;
    });

    try {
      if (dbModalMode === 'create') {
        await api.post(`/admin/it/db/tables/${encodeURIComponent(selectedTable)}`, {
          data: payload,
        });
        setSuccessMsg(
          isEn
            ? `New row added to ${selectedTable}.`
            : `Baris baru berhasil ditambahkan ke ${selectedTable}.`
        );
      } else if (dbModalMode === 'edit' && dbEditingId) {
        await api.put(
          `/admin/it/db/tables/${encodeURIComponent(selectedTable)}/${encodeURIComponent(dbEditingId)}`,
          { data: payload }
        );
        setSuccessMsg(
          isEn
            ? `Row ${dbEditingId} updated.`
            : `Baris ${dbEditingId} berhasil diperbarui.`
        );
      }
      setDbModalMode(null);
      await loadDbRows(selectedTable, dbPage);
    } catch (err) {
      setError(
        extractErrorMessage(
          err,
          isEn ? 'Failed to save database row' : 'Gagal menyimpan baris database'
        )
      );
    } finally {
      setDbSaving(false);
    }
  };

  const handleDeleteDbRow = async (row: Record<string, unknown>) => {
    if (!selectedTable) return;
    const rowId = String(row[primaryKey] ?? '');
    if (!rowId) return;
    setDbDeletingId(rowId);
    setError(null);
    setSuccessMsg(null);
    try {
      await api.delete(
        `/admin/it/db/tables/${encodeURIComponent(selectedTable)}/${encodeURIComponent(rowId)}`
      );
      setSuccessMsg(
        isEn ? `Row ${rowId} deleted.` : `Baris ${rowId} berhasil dihapus.`
      );
      await loadDbRows(selectedTable, dbPage);
    } catch (err) {
      setError(
        extractErrorMessage(
          err,
          isEn ? 'Failed to delete database row' : 'Gagal menghapus baris database'
        )
      );
    } finally {
      setDbDeletingId(null);
    }
  };

  const maxTraffic = useMemo(() => {
    const hist = telemetry?.traffic_history ?? [];
    return Math.max(1, ...hist.map((p) => p.requests ?? 0));
  }, [telemetry]);

  const cpuPercent = telemetry?.cpu_percent ?? 0;
  const goroutines = telemetry?.num_goroutines ?? telemetry?.goroutines ?? 0;
  const processMemMb = telemetry?.memory_alloc_mb ?? telemetry?.memory_process_mb ?? 0;
  const hostMemUsedMb = telemetry?.host_mem_used_mb ?? telemetry?.memory_host_used_mb ?? 0;
  const hostMemTotalMb = telemetry?.host_mem_total_mb ?? telemetry?.memory_host_total_mb ?? 0;
  const hostMemPercent = telemetry?.host_mem_percent ?? telemetry?.memory_host_percent ?? 0;
  const rpsValue = telemetry?.requests_per_sec ?? telemetry?.rps ?? 0;
  const totalRequests = telemetry?.total_requests ?? 0;
  const blockedCount = telemetry?.active_blocked_ips ?? telemetry?.blocked_requests ?? 0;

  return (
    <div className="space-y-6">
      {/* Header & Tabs */}
      <section className="veylix-card p-6">
        <div className="flex flex-wrap items-start justify-between gap-4">
          <div>
            <PastelBadge tone="ice">
              <ServerCog className="h-3.5 w-3.5" />
              <span>
                {pickLocale(
                  locale,
                  'Infrastruktur IT & Keamanan',
                  'IT Infrastructure & Security',
                  'البنية التحتية لتقنية المعلومات والأمان'
                )}
              </span>
            </PastelBadge>
            <h1 className="mt-2 text-2xl font-extrabold text-[#2A261E]">
              {pickLocale(
                locale,
                'Pusat IT, WAF & Database',
                'IT, WAF & Database Center',
                'مركز تقنية المعلومات وجدار الحماية وقاعدة البيانات'
              )}
            </h1>
            <p className="mt-1 text-sm text-[#6F685A]">
              {pickLocale(
                locale,
                'Pemantauan telemetri server real-time, mitigasi ancaman WAF/DDoS, audit aktivitas pengguna, dan eksplorasi CRUD database.',
                'Real-time server telemetry, WAF/DDoS threat mitigation, user activity audit, and database CRUD explorer.',
                'مراقبة قياسات الخادم الفورية، والتخفيف من تهديدات WAF/DDoS، وتدقيق نشاط المستخدمين، وإدارة قاعدة البيانات.'
              )}
            </p>
          </div>

          <div className="flex flex-wrap items-center gap-2">
            {(
              [
                {
                  id: 'telemetry',
                  label: pickLocale(locale, 'Telemetri, WAF & DDoS', 'Telemetry, WAF & DDoS', 'القياسات و WAF و DDoS'),
                  icon: Activity,
                },
                {
                  id: 'activity',
                  label: pickLocale(locale, 'Log Aktivitas', 'Activity Log', 'سجل النشاط'),
                  icon: ShieldCheck,
                },
                {
                  id: 'database',
                  label: pickLocale(locale, 'Eksplorasi & CRUD Database', 'Database Explorer & CRUD', 'مستكشف قاعدة البيانات'),
                  icon: Database,
                },
                ...(isAdminIT
                  ? [
                      {
                        id: 'rbac' as const,
                        label: pickLocale(locale, 'RBAC & Akses Menu', 'RBAC & Menu Access', 'صلاحيات RBAC والقوائم'),
                        icon: KeyRound,
                      },
                    ]
                  : []),
              ] as const
            ).map((tab) => {
              const Icon = tab.icon;
              const active = activeTab === tab.id;
              return (
                <button
                  key={tab.id}
                  type="button"
                  onClick={() => setActiveTab(tab.id)}
                  className={`inline-flex items-center gap-2 rounded-full px-4 py-2 text-xs font-bold transition-colors ${
                    active
                      ? 'bg-[#FDE896] text-[#2A261E] shadow-xs'
                      : 'border border-[#E4DEC9] bg-white text-[#5A5346] hover:bg-[#EAE4D6]/60'
                  }`}
                >
                  <Icon className="h-3.5 w-3.5" />
                  <span>{tab.label}</span>
                </button>
              );
            })}
          </div>
        </div>

        {error && (
          <div className="mt-4 flex items-center gap-2 rounded-2xl border border-[#F6CCB9] bg-[#FCE8DF] p-3.5 text-xs font-medium text-[#9E4221]">
            <AlertCircle className="h-4 w-4 shrink-0" />
            <span>{error}</span>
          </div>
        )}

        {successMsg && (
          <div className="mt-4 flex items-center gap-2 rounded-2xl border border-[#BCEAD3] bg-[#DFF5EA] p-3.5 text-xs font-medium text-[#0F6B46]">
            <CheckCircle2 className="h-4 w-4 shrink-0" />
            <span>{successMsg}</span>
          </div>
        )}
      </section>

      {/* TAB 1: TELEMETRY, WAF & DDOS MONITOR */}
      {activeTab === 'telemetry' && (
        <div className="space-y-6">
          {/* Controls */}
          <div className="flex flex-wrap items-center justify-between gap-3">
            <div className="flex items-center gap-2">
              <span className="text-xs font-semibold text-[#6F685A]">
                {pickLocale(locale, 'Pemantauan Langsung', 'Live Monitoring', 'المراقبة المباشرة')}
              </span>
              {telemetry?.updated_at && (
                <span className="text-[11px] text-[#6F685A]">
                  • {formatDateTime(telemetry.updated_at)}
                </span>
              )}
            </div>

            <div className="flex items-center gap-2">
              <label className="inline-flex cursor-pointer items-center gap-2 rounded-full border border-[#E4DEC9] bg-white px-3.5 py-1.5 text-xs font-semibold text-[#2A261E]">
                <input
                  type="checkbox"
                  checked={autoRefresh}
                  onChange={(e) => setAutoRefresh(e.target.checked)}
                  className="accent-[#D9A404]"
                />
                <span>{pickLocale(locale, 'Auto-refresh (3 detik)', 'Auto-refresh (3s)', 'تحديث تلقائي (3 ثوانٍ)')}</span>
              </label>

              <button
                type="button"
                onClick={loadTelemetryAndWaf}
                disabled={telemetryLoading}
                className="inline-flex items-center gap-1.5 rounded-full border border-[#E4DEC9] bg-white px-4 py-1.5 text-xs font-bold text-[#2A261E] hover:bg-[#EAE4D6]/60"
              >
                <RefreshCw className={`h-3.5 w-3.5 ${telemetryLoading ? 'animate-spin' : ''}`} />
                <span>{pickLocale(locale, 'Segarkan', 'Refresh', 'تحديث')}</span>
              </button>
            </div>
          </div>

          {/* DDoS / Hacking Warning Banner */}
          {showDdosBanner && (
            <div
              data-testid="ddos-warning-banner"
              className="flex flex-wrap items-center justify-between gap-3 rounded-3xl border border-[#F6CCB9] bg-[#FCE8DF] p-5 text-[#9E4221] shadow-xs"
            >
              <div className="flex items-start gap-3">
                <AlertTriangle className="mt-0.5 h-6 w-6 shrink-0" />
                <div>
                  <h2 className="text-sm font-extrabold uppercase tracking-wide">
                    {isEn
                      ? 'DDoS / Intrusion Alert Detected!'
                      : 'Peringatan Serangan DDoS / Peretasan Terdeteksi!'}
                  </h2>
                  <p className="mt-0.5 text-xs font-medium">
                    {telemetry?.ddos_message ||
                      (isEn
                        ? 'Abnormal traffic spike or high/critical WAF attack signature detected. Review suspicious IPs below.'
                        : 'Lonjakan trafik abnormal atau pola serangan WAF tingkat tinggi/kritis terdeteksi. Tinjau IP mencurigakan di bawah.')}
                  </p>
                </div>
              </div>
              <PastelBadge tone="peach">
                <ShieldAlert className="h-3.5 w-3.5" />
                <span>{pickLocale(locale, 'SIAGA TINGGI', 'HIGH ALERT', 'تنبيه عالي الخطورة')}</span>
              </PastelBadge>
            </div>
          )}

          {/* 4 KPI Cards */}
          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
            <div className="veylix-card p-5">
              <div className="flex items-center justify-between">
                <span className="text-xs font-semibold text-[#6F685A]">
                  {pickLocale(locale, 'CPU & Goroutines', 'CPU & Goroutines', 'المعالج و Goroutines')}
                </span>
                <Cpu className="h-4 w-4 text-[#8A6100]" />
              </div>
              <p className="mt-2 text-2xl font-extrabold text-[#2A261E]">
                {telemetry ? `${cpuPercent.toFixed(1)}%` : '--'}
              </p>
              <div className="mt-2 h-2 w-full overflow-hidden rounded-full bg-[#EAE4D6]">
                <div
                  className="h-full rounded-full bg-[#D9A404] transition-all"
                  style={{ width: `${Math.min(100, cpuPercent)}%` }}
                />
              </div>
              <p className="mt-2 text-xs text-[#6F685A]">
                {telemetry ? `${goroutines} Goroutines` : '--'}
              </p>
            </div>

            <div className="veylix-card p-5">
              <div className="flex items-center justify-between">
                <span className="text-xs font-semibold text-[#6F685A]">
                  {pickLocale(locale, 'Memori (Proses & Host)', 'Memory (Process & Host)', 'الذاكرة (العملية والمضيف)')}
                </span>
                <HardDrive className="h-4 w-4 text-[#1B5E91]" />
              </div>
              <p className="mt-2 text-2xl font-extrabold text-[#2A261E]">
                {telemetry ? `${processMemMb.toFixed(0)} MB` : '--'}
              </p>
              <p className="mt-2 text-xs text-[#6F685A]">
                {telemetry
                  ? `Host: ${hostMemUsedMb.toFixed(0)} / ${hostMemTotalMb.toFixed(0)} MB (${hostMemPercent.toFixed(1)}%)`
                  : '--'}
              </p>
            </div>

            <div className="veylix-card p-5">
              <div className="flex items-center justify-between">
                <span className="text-xs font-semibold text-[#6F685A]">
                  {pickLocale(locale, 'Trafik Langsung (RPS & Total)', 'Live Traffic (RPS & Total)', 'حركة المرور المباشرة')}
                </span>
                <Activity className="h-4 w-4 text-[#0F6B46]" />
              </div>
              <p className="mt-2 text-2xl font-extrabold text-[#2A261E]">
                {telemetry ? `${rpsValue} RPS` : '--'}
              </p>
              <p className="mt-2 text-xs text-[#6F685A]">
                {telemetry
                  ? `${pickLocale(locale, 'Total', 'Total', 'الإجمالي')}: ${totalRequests.toLocaleString()} • ${pickLocale(locale, 'Diblokir', 'Blocked', 'محظور')}: ${blockedCount.toLocaleString()}`
                  : '--'}
              </p>
            </div>

            <div className="veylix-card p-5">
              <div className="flex items-center justify-between">
                <span className="text-xs font-semibold text-[#6F685A]">
                  {pickLocale(locale, 'Ancaman WAF & IP Diblokir', 'WAF Threats & Blocked IPs', 'تهديدات WAF وعناوين IP المحظورة')}
                </span>
                <ShieldAlert className="h-4 w-4 text-[#9E4221]" />
              </div>
              <p className="mt-2 text-2xl font-extrabold text-[#9E4221]">
                {wafEvents.length}
              </p>
              <p className="mt-2 text-xs text-[#6F685A]">
                {blockedIps.length} {isEn ? 'Blocked IPs active' : 'IP aktif diblokir'}
              </p>
            </div>
          </div>

          {/* Online Mitra & Users (Live Redis Presence) */}
          <section className="veylix-card p-6">
            <div className="flex flex-wrap items-center justify-between gap-3">
              <div className="flex items-center gap-2.5">
                <div className="flex h-9 w-9 items-center justify-center rounded-xl bg-[#DFF5EA] text-[#0F6B46]">
                  <Users className="h-4 w-4" />
                </div>
                <div>
                  <h2 className="text-base font-extrabold text-[#2A261E]">
                    {pickLocale(
                      locale,
                      'Mitra & User Sedang Online (Live)',
                      'Online Partners & Users (Live)',
                      'الشركاء والمستخدمون المتصلون الآن'
                    )}
                  </h2>
                  <p className="text-xs text-[#6F685A]">
                    {pickLocale(
                      locale,
                      'Sesi aktif dari Redis / cache TTL 5 menit terakhir.',
                      'Active sessions tracked in Redis / 5-minute sliding TTL.',
                      'الجلسات النشطة المتتبعة في Redis خلال آخر 5 دقائق.'
                    )}
                  </p>
                </div>
              </div>
              <div className="flex flex-wrap items-center gap-2">
                <PastelBadge tone="mint">
                  {onlineUsers?.mitra_online ?? 0} {isEn ? 'Online Partners' : 'Mitra Online'}
                </PastelBadge>
                <PastelBadge tone="ice">
                  {onlineUsers?.total_online ?? 0} {isEn ? 'Total Active' : 'Total Aktif'}
                </PastelBadge>
              </div>
            </div>

            {!Array.isArray(onlineUsers?.users) || onlineUsers.users.length === 0 ? (
              <p className="mt-4 text-xs text-[#6F685A]">
                {isEn
                  ? 'No active user sessions recorded in the last 5 minutes.'
                  : 'Belum ada sesi user aktif dalam 5 menit terakhir.'}
              </p>
            ) : (
              <div className="mt-4 overflow-x-auto">
                <table className="w-full text-left text-xs">
                  <thead>
                    <tr className="border-b border-[#E4DEC9] text-[#6F685A]">
                      <th className="py-2 pr-3 font-semibold">{isEn ? 'Name / Email' : 'Nama / Email'}</th>
                      <th className="py-2 pr-3 font-semibold">Role</th>
                      <th className="py-2 pr-3 font-semibold">IP & {isEn ? 'Location' : 'Lokasi'}</th>
                      <th className="py-2 pr-3 font-semibold">{isEn ? 'Last Endpoint' : 'Endpoint Terakhir'}</th>
                      <th className="py-2 font-semibold">{isEn ? 'Last Seen' : 'Aktivitas Terakhir'}</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-[#F3EFE4]">
                    {onlineUsers.users.map((u) => (
                      <tr key={u.user_id} className="hover:bg-[#FAF7EE]">
                        <td className="py-2.5 pr-3">
                          <div className="flex items-center gap-2">
                            <span className="h-2 w-2 shrink-0 rounded-full bg-[#16A34A]" />
                            <div>
                              <p className="font-bold text-[#2A261E]">{u.name || '-'}</p>
                              <p className="text-[11px] text-[#6F685A]">{u.email || u.user_id}</p>
                            </div>
                          </div>
                        </td>
                        <td className="py-2.5 pr-3">
                          <PastelBadge tone={u.role === 'agent' || u.role === 'member' ? 'mint' : 'lavender'}>
                            {u.role}
                          </PastelBadge>
                        </td>
                        <td className="py-2.5 pr-3 font-mono text-[11px] text-[#4E483C]">
                          <div>{u.ip_address || '-'}</div>
                          {(u.city || u.country) && (
                            <div className="font-sans text-[10px] text-[#6F685A]">
                              {formatGeoLocation({ city: u.city, country: u.country })}
                            </div>
                          )}
                        </td>
                        <td className="py-2.5 pr-3 font-mono text-[11px] text-[#4E483C]">
                          {u.last_path || '-'}
                        </td>
                        <td className="py-2.5 text-[#6F685A]">{formatDateTime(u.last_seen_at)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </section>

          {/* Traffic & Blocked Requests Bar Chart */}
          <section className="veylix-card p-6">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <div>
                <h2 className="text-base font-extrabold text-[#2A261E]">
                  {isEn ? 'Traffic & Blocked Requests History' : 'Riwayat Trafik & Request Diblokir'}
                </h2>
                <p className="text-xs text-[#6F685A]">
                  {isEn
                    ? 'Real-time request volume vs WAF/DDoS blocked requests'
                    : 'Volume request real-time vs request yang diblokir WAF/DDoS'}
                </p>
              </div>
              <div className="flex items-center gap-3 text-xs font-semibold">
                <span className="inline-flex items-center gap-1.5 text-[#0F6B46]">
                  <span className="h-2.5 w-2.5 rounded-full bg-[#0F6B46]" />
                  {isEn ? 'Requests' : 'Request'}
                </span>
                <span className="inline-flex items-center gap-1.5 text-[#9E4221]">
                  <span className="h-2.5 w-2.5 rounded-full bg-[#9E4221]" />
                  {isEn ? 'Blocked' : 'Diblokir'}
                </span>
              </div>
            </div>

            {telemetry?.traffic_history && telemetry.traffic_history.length > 0 ? (
              <div className="mt-5 flex h-44 items-end gap-2 overflow-x-auto pb-2">
                {telemetry.traffic_history.map((pt, idx) => {
                  const reqHeight = Math.max(6, Math.round((pt.requests / maxTraffic) * 100));
                  const blkHeight =
                    pt.blocked > 0 ? Math.max(4, Math.round((pt.blocked / maxTraffic) * 100)) : 0;
                  return (
                    <div
                      key={`${pt.timestamp}-${idx}`}
                      className="flex min-w-[36px] flex-1 flex-col items-center gap-1"
                      title={`${pt.timestamp}: ${pt.requests} req / ${pt.blocked} blocked`}
                    >
                      <div className="flex h-32 w-full items-end justify-center gap-1">
                        <div
                          className="w-3 rounded-t-md bg-[#0F6B46]/80 transition-all"
                          style={{ height: `${reqHeight}%` }}
                        />
                        {blkHeight > 0 && (
                          <div
                            className="w-3 rounded-t-md bg-[#9E4221] transition-all"
                            style={{ height: `${blkHeight}%` }}
                          />
                        )}
                      </div>
                      <span className="truncate text-[10px] font-medium text-[#6F685A]">
                        {pt.timestamp}
                      </span>
                    </div>
                  );
                })}
              </div>
            ) : (
              <p className="py-8 text-center text-xs text-[#6F685A]">
                {isEn ? 'No traffic history recorded yet.' : 'Belum ada riwayat trafik tercatat.'}
              </p>
            )}
          </section>

          {/* Incoming IP Addresses Table */}
          <section className="veylix-card p-6">
            <h2 className="text-base font-extrabold text-[#2A261E]">
              {pickLocale(locale, 'Alamat IP Masuk (Top IPs)', 'Incoming IP Addresses (Top IPs)', 'عناوين IP الواردة (الأكثر طلباً)')}
            </h2>
            <div className="mt-4 overflow-x-auto">
              <table className="w-full text-left text-xs">
                <thead>
                  <tr className="border-b border-[#E4DEC9] text-[#6F685A]">
                    <th className="pb-3 font-semibold">{pickLocale(locale, 'IP Address', 'IP Address', 'عنوان IP')}</th>
                    <th className="pb-3 font-semibold">
                      {pickLocale(locale, 'Lokasi / Wilayah & ISP', 'Location / Region & ISP', 'الموقع / المنطقة ومزود الخدمة')}
                    </th>
                    <th className="pb-3 font-semibold">{isEn ? 'Requests' : 'Jumlah Request'}</th>
                    <th className="pb-3 font-semibold">RPS</th>
                    <th className="pb-3 font-semibold">Status</th>
                    <th className="pb-3 text-right font-semibold">{isEn ? 'Action' : 'Aksi'}</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-[#E4DEC9]/60">
                  {!telemetry?.top_ips || telemetry.top_ips.length === 0 ? (
                    <tr>
                      <td colSpan={6} className="py-6 text-center text-[#6F685A]">
                        {isEn ? 'No active IP traffic data.' : 'Belum ada data trafik IP aktif.'}
                      </td>
                    </tr>
                  ) : (
                    telemetry.top_ips.map((ipItem) => {
                      const ipAddr = ipItem.ip_address ?? ipItem.ip ?? '-';
                      const locationStr = formatGeoLocation(ipItem);
                      const reqCount = ipItem.requests_last_60s ?? ipItem.requests ?? 0;
                      const ipRps =
                        ipItem.rps ??
                        (ipItem.requests_last_10s !== undefined
                          ? Number((ipItem.requests_last_10s / 10).toFixed(1))
                          : '-');
                      const ipStatus =
                        ipItem.status ??
                        (ipItem.is_blocked
                          ? 'blocked'
                          : (ipItem.requests_last_10s ?? 0) >= 50
                            ? 'warning'
                            : 'normal');
                      const alreadyBlocked =
                        Boolean(ipItem.is_blocked) ||
                        ipStatus.toLowerCase() === 'blocked' ||
                        blockedIpSet.has(ipAddr);
                      return (
                        <tr key={ipAddr}>
                          <td className="py-3 font-mono font-semibold text-[#2A261E]">
                            {ipAddr}
                          </td>
                          <td className="py-3">
                            <div className="flex flex-wrap items-center gap-1.5 font-medium text-[#2A261E]">
                              {ipItem.country_code && (
                                <PastelBadge tone="ice">{ipItem.country_code}</PastelBadge>
                              )}
                              <span>{locationStr}</span>
                            </div>
                            <p className="mt-0.5 text-[11px] text-[#6F685A]">
                              {ipItem.isp?.trim() || '-'}
                            </p>
                          </td>
                          <td className="py-3 text-[#2A261E]">
                            {reqCount.toLocaleString()}
                          </td>
                          <td className="py-3 text-[#6F685A]">{ipRps}</td>
                          <td className="py-3">
                            <PastelBadge tone={getIpStatusTone(ipStatus)}>
                              {ipStatus}
                            </PastelBadge>
                          </td>
                          <td className="py-3 text-right">
                            <button
                              type="button"
                              disabled={alreadyBlocked || blockingIp === ipAddr}
                              onClick={() =>
                                handleBlockIp(ipAddr, `Quick block from Top IPs (${ipStatus})`)
                              }
                              className="inline-flex items-center gap-1 rounded-full border border-[#F6CCB9] bg-[#FCE8DF] px-3 py-1 text-[11px] font-bold text-[#9E4221] hover:bg-[#f9d7c7] disabled:opacity-50"
                            >
                              <Ban className="h-3 w-3" />
                              <span>
                                {alreadyBlocked
                                  ? isEn
                                    ? 'Blocked'
                                    : 'Diblokir'
                                  : isEn
                                    ? 'Block IP'
                                    : 'Blokir IP'}
                              </span>
                            </button>
                          </td>
                        </tr>
                      );
                    })
                  )}
                </tbody>
              </table>
            </div>
          </section>

          {/* WAF Events Log & Blocked IPs Manager (Full-Width Tabs) */}
          <section className="veylix-card p-6">
            <div className="flex flex-wrap items-center justify-between gap-3 border-b border-[#E4DEC9] pb-4">
              <div className="flex flex-wrap items-center gap-2">
                <button
                  type="button"
                  onClick={() => setWafSubTab('events')}
                  className={`inline-flex items-center gap-2 rounded-full px-4 py-2 text-xs font-bold transition-colors ${
                    wafSubTab === 'events'
                      ? 'bg-[#2A261E] text-[#FDE896]'
                      : 'border border-[#E4DEC9] bg-white text-[#5A5346] hover:bg-[#EAE4D6]/60'
                  }`}
                >
                  <ShieldAlert className="h-3.5 w-3.5" />
                  <span>
                    {pickLocale(locale, 'Log Kejadian WAF', 'WAF Events Log', 'سجل أحداث جدار الحماية (WAF)')} ({wafEvents.length})
                  </span>
                </button>
                <button
                  type="button"
                  onClick={() => setWafSubTab('blocked')}
                  className={`inline-flex items-center gap-2 rounded-full px-4 py-2 text-xs font-bold transition-colors ${
                    wafSubTab === 'blocked'
                      ? 'bg-[#2A261E] text-[#FDE896]'
                      : 'border border-[#E4DEC9] bg-white text-[#5A5346] hover:bg-[#EAE4D6]/60'
                  }`}
                >
                  <Ban className="h-3.5 w-3.5" />
                  <span>
                    {pickLocale(locale, 'Manajer IP Diblokir', 'Blocked IPs Manager', 'إدارة عناوين IP المحظورة')} ({blockedIps.length})
                  </span>
                </button>
              </div>
            </div>

            {wafSubTab === 'events' ? (
              <div className="mt-4 overflow-x-auto">
                <table className="w-full min-w-[920px] text-left text-xs">
                  <thead>
                    <tr className="border-b border-[#E4DEC9] text-[#6F685A]">
                      <th className="px-3 pb-3 font-semibold whitespace-nowrap">{pickLocale(locale, 'Waktu', 'Time', 'الوقت')}</th>
                      <th className="px-3 pb-3 font-semibold whitespace-nowrap">{pickLocale(locale, 'IP Address', 'IP Address', 'عنوان IP')}</th>
                      <th className="px-3 pb-3 font-semibold">{pickLocale(locale, 'Aktor / Mitra', 'Actor / Mitra', 'الفاعل / الشريك')}</th>
                      <th className="px-3 pb-3 font-semibold">{pickLocale(locale, 'Lokasi', 'Location', 'الموقع')}</th>
                      <th className="px-3 pb-3 font-semibold whitespace-nowrap">{pickLocale(locale, 'Tipe Serangan', 'Attack Type', 'نوع الهجوم')}</th>
                      <th className="px-3 pb-3 font-semibold">{pickLocale(locale, 'Severity', 'Severity', 'الخطورة')}</th>
                      <th className="px-3 pb-3 font-semibold">{pickLocale(locale, 'Path', 'Path', 'المسار')}</th>
                      <th className="px-3 pb-3 text-end font-semibold">{pickLocale(locale, 'Aksi', 'Action', 'الإجراء')}</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-[#E4DEC9]/60">
                    {wafEvents.length === 0 ? (
                      <tr>
                        <td colSpan={8} className="py-6 text-center text-[#6F685A]">
                          {isEn ? 'No WAF threats recorded.' : 'Tidak ada ancaman WAF tercatat.'}
                        </td>
                      </tr>
                    ) : (
                      wafEvents.map((ev) => {
                        const threatLabel = ev.threat_type ?? ev.attack_type ?? 'WAF';
                        const locationStr = formatGeoLocation(ev);
                        const ipBlocked = blockedIpSet.has(ev.ip_address);
                        const userSuspended = ev.user_id ? Boolean(suspendedUserIds[ev.user_id]) : false;
                        return (
                          <tr key={ev.id}>
                            <td className="px-3 py-3 whitespace-nowrap text-[#6F685A]">{formatDateTime(ev.created_at)}</td>
                            <td className="px-3 py-3 whitespace-nowrap font-mono font-semibold text-[#2A261E]">
                              {ev.ip_address}
                            </td>
                            <td className="px-3 py-3">
                              <div className="flex flex-wrap items-center gap-1.5">
                                <span className="font-semibold text-[#2A261E]">
                                  {ev.username?.trim() || 'Anonymous'}
                                </span>
                                {ev.role && (
                                  <PastelBadge tone={ev.role === 'agent' ? 'peach' : 'ice'}>
                                    {ev.role}
                                  </PastelBadge>
                                )}
                              </div>
                            </td>
                            <td className="px-3 py-3">
                              <div className="flex flex-wrap items-center gap-1.5 text-[#2A261E]">
                                {ev.country_code && (
                                  <PastelBadge tone="ice">{ev.country_code}</PastelBadge>
                                )}
                                <span>{locationStr}</span>
                              </div>
                            </td>
                            <td className="px-3 py-3 whitespace-nowrap">
                              <PastelBadge tone={getThreatTone(threatLabel)}>
                                <span className="font-mono">{threatLabel}</span>
                              </PastelBadge>
                            </td>
                            <td className="px-3 py-3 whitespace-nowrap">
                              <PastelBadge tone={getSeverityTone(ev.severity ?? 'low')}>
                                {ev.severity ?? 'low'}
                              </PastelBadge>
                            </td>
                            <td className="px-3 py-3 font-mono text-[#5A5346]">
                              {ev.method ? `${ev.method} ` : ''}
                              {ev.path}
                            </td>
                            <td className="px-3 py-3 text-right">
                              <div className="flex flex-wrap items-center justify-end gap-1.5">
                                {!ipBlocked && (
                                  <button
                                    type="button"
                                    disabled={blockingIp === ev.ip_address}
                                    onClick={() =>
                                      handleBlockIp(
                                        ev.ip_address,
                                        `Quick block from WAF Event (${threatLabel})`
                                      )
                                    }
                                    className="inline-flex items-center gap-1 rounded-full border border-[#F6CCB9] bg-[#FCE8DF] px-2.5 py-1 text-[11px] font-bold text-[#9E4221] hover:bg-[#f9d7c7] disabled:opacity-50"
                                  >
                                    <Ban className="h-3 w-3" />
                                    <span>{isEn ? 'Block IP' : 'Blokir IP'}</span>
                                  </button>
                                )}
                                {ev.user_id && (
                                  <button
                                    type="button"
                                    disabled={userSuspended || suspendingUserId === ev.user_id}
                                    onClick={() => handleSuspendUser(ev)}
                                    className="inline-flex items-center gap-1 rounded-full border border-[#F6CCB9] bg-[#2A261E] px-2.5 py-1 text-[11px] font-bold text-[#FDE896] hover:bg-[#3d372c] disabled:opacity-50"
                                  >
                                    <UserX className="h-3 w-3" />
                                    <span>
                                      {userSuspended
                                        ? isEn
                                          ? 'Suspended'
                                          : 'Disuspend'
                                        : isEn
                                          ? 'Suspend Account'
                                          : 'Suspend Akun'}
                                    </span>
                                  </button>
                                )}
                              </div>
                            </td>
                          </tr>
                        );
                      })
                    )}
                  </tbody>
                </table>
              </div>
            ) : (
              <div className="mt-5 grid grid-cols-1 gap-6 lg:grid-cols-3">
                <form
                  onSubmit={(e) => {
                    e.preventDefault();
                    handleBlockIp(blockIpInput, blockReasonInput);
                  }}
                  className="space-y-2.5 rounded-2xl border border-[#E4DEC9] bg-[#FBF9F4] p-4"
                >
                  <h3 className="text-xs font-extrabold text-[#2A261E]">
                    {isEn ? 'Manual IP Block' : 'Blokir IP Manual'}
                  </h3>
                  <input
                    type="text"
                    value={blockIpInput}
                    onChange={(e) => setBlockIpInput(e.target.value)}
                    placeholder={isEn ? 'IP Address (e.g. 103.10.20.30)' : 'Alamat IP (cth. 103.10.20.30)'}
                    required
                    className="w-full rounded-xl border border-[#E4DEC9] bg-white px-3 py-2 text-xs font-mono text-[#2A261E] focus:border-[#D9A404] focus:outline-none"
                  />
                  <input
                    type="text"
                    value={blockReasonInput}
                    onChange={(e) => setBlockReasonInput(e.target.value)}
                    placeholder={isEn ? 'Reason (e.g. DDoS Flood)' : 'Alasan (cth. DDoS Flood)'}
                    className="w-full rounded-xl border border-[#E4DEC9] bg-white px-3 py-2 text-xs text-[#2A261E] focus:border-[#D9A404] focus:outline-none"
                  />
                  <button
                    type="submit"
                    disabled={!blockIpInput.trim() || blockingIp !== null}
                    className="flex w-full items-center justify-center gap-1.5 rounded-full bg-[#2A261E] px-4 py-2 text-xs font-bold text-[#FDE896] hover:bg-[#3d372c] disabled:opacity-50"
                  >
                    <Ban className="h-3.5 w-3.5" />
                    <span>{isEn ? 'Block IP Manually' : 'Blokir IP Manual'}</span>
                  </button>
                </form>

                <div className="space-y-2.5 lg:col-span-2">
                  {blockedIps.length === 0 ? (
                    <p className="py-8 text-center text-xs text-[#6F685A]">
                      {isEn ? 'No blocked IPs.' : 'Tidak ada IP yang diblokir.'}
                    </p>
                  ) : (
                    blockedIps.map((b) => (
                      <div
                        key={b.ip_address}
                        className="flex items-center justify-between gap-2 rounded-2xl border border-[#E4DEC9] bg-white p-3.5"
                      >
                        <div className="min-w-0">
                          <p className="truncate font-mono text-xs font-bold text-[#2A261E]">
                            {b.ip_address}
                          </p>
                          <p className="truncate text-[11px] text-[#6F685A]">{b.reason}</p>
                        </div>
                        <button
                          type="button"
                          onClick={() => handleUnblockIp(b.ip_address)}
                          disabled={unblockingIp === b.ip_address}
                          className="inline-flex shrink-0 items-center gap-1 rounded-full border border-[#BCEAD3] bg-[#DFF5EA] px-3 py-1 text-[11px] font-bold text-[#0F6B46] hover:bg-[#c9eedc] disabled:opacity-50"
                        >
                          <Unlock className="h-3 w-3" />
                          <span>{isEn ? 'Unblock' : 'Buka Blokir'}</span>
                        </button>
                      </div>
                    ))
                  )}
                </div>
              </div>
            )}
          </section>
        </div>
      )}

      {/* TAB 2: ACTIVITY LOG */}
      {activeTab === 'activity' && (
        <section className="veylix-card p-6">
          <div className="flex flex-wrap items-center justify-between gap-3">
            <h2 className="text-base font-extrabold text-[#2A261E]">
              {pickLocale(locale, 'Log Aktivitas Pengguna & Sistem', 'User & System Activity Log', 'سجل نشاط المستخدمين والنظام')}
            </h2>

            <form
              onSubmit={(e) => {
                e.preventDefault();
                setActivityPage(1);
                loadActivityLogs(1, activitySearch);
              }}
              className="flex items-center gap-2"
            >
              <div className="relative">
                <Search className="pointer-events-none absolute start-3 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-[#6F685A]" />
                <input
                  type="text"
                  value={activitySearch}
                  onChange={(e) => setActivitySearch(e.target.value)}
                  placeholder={pickLocale(locale, 'Cari username, IP, atau path...', 'Search username, IP, or path...', 'ابحث عن اسم المستخدم أو IP أو المسار...')}
                  className="w-56 sm:w-64 rounded-full border border-[#E4DEC9] bg-white py-1.5 ps-8 pe-3 text-xs text-[#2A261E] focus:border-[#D9A404] focus:outline-none"
                />
              </div>
              <button
                type="submit"
                disabled={activityLoading}
                className="rounded-full bg-[#2A261E] px-4 py-1.5 text-xs font-bold text-[#FDE896]"
              >
                {pickLocale(locale, 'Cari', 'Search', 'بحث')}
              </button>
            </form>
          </div>

          <div className="mt-4 overflow-x-auto">
            <table className="w-full text-left text-xs">
              <thead>
                <tr className="border-b border-[#E4DEC9] text-[#6F685A]">
                  <th className="pb-3 font-semibold">{isEn ? 'Time' : 'Waktu'}</th>
                  <th className="pb-3 font-semibold">Username</th>
                  <th className="pb-3 font-semibold">Role</th>
                  <th className="pb-3 font-semibold">IP Address</th>
                  <th className="pb-3 font-semibold">{isEn ? 'Method & Path' : 'Method & Path'}</th>
                  <th className="pb-3 font-semibold">Status</th>
                  <th className="pb-3 font-semibold">Latency (ms)</th>
                  <th className="pb-3 font-semibold">User-Agent</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-[#E4DEC9]/60">
                {activityLogs.length === 0 ? (
                  <tr>
                    <td colSpan={8} className="py-8 text-center text-[#6F685A]">
                      {activityLoading
                        ? isEn
                          ? 'Loading activity logs...'
                          : 'Memuat log aktivitas...'
                        : isEn
                          ? 'No activity logs found.'
                          : 'Tidak ada log aktivitas ditemukan.'}
                    </td>
                  </tr>
                ) : (
                  activityLogs.map((log) => (
                    <tr key={log.id}>
                      <td className="py-3 whitespace-nowrap text-[#6F685A]">
                        {formatDateTime(log.created_at)}
                      </td>
                      <td className="py-3 font-semibold text-[#2A261E]">{log.username}</td>
                      <td className="py-3">
                        <PastelBadge tone="lavender">{log.role}</PastelBadge>
                      </td>
                      <td className="py-3 font-mono text-[#2A261E]">{log.ip_address}</td>
                      <td className="py-3 font-mono text-[#5A5346]">
                        <span className="font-bold">{log.method}</span> {log.path}
                      </td>
                      <td className="py-3">
                        <PastelBadge tone={getHttpStatusTone(log.status_code)}>
                          {log.status_code}
                        </PastelBadge>
                      </td>
                      <td className="py-3 font-mono text-[#2A261E]">{log.latency_ms} ms</td>
                      <td className="py-3 max-w-[200px] truncate text-[#6F685A]" title={log.user_agent}>
                        {log.user_agent}
                      </td>
                    </tr>
                  ))
                )}
              </tbody>
            </table>
          </div>

          <div className="mt-4 flex items-center justify-between text-xs text-[#6F685A]">
            <span>
              {isEn ? `Page ${activityPage} • Total ${activityTotal}` : `Halaman ${activityPage} • Total ${activityTotal}`}
            </span>
            <div className="flex items-center gap-2">
              <button
                type="button"
                disabled={activityPage <= 1 || activityLoading}
                onClick={() => setActivityPage((p) => Math.max(1, p - 1))}
                className="inline-flex items-center gap-1 rounded-full border border-[#E4DEC9] bg-white px-3 py-1 font-semibold text-[#2A261E] disabled:opacity-40"
              >
                <ChevronLeft className="h-3.5 w-3.5" />
                {isEn ? 'Prev' : 'Seb'}
              </button>
              <button
                type="button"
                disabled={activityPage * activityLimit >= activityTotal || activityLoading}
                onClick={() => setActivityPage((p) => p + 1)}
                className="inline-flex items-center gap-1 rounded-full border border-[#E4DEC9] bg-white px-3 py-1 font-semibold text-[#2A261E] disabled:opacity-40"
              >
                {isEn ? 'Next' : 'Brk'}
                <ChevronRight className="h-3.5 w-3.5" />
              </button>
            </div>
          </div>
        </section>
      )}

      {/* TAB 3: DATABASE EXPLORER & CRUD */}
      {activeTab === 'database' && (
        <section className="veylix-card p-6">
          <div className="flex flex-wrap items-center justify-between gap-3">
            <div className="flex flex-wrap items-center gap-3">
              <label htmlFor="db-table-select" className="text-xs font-bold text-[#2A261E]">
                {pickLocale(locale, 'Pilih Tabel:', 'Select Table:', 'اختر الجدول:')}
              </label>
              <select
                id="db-table-select"
                aria-label={pickLocale(locale, 'Pilih Tabel Database', 'Select Database Table', 'اختر جدول قاعدة البيانات')}
                value={selectedTable}
                onChange={(e) => {
                  setSelectedTable(e.target.value);
                  setDbPage(1);
                }}
                className="rounded-full border border-[#E4DEC9] bg-white px-4 py-1.5 text-xs font-semibold text-[#2A261E] focus:border-[#D9A404] focus:outline-none"
              >
                {dbTables.map((t) => (
                  <option key={t} value={t}>
                    {t}
                  </option>
                ))}
              </select>
            </div>

            <div className="flex items-center gap-2">
              <button
                type="button"
                onClick={() => selectedTable && loadDbRows(selectedTable, dbPage)}
                disabled={dbLoading || !selectedTable}
                className="inline-flex items-center gap-1.5 rounded-full border border-[#E4DEC9] bg-white px-3.5 py-1.5 text-xs font-bold text-[#2A261E]"
              >
                <RefreshCw className={`h-3.5 w-3.5 ${dbLoading ? 'animate-spin' : ''}`} />
                <span>{pickLocale(locale, 'Segarkan', 'Refresh', 'تحديث')}</span>
              </button>
              <button
                type="button"
                disabled={!selectedTable}
                onClick={openCreateModal}
                className="inline-flex items-center gap-1.5 rounded-full bg-[#2A261E] px-4 py-1.5 text-xs font-bold text-[#FDE896] hover:bg-[#3d372c] disabled:opacity-50"
              >
                <Plus className="h-3.5 w-3.5" />
                <span>{pickLocale(locale, '+ Tambah Baris', '+ Add Row', '+ إضافة صف')}</span>
              </button>
            </div>
          </div>

          <div className="mt-4 overflow-x-auto">
            <table className="w-full text-left text-xs">
              <thead>
                <tr className="border-b border-[#E4DEC9] text-[#6F685A]">
                  {dbColumns.map((col) => (
                    <th key={col} className="pb-3 pr-4 font-semibold whitespace-nowrap">
                      {col}
                    </th>
                  ))}
                  {dbColumns.length > 0 && (
                    <th className="pb-3 text-right font-semibold">{isEn ? 'Actions' : 'Aksi'}</th>
                  )}
                </tr>
              </thead>
              <tbody className="divide-y divide-[#E4DEC9]/60">
                {!dbRowsData || dbRowsData.rows.length === 0 ? (
                  <tr>
                    <td
                      colSpan={Math.max(1, dbColumns.length + 1)}
                      className="py-8 text-center text-[#6F685A]"
                    >
                      {dbLoading
                        ? isEn
                          ? 'Loading rows...'
                          : 'Memuat baris...'
                        : isEn
                          ? 'No rows in this table.'
                          : 'Tidak ada baris pada tabel ini.'}
                    </td>
                  </tr>
                ) : (
                  dbRowsData.rows.map((row, rIdx) => {
                    const rowId = String(row[primaryKey] ?? rIdx);
                    return (
                      <tr key={rowId}>
                        {dbColumns.map((col) => (
                          <td
                            key={col}
                            className="py-3 pr-4 max-w-[220px] truncate font-mono text-[#2A261E]"
                            title={String(row[col] ?? '')}
                          >
                            {row[col] === null || row[col] === undefined ? '-' : String(row[col])}
                          </td>
                        ))}
                        <td className="py-3 text-right whitespace-nowrap">
                          <div className="inline-flex items-center gap-1.5">
                            <button
                              type="button"
                              onClick={() => openEditModal(row)}
                              className="inline-flex items-center gap-1 rounded-full border border-[#E4DEC9] bg-white px-2.5 py-1 text-[11px] font-bold text-[#2A261E] hover:bg-[#FDE896]/60"
                            >
                              <Pencil className="h-3 w-3" />
                              <span>Edit</span>
                            </button>
                            <button
                              type="button"
                              disabled={dbDeletingId === rowId}
                              onClick={() => handleDeleteDbRow(row)}
                              className="inline-flex items-center gap-1 rounded-full border border-[#F6CCB9] bg-[#FCE8DF] px-2.5 py-1 text-[11px] font-bold text-[#9E4221] hover:bg-[#f9d7c7] disabled:opacity-50"
                            >
                              <Trash2 className="h-3 w-3" />
                              <span>{isEn ? 'Delete' : 'Hapus'}</span>
                            </button>
                          </div>
                        </td>
                      </tr>
                    );
                  })
                )}
              </tbody>
            </table>
          </div>

          {dbRowsData && (
            <div className="mt-4 flex items-center justify-between text-xs text-[#6F685A]">
              <span>
                {isEn
                  ? `Page ${dbPage} • Total ${dbRowsData.total} rows`
                  : `Halaman ${dbPage} • Total ${dbRowsData.total} baris`}
              </span>
              <div className="flex items-center gap-2">
                <button
                  type="button"
                  disabled={dbPage <= 1 || dbLoading}
                  onClick={() => setDbPage((p) => Math.max(1, p - 1))}
                  className="inline-flex items-center gap-1 rounded-full border border-[#E4DEC9] bg-white px-3 py-1 font-semibold text-[#2A261E] disabled:opacity-40"
                >
                  <ChevronLeft className="h-3.5 w-3.5" />
                  {isEn ? 'Prev' : 'Seb'}
                </button>
                <button
                  type="button"
                  disabled={dbPage * dbLimit >= dbRowsData.total || dbLoading}
                  onClick={() => setDbPage((p) => p + 1)}
                  className="inline-flex items-center gap-1 rounded-full border border-[#E4DEC9] bg-white px-3 py-1 font-semibold text-[#2A261E] disabled:opacity-40"
                >
                  {isEn ? 'Next' : 'Brk'}
                  <ChevronRight className="h-3.5 w-3.5" />
                </button>
              </div>
            </div>
          )}
        </section>
      )}

      {/* TAB 4: RBAC & MENU ACCESS (admin_it only) */}
      {isAdminIT && activeTab === 'rbac' && (
        <section className="veylix-card p-6 space-y-5">
          <div className="flex flex-wrap items-center justify-between gap-3">
            <div>
              <h2 className="text-lg font-extrabold text-[#2A261E]">
                {pickLocale(locale, 'Matriks RBAC & Akses Menu Dinamis', 'Dynamic RBAC Menu Matrix', 'مصفوفة صلاحيات RBAC والقوائم الديناميكية')}
              </h2>
              <p className="text-xs text-[#6F685A]">
                {pickLocale(
                  locale,
                  'Kelola akses menu sidebar & rute per peran. Akses Admin IT ke Pusat IT dikunci permanen.',
                  'Manage sidebar & route access per role. Admin IT access to IT Center is permanently locked.',
                  'إدارة صلاحيات القائمة الجانبية والمسارات لكل دور. وصول مسؤول تقنية المعلومات إلى مركز IT مقفل بشكل دائم.'
                )}
              </p>
            </div>

            <div className="flex flex-wrap items-center gap-2">
              <button
                type="button"
                onClick={handleResetDefaultMitra}
                disabled={rbacLoading || !rbacMatrix}
                className="inline-flex items-center gap-1.5 rounded-full border border-[#E4DEC9] bg-white px-4 py-2 text-xs font-bold text-[#5A5346] hover:bg-[#EAE4D6]/60 disabled:opacity-50"
              >
                <RotateCcw className="h-3.5 w-3.5" />
                <span>{pickLocale(locale, 'Reset Default Mitra', 'Reset Default Mitra', 'إعادة تعيين الشريك الافتراضي')}</span>
              </button>
              <button
                type="button"
                onClick={handleSaveRbac}
                disabled={rbacSaving || rbacLoading || !rbacMatrix}
                className="inline-flex items-center gap-1.5 rounded-full bg-[#2A261E] px-5 py-2 text-xs font-bold text-[#FDE896] hover:opacity-90 disabled:opacity-50"
              >
                <Save className="h-3.5 w-3.5" />
                <span>
                  {rbacSaving
                    ? pickLocale(locale, 'Menyimpan...', 'Saving...', 'جارٍ الحفظ...')
                    : pickLocale(locale, 'Simpan Perubahan RBAC', 'Save RBAC Changes', 'حفظ تغييرات الصلاحيات')}
                </span>
              </button>
            </div>
          </div>

          {rbacLoading ? (
            <div className="py-10 text-center text-xs font-medium text-[#6F685A]">
              {pickLocale(locale, 'Memuat matriks RBAC...', 'Loading RBAC matrix...', 'جارٍ تحميل مصفوفة الصلاحيات...')}
            </div>
          ) : rbacMatrix ? (
            <div className="overflow-x-auto rounded-2xl border border-[#E4DEC9] bg-white">
              <table className="w-full text-left text-xs">
                <thead className="border-b border-[#E4DEC9] bg-[#FBF9F4] text-[#6F685A]">
                  <tr>
                    <th className="px-4 py-3 font-bold">
                      {pickLocale(locale, 'Menu / Rute', 'Menu / Route', 'القائمة / المسار')}
                    </th>
                    <th className="px-3 py-3 font-bold">
                      {pickLocale(locale, 'Grup', 'Group', 'المجموعة')}
                    </th>
                    {rbacMatrix.roles.map((r) => (
                      <th key={r.key} className="px-4 py-3 text-center font-bold">
                        <div className="text-[#2A261E]">{isEn ? r.label_en : r.label}</div>
                        <div className="text-[10px] font-normal text-[#6F685A]">{r.key}</div>
                      </th>
                    ))}
                  </tr>
                </thead>
                <tbody className="divide-y divide-[#EFECE3]">
                  {rbacMatrix.menus.map((menu) => (
                    <tr key={menu.key} className="hover:bg-[#FBF9F4]/70">
                      <td className="px-4 py-3 font-semibold text-[#2A261E]">
                        <div>{isEn ? menu.label_en : menu.label}</div>
                        <div className="font-mono text-[10px] text-[#6F685A]">{menu.key}</div>
                      </td>
                      <td className="px-3 py-3">
                        <span className="rounded-full bg-[#EAE4D6] px-2.5 py-0.5 text-[10px] font-bold uppercase text-[#5A5346]">
                          {menu.group}
                        </span>
                      </td>
                      {rbacMatrix.roles.map((r) => {
                        const isLocked = r.key === 'admin_it' && menu.key === 'admin_it';
                        const checked = isLocked
                          ? true
                          : Boolean(rbacPermissions[r.key]?.[menu.key]);
                        return (
                          <td key={`${r.key}-${menu.key}`} className="px-4 py-3 text-center">
                            <label className="inline-flex items-center justify-center gap-1">
                              <input
                                type="checkbox"
                                checked={checked}
                                disabled={isLocked}
                                aria-label={`${r.key}-${menu.key}`}
                                data-testid={`rbac-toggle-${r.key}-${menu.key}`}
                                onChange={() => handleToggleRbac(r.key, menu.key)}
                                className="h-4 w-4 accent-[#2A261E] cursor-pointer disabled:cursor-not-allowed disabled:opacity-60"
                              />
                              {isLocked && (
                                <Lock className="h-3 w-3 text-[#8A6100]" aria-label="Locked" />
                              )}
                            </label>
                          </td>
                        );
                      })}
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          ) : (
            <div className="py-8 text-center text-xs text-[#6F685A]">
              {isEn ? 'No RBAC configuration found.' : 'Konfigurasi RBAC tidak tersedia.'}
            </div>
          )}
        </section>
      )}

      {/* Database Add / Edit Row Modal */}
      {dbModalMode && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-[#2A261E]/40 p-4 backdrop-blur-xs">
          <div className="veylix-card w-full max-w-lg p-6">
            <div className="flex items-center justify-between border-b border-[#E4DEC9] pb-3">
              <h3 className="text-base font-extrabold text-[#2A261E]">
                {dbModalMode === 'create'
                  ? isEn
                    ? `Add Row to ${selectedTable}`
                    : `Tambah Baris ke ${selectedTable}`
                  : isEn
                    ? `Edit Row (${dbEditingId})`
                    : `Edit Baris (${dbEditingId})`}
              </h3>
              <button
                type="button"
                aria-label="Close Modal"
                onClick={() => setDbModalMode(null)}
                className="rounded-full p-1 text-[#6F685A] hover:bg-[#EAE4D6]"
              >
                <X className="h-4 w-4" />
              </button>
            </div>

            <form onSubmit={handleSaveDbRow} className="mt-4 max-h-[60vh] space-y-3 overflow-y-auto pr-1">
              {Object.keys(dbFormValues).map((col) => (
                <div key={col}>
                  <label className="mb-1 block text-xs font-semibold text-[#6F685A]">
                    {col}
                  </label>
                  <input
                    type="text"
                    value={dbFormValues[col] ?? ''}
                    disabled={dbModalMode === 'edit' && col === primaryKey}
                    onChange={(e) =>
                      setDbFormValues((prev) => ({ ...prev, [col]: e.target.value }))
                    }
                    className="w-full rounded-xl border border-[#E4DEC9] bg-white px-3 py-2 text-xs font-mono text-[#2A261E] focus:border-[#D9A404] focus:outline-none disabled:bg-[#EAE4D6]/60"
                  />
                </div>
              ))}

              <div className="flex justify-end gap-2 pt-3">
                <button
                  type="button"
                  onClick={() => setDbModalMode(null)}
                  className="rounded-full border border-[#E4DEC9] bg-white px-4 py-2 text-xs font-bold text-[#5A5346]"
                >
                  {isEn ? 'Cancel' : 'Batal'}
                </button>
                <button
                  type="submit"
                  disabled={dbSaving}
                  className="rounded-full bg-[#2A261E] px-5 py-2 text-xs font-bold text-[#FDE896] disabled:opacity-50"
                >
                  {dbSaving
                    ? isEn
                      ? 'Saving...'
                      : 'Menyimpan...'
                    : isEn
                      ? 'Save'
                      : 'Simpan'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  );
};
