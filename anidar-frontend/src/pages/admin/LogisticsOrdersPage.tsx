import React, { useEffect, useMemo, useState } from 'react';
import {
  Truck,
  Package,
  CheckCircle2,
  Clock,
  RefreshCw,
  AlertCircle,
  Search,
  Edit3,
  X,
} from 'lucide-react';
import { api, extractErrorMessage } from '../../lib/api';
import { formatDateTime, formatIDR } from '../../lib/format';
import { PastelBadge } from '../../components/VeylixBadges';
import type {
  ApiEnvelope,
  ShippingStatus,
  ShopOrder,
  UpdateShippingRequest,
} from '../../types/api';

const COURIER_PRESETS = ['JNE', 'J&T', 'SiCepat'];

function renderShippingBadge(status: string) {
  const normalized = status.toLowerCase();
  if (normalized === 'delivered') {
    return (
      <PastelBadge tone="mint">
        <CheckCircle2 className="h-3.5 w-3.5" />
        <span>delivered</span>
      </PastelBadge>
    );
  }
  if (normalized === 'shipped') {
    return (
      <PastelBadge tone="ice">
        <Truck className="h-3.5 w-3.5" />
        <span>shipped</span>
      </PastelBadge>
    );
  }
  return (
    <PastelBadge tone="amber">
      <Clock className="h-3.5 w-3.5" />
      <span>processing</span>
    </PastelBadge>
  );
}

export const LogisticsOrdersPage: React.FC = () => {
  const [orders, setOrders] = useState<ShopOrder[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [successMsg, setSuccessMsg] = useState<string | null>(null);

  const [statusFilter, setStatusFilter] = useState<string>('all');
  const [searchQuery, setSearchQuery] = useState<string>('');

  const [editingOrder, setEditingOrder] = useState<ShopOrder | null>(null);
  const [shippingStatus, setShippingStatus] = useState<ShippingStatus>('shipped');
  const [courier, setCourier] = useState<string>('JNE');
  const [trackingNumber, setTrackingNumber] = useState<string>('');
  const [saving, setSaving] = useState(false);

  const loadOrders = async () => {
    setLoading(true);
    setError(null);
    try {
      const res = await api.get<ApiEnvelope<ShopOrder[] | { items: ShopOrder[] }>>(
        '/admin/shop/orders'
      );
      const payload = res.data.data;
      if (Array.isArray(payload)) {
        setOrders(payload);
      } else if (payload && Array.isArray(payload.items)) {
        setOrders(payload.items);
      } else {
        setOrders([]);
      }
    } catch (err) {
      setError(extractErrorMessage(err, 'Gagal memuat daftar pesanan logistik'));
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadOrders();
  }, []);

  const openUpdateModal = (order: ShopOrder) => {
    setEditingOrder(order);
    const normalizedStatus = (order.shipping_status ?? '').toLowerCase();
    if (
      normalizedStatus === 'delivered' ||
      normalizedStatus === 'shipped' ||
      normalizedStatus === 'processing'
    ) {
      setShippingStatus(normalizedStatus as ShippingStatus);
    } else {
      setShippingStatus('processing');
    }
    setCourier(order.courier_name || order.courier || 'JNE');
    setTrackingNumber(order.tracking_number || '');
    setError(null);
    setSuccessMsg(null);
  };

  const handleSaveShipping = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!editingOrder) return;

    setSaving(true);
    setError(null);
    setSuccessMsg(null);

    const payload: UpdateShippingRequest = {
      shipping_status: shippingStatus,
      courier: courier.trim() || undefined,
      tracking_number: trackingNumber.trim() || undefined,
    };

    try {
      await api.patch(`/admin/shop/orders/${editingOrder.id}/shipping`, payload);
      setOrders((prev) =>
        prev.map((item) =>
          item.id === editingOrder.id
            ? {
                ...item,
                shipping_status: shippingStatus,
                courier: courier.trim() || item.courier,
                tracking_number: trackingNumber.trim() || item.tracking_number,
              }
            : item
        )
      );
      setSuccessMsg(
        `Pengiriman order ${editingOrder.order_no} diperbarui ke status "${shippingStatus}".`
      );
      setEditingOrder(null);
    } catch (err) {
      setError(extractErrorMessage(err, 'Gagal memperbarui status pengiriman'));
    } finally {
      setSaving(false);
    }
  };

  const filteredOrders = useMemo(() => {
    const q = searchQuery.trim().toLowerCase();
    return orders.filter((o) => {
      const status = (o.shipping_status ?? '').toLowerCase();
      const matchStatus =
        statusFilter === 'all' || status === statusFilter;
      const matchQuery =
        !q ||
        (o.order_no ?? '').toLowerCase().includes(q) ||
        (o.user?.name ?? o.customer_name ?? '').toLowerCase().includes(q) ||
        (o.tracking_number ?? '').toLowerCase().includes(q);
      return matchStatus && matchQuery;
    });
  }, [orders, statusFilter, searchQuery]);

  const processingCount = orders.filter(
    (o) => (o.shipping_status ?? '').toLowerCase() === 'processing'
  ).length;
  const shippedCount = orders.filter(
    (o) => (o.shipping_status ?? '').toLowerCase() === 'shipped'
  ).length;
  const deliveredCount = orders.filter(
    (o) => (o.shipping_status ?? '').toLowerCase() === 'delivered'
  ).length;

  return (
    <div className="space-y-6">
      <section className="veylix-card p-6">
        <div className="flex flex-wrap items-center justify-between gap-4">
          <div>
            <PastelBadge tone="ice">
              <Truck className="h-3.5 w-3.5" />
              <span>Manajemen Logistik &amp; Kurir</span>
            </PastelBadge>
            <h1 className="mt-2 text-2xl font-extrabold text-[#2A261E]">
              Logistik Pengiriman Perlengkapan
            </h1>
            <p className="mt-1 text-sm text-[#6F685A]">
              Kelola status pengiriman pesanan perlengkapan ibadah, penugasan kurir (JNE/J&amp;T/SiCepat), dan input nomor resi.
            </p>
          </div>

          <button
            type="button"
            onClick={loadOrders}
            disabled={loading}
            className="inline-flex items-center gap-1.5 rounded-full border border-[#E4DEC9] bg-white px-4 py-2 text-xs font-bold text-[#2A261E]"
          >
            <RefreshCw className={`h-3.5 w-3.5 ${loading ? 'animate-spin' : ''}`} />
            Segarkan
          </button>
        </div>

        {/* Summary KPI Cards */}
        <div className="mt-5 grid grid-cols-2 gap-3 sm:grid-cols-4">
          <div className="rounded-2xl border border-[#E4DEC9] bg-white p-4">
            <p className="text-xs font-semibold text-[#6F685A]">Total Pesanan</p>
            <p className="mt-1 text-2xl font-extrabold text-[#2A261E]">{orders.length}</p>
          </div>
          <div className="rounded-2xl border border-[#F5DF8A] bg-[#FDF2C5]/60 p-4">
            <p className="text-xs font-semibold text-[#8A6100]">Processing</p>
            <p className="mt-1 text-2xl font-extrabold text-[#8A6100]">{processingCount}</p>
          </div>
          <div className="rounded-2xl border border-[#C5E0F6] bg-[#E3F0FB]/60 p-4">
            <p className="text-xs font-semibold text-[#1B5E91]">Shipped</p>
            <p className="mt-1 text-2xl font-extrabold text-[#1B5E91]">{shippedCount}</p>
          </div>
          <div className="rounded-2xl border border-[#BCEAD3] bg-[#DFF5EA]/60 p-4">
            <p className="text-xs font-semibold text-[#0F6B46]">Delivered</p>
            <p className="mt-1 text-2xl font-extrabold text-[#0F6B46]">{deliveredCount}</p>
          </div>
        </div>

        {error && (
          <div className="mt-4 flex items-center gap-2 rounded-2xl border border-[#F6CCB9] bg-[#FCE8DF] px-4 py-3 text-sm font-medium text-[#9E4221]">
            <AlertCircle className="h-4 w-4 shrink-0" />
            <span>{error}</span>
          </div>
        )}

        {successMsg && (
          <div
            data-testid="logistics-success-banner"
            className="mt-4 flex items-center gap-2 rounded-2xl border border-[#BCEAD3] bg-[#DFF5EA] px-4 py-3 text-sm font-semibold text-[#0F6B46]"
          >
            <CheckCircle2 className="h-4 w-4 shrink-0" />
            <span>{successMsg}</span>
          </div>
        )}
      </section>

      {/* Filter & Orders Table */}
      <section className="veylix-card p-6 space-y-4">
        <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
          <div className="flex flex-wrap gap-1.5">
            {[
              { value: 'all', label: 'Semua Status' },
              { value: 'processing', label: 'Processing' },
              { value: 'shipped', label: 'Shipped' },
              { value: 'delivered', label: 'Delivered' },
            ].map((tab) => (
              <button
                key={tab.value}
                type="button"
                onClick={() => setStatusFilter(tab.value)}
                className={`rounded-full px-3.5 py-1.5 text-xs font-bold transition-colors ${
                  statusFilter === tab.value
                    ? 'bg-[#FDE896] text-[#2A261E]'
                    : 'border border-[#E4DEC9] bg-white text-[#6F685A]'
                }`}
              >
                {tab.label}
              </button>
            ))}
          </div>

          <div className="relative w-full sm:w-72">
            <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-[#6F685A]" />
            <input
              type="text"
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              placeholder="Cari no. order, nama, atau resi..."
              className="veylix-input w-full py-2 pl-9 pr-3 text-xs font-medium"
            />
          </div>
        </div>

        {loading ? (
          <p className="py-8 text-center text-sm text-[#6F685A]">
            Memuat data pesanan logistik...
          </p>
        ) : filteredOrders.length === 0 ? (
          <div className="rounded-2xl border border-dashed border-[#E4DEC9] bg-white/60 p-8 text-center">
            <Package className="mx-auto h-10 w-10 text-[#6F685A]/60" />
            <p className="mt-2 text-sm font-bold text-[#2A261E]">
              Tidak ada pesanan yang sesuai filter
            </p>
          </div>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full min-w-[780px] text-left text-xs">
              <thead>
                <tr className="border-b border-[#E4DEC9] text-[#6F685A]">
                  <th className="py-3 pr-4 font-bold">No. Order &amp; Tanggal</th>
                  <th className="py-3 pr-4 font-bold">Penerima &amp; Alamat</th>
                  <th className="py-3 pr-4 font-bold">Total</th>
                  <th className="py-3 pr-4 font-bold">Kurir &amp; Resi</th>
                  <th className="py-3 pr-4 font-bold">Status</th>
                  <th className="py-3 text-right font-bold">Aksi</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-[#E4DEC9]/60">
                {filteredOrders.map((order) => (
                  <tr key={order.id} className="hover:bg-[#EAE4D6]/25">
                    <td className="py-3.5 pr-4">
                      <p className="font-mono font-extrabold text-[#2A261E]">
                        {order.order_no}
                      </p>
                      <p className="text-[11px] text-[#6F685A]">
                        {formatDateTime(order.created_at)}
                      </p>
                    </td>
                    <td className="py-3.5 pr-4 max-w-[260px]">
                      <p className="font-bold text-[#2A261E]">
                        {order.customer_name || 'Mitra / Jamaah'}
                      </p>
                      <p className="truncate text-[11px] text-[#6F685A]">
                        {order.shipping_address}
                      </p>
                    </td>
                    <td className="py-3.5 pr-4 font-extrabold text-[#2A261E]">
                      {formatIDR(order.total_amount)}
                    </td>
                    <td className="py-3.5 pr-4">
                      <p className="font-bold text-[#2A261E]">
                        {order.courier || '-'}
                      </p>
                      <p className="font-mono text-[11px] text-[#1B5E91]">
                        {order.tracking_number || 'Belum ada resi'}
                      </p>
                    </td>
                    <td className="py-3.5 pr-4">
                      {renderShippingBadge(order.shipping_status)}
                    </td>
                    <td className="py-3.5 text-right">
                      <button
                        type="button"
                        onClick={() => openUpdateModal(order)}
                        className="inline-flex items-center gap-1.5 rounded-xl bg-[#FDE896] px-3 py-1.5 text-xs font-extrabold text-[#2A261E] hover:bg-[#f7dc73]"
                      >
                        <Edit3 className="h-3.5 w-3.5" />
                        <span>Update Pengiriman</span>
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </section>

      {/* Compact Update Shipping Modal */}
      {editingOrder && (
        <div
          className="fixed inset-0 z-50 flex items-center justify-center bg-[#2A261E]/45 p-4 backdrop-blur-xs"
          role="dialog"
          aria-modal="true"
          aria-labelledby="modal-shipping-title"
        >
          <div className="veylix-card w-full max-w-md p-6 shadow-2xl">
            <div className="flex items-center justify-between border-b border-[#E4DEC9] pb-3">
              <div>
                <h2
                  id="modal-shipping-title"
                  className="text-base font-extrabold text-[#2A261E]"
                >
                  Update Pengiriman
                </h2>
                <p className="font-mono text-xs text-[#6F685A]">
                  {editingOrder.order_no}
                </p>
              </div>
              <button
                type="button"
                aria-label="Tutup modal"
                onClick={() => setEditingOrder(null)}
                className="rounded-full p-1.5 text-[#6F685A] hover:bg-[#EAE4D6]"
              >
                <X className="h-4 w-4" />
              </button>
            </div>

            <form onSubmit={handleSaveShipping} className="mt-4 space-y-4">
              <div>
                <label
                  htmlFor="shipping-status-select"
                  className="block text-xs font-bold text-[#2A261E]"
                >
                  Status Pengiriman
                </label>
                <select
                  id="shipping-status-select"
                  value={shippingStatus}
                  onChange={(e) => setShippingStatus(e.target.value as ShippingStatus)}
                  className="veylix-input mt-1.5 w-full px-3 py-2 text-xs font-semibold"
                >
                  <option value="processing">processing (Sedang Dikemas)</option>
                  <option value="shipped">shipped (Dikirim via Kurir)</option>
                  <option value="delivered">delivered (Sudah Diterima)</option>
                </select>
              </div>

              <div>
                <label
                  htmlFor="courier-input"
                  className="block text-xs font-bold text-[#2A261E]"
                >
                  Nama Kurir
                </label>
                <div className="mt-1.5 flex gap-1.5">
                  {COURIER_PRESETS.map((preset) => (
                    <button
                      key={preset}
                      type="button"
                      onClick={() => setCourier(preset)}
                      className={`rounded-full px-3 py-1 text-[11px] font-bold ${
                        courier === preset
                          ? 'bg-[#FDE896] text-[#2A261E]'
                          : 'border border-[#E4DEC9] bg-white text-[#6F685A]'
                      }`}
                    >
                      {preset}
                    </button>
                  ))}
                </div>
                <input
                  id="courier-input"
                  type="text"
                  value={courier}
                  onChange={(e) => setCourier(e.target.value)}
                  placeholder="JNE / J&T / SiCepat"
                  className="veylix-input mt-2 w-full px-3 py-2 text-xs font-medium"
                />
              </div>

              <div>
                <label
                  htmlFor="tracking-number-input"
                  className="block text-xs font-bold text-[#2A261E]"
                >
                  Nomor Resi
                </label>
                <input
                  id="tracking-number-input"
                  type="text"
                  value={trackingNumber}
                  onChange={(e) => setTrackingNumber(e.target.value)}
                  placeholder="Contoh: JNE-882910394"
                  className="veylix-input mt-1.5 w-full px-3 py-2 font-mono text-xs font-medium"
                />
              </div>

              <div className="flex justify-end gap-2 pt-2">
                <button
                  type="button"
                  onClick={() => setEditingOrder(null)}
                  className="rounded-xl border border-[#E4DEC9] bg-white px-4 py-2 text-xs font-bold text-[#6F685A]"
                >
                  Batal
                </button>
                <button
                  type="submit"
                  disabled={saving}
                  className="rounded-xl bg-[#2A261E] px-4 py-2 text-xs font-extrabold text-[#FDE896] hover:opacity-95 disabled:opacity-50"
                >
                  {saving ? 'Menyimpan...' : 'Simpan Pengiriman'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  );
};
