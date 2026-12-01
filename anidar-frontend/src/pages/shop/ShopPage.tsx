import React, { useEffect, useMemo, useState } from 'react';
import {
  ShoppingBag,
  ShoppingCart,
  Search,
  Plus,
  Minus,
  Trash2,
  Package,
  Truck,
  CheckCircle2,
  Clock,
  BookOpen,
  Briefcase,
  Sparkles,
  Shirt,
  Compass,
  Wallet,
  Building2,
  AlertCircle,
  RefreshCw,
  CreditCard,
} from 'lucide-react';
import { api, extractErrorMessage } from '../../lib/api';
import { formatDateTime, formatIDR } from '../../lib/format';
import { openMidtransSnap, type MidtransSnapResponse } from '../../lib/midtrans';
import { PastelBadge } from '../../components/VeylixBadges';
import { useAuthStore } from '../../store/authStore';
import type {
  ApiEnvelope,
  CreateShopOrderRequest,
  ShopOrder,
  ShopPaymentMethod,
  ShopProduct,
} from '../../types/api';

interface CartItem {
  product: ShopProduct;
  quantity: number;
}

const CATEGORY_OPTIONS: Array<{ value: string; label: string }> = [
  { value: 'all', label: 'Semua' },
  { value: 'pakaian_ibadah', label: 'Pakaian Ibadah' },
  { value: 'tas_koper', label: 'Koper' },
  { value: 'aksesoris', label: 'Aksesoris' },
  { value: 'buku_panduan', label: 'Buku Doa' },
  { value: 'paket_lengkap', label: 'Paket Lengkap' },
];

const CATEGORY_LABELS: Record<string, string> = {
  pakaian_ibadah: 'Pakaian Ibadah',
  tas_koper: 'Koper',
  ihram: 'Ihram',
  mukena: 'Mukena',
  koper: 'Koper',
  aksesoris: 'Aksesoris',
  buku_panduan: 'Buku Doa',
  buku_doa: 'Buku Doa',
  paket_lengkap: 'Paket Lengkap',
};

const CATEGORY_TONES: Record<string, 'mint' | 'ice' | 'lavender' | 'peach' | 'amber'> = {
  pakaian_ibadah: 'amber',
  tas_koper: 'ice',
  ihram: 'amber',
  mukena: 'lavender',
  koper: 'ice',
  aksesoris: 'mint',
  buku_panduan: 'peach',
  buku_doa: 'peach',
  paket_lengkap: 'lavender',
};

function renderCategoryIcon(category: string) {
  switch (category) {
    case 'ihram':
      return <Shirt className="h-9 w-9 text-[#8A6100]" />;
    case 'mukena':
      return <Sparkles className="h-9 w-9 text-[#5A3A99]" />;
    case 'koper':
      return <Briefcase className="h-9 w-9 text-[#1B5E91]" />;
    case 'buku_doa':
      return <BookOpen className="h-9 w-9 text-[#9E4221]" />;
    default:
      return <Compass className="h-9 w-9 text-[#0F6B46]" />;
  }
}

function renderShippingBadge(status: string) {
  const normalized = status.toLowerCase();
  if (normalized === 'delivered') {
    return (
      <PastelBadge tone="mint">
        <CheckCircle2 className="h-3.5 w-3.5" />
        <span>Terkirim (delivered)</span>
      </PastelBadge>
    );
  }
  if (normalized === 'shipped') {
    return (
      <PastelBadge tone="ice">
        <Truck className="h-3.5 w-3.5" />
        <span>Dalam Pengiriman (shipped)</span>
      </PastelBadge>
    );
  }
  return (
    <PastelBadge tone="amber">
      <Clock className="h-3.5 w-3.5" />
      <span>Diproses (processing)</span>
    </PastelBadge>
  );
}

function renderPaymentBadge(status: string) {
  const normalized = status.toLowerCase();
  if (normalized === 'paid') {
    return <PastelBadge tone="mint">Lunas (paid)</PastelBadge>;
  }
  if (normalized === 'failed') {
    return <PastelBadge tone="peach">Gagal (failed)</PastelBadge>;
  }
  return <PastelBadge tone="amber">Menunggu Bayar (pending)</PastelBadge>;
}

export const ShopPage: React.FC = () => {
  const { agent } = useAuthStore();

  const [activeTab, setActiveTab] = useState<'catalog' | 'orders'>('catalog');
  const [products, setProducts] = useState<ShopProduct[]>([]);
  const [orders, setOrders] = useState<ShopOrder[]>([]);
  const [loadingProducts, setLoadingProducts] = useState(false);
  const [loadingOrders, setLoadingOrders] = useState(false);

  const [selectedCategory, setSelectedCategory] = useState<string>('all');
  const [searchQuery, setSearchQuery] = useState<string>('');

  const [cart, setCart] = useState<CartItem[]>([]);
  const [shippingAddress, setShippingAddress] = useState<string>('');
  const [paymentMethod, setPaymentMethod] = useState<ShopPaymentMethod>('wallet_ujroh');
  const [submitting, setSubmitting] = useState(false);
  const [payingOrderId, setPayingOrderId] = useState<string | null>(null);

  const [error, setError] = useState<string | null>(null);
  const [successMsg, setSuccessMsg] = useState<string | null>(null);

  const loadProducts = async () => {
    setLoadingProducts(true);
    setError(null);
    try {
      const res = await api.get<ApiEnvelope<ShopProduct[] | { items: ShopProduct[] }>>(
        '/shop/products'
      );
      const payload = res.data.data;
      if (Array.isArray(payload)) {
        setProducts(payload);
      } else if (payload && Array.isArray(payload.items)) {
        setProducts(payload.items);
      } else {
        setProducts([]);
      }
    } catch (err) {
      setError(extractErrorMessage(err, 'Gagal memuat katalog perlengkapan ibadah'));
    } finally {
      setLoadingProducts(false);
    }
  };

  const loadMyOrders = async () => {
    setLoadingOrders(true);
    try {
      const res = await api.get<ApiEnvelope<ShopOrder[] | { items: ShopOrder[] }>>(
        '/shop/orders/my'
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
      setError(extractErrorMessage(err, 'Gagal memuat riwayat pesanan Anda'));
    } finally {
      setLoadingOrders(false);
    }
  };

  useEffect(() => {
    loadProducts();
    loadMyOrders();
  }, []);

  const filteredProducts = useMemo(() => {
    const q = searchQuery.trim().toLowerCase();
    return products.filter((p) => {
      const matchesCat =
        selectedCategory === 'all' || p.category.toLowerCase() === selectedCategory;
      const matchesQuery =
        !q ||
        p.name.toLowerCase().includes(q) ||
        (p.description ?? '').toLowerCase().includes(q);
      return matchesCat && matchesQuery;
    });
  }, [products, selectedCategory, searchQuery]);

  const cartTotal = useMemo(
    () => cart.reduce((sum, item) => sum + item.product.price * item.quantity, 0),
    [cart]
  );

  const totalCartCount = useMemo(
    () => cart.reduce((sum, item) => sum + item.quantity, 0),
    [cart]
  );

  const addToCart = (product: ShopProduct) => {
    setError(null);
    setSuccessMsg(null);
    setCart((prev) => {
      const existing = prev.find((item) => item.product.id === product.id);
      if (existing) {
        if (existing.quantity >= product.stock) return prev;
        return prev.map((item) =>
          item.product.id === product.id
            ? { ...item, quantity: item.quantity + 1 }
            : item
        );
      }
      if (product.stock <= 0) return prev;
      return [...prev, { product, quantity: 1 }];
    });
  };

  const updateCartQuantity = (productId: string, delta: number) => {
    setCart((prev) =>
      prev
        .map((item) => {
          if (item.product.id !== productId) return item;
          const nextQty = item.quantity + delta;
          if (nextQty <= 0) return null;
          if (nextQty > item.product.stock) return item;
          return { ...item, quantity: nextQty };
        })
        .filter((item): item is CartItem => item !== null)
    );
  };

  const removeFromCart = (productId: string) => {
    setCart((prev) => prev.filter((item) => item.product.id !== productId));
  };

  const handleCheckout = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);
    setSuccessMsg(null);

    if (cart.length === 0) {
      setError('Keranjang belanja masih kosong.');
      return;
    }
    if (!shippingAddress.trim()) {
      setError('Mohon isi alamat pengiriman lengkap.');
      return;
    }

    const payload: CreateShopOrderRequest = {
      items: cart.map((item) => ({
        product_id: item.product.id,
        quantity: item.quantity,
      })),
      shipping_address: shippingAddress.trim(),
      payment_method: paymentMethod,
    };

    setSubmitting(true);
    try {
      const res = await api.post<ApiEnvelope<ShopOrder>>('/shop/orders', payload);
      const created = res.data.data;
      const usedMethod = paymentMethod;
      const orderAmount = created?.total_amount ?? cartTotal;
      setCart([]);
      setShippingAddress('');
      if (usedMethod === 'transfer') {
        setSuccessMsg(
          created?.order_no
            ? `Pesanan ${created.order_no} berhasil dibuat! Silakan transfer ${formatIDR(orderAmount)} ke Rekening Escrow Anidar Travel (BSI 700-8899-100 a.n. PT Anidar Berkah Mandiri). Status pesanan dapat dipantau di tab Pesanan Saya.`
            : 'Pesanan berhasil dibuat! Silakan selesaikan pembayaran melalui Transfer Bank.'
        );
      } else {
        setSuccessMsg(
          created?.order_no
            ? `Pesanan ${created.order_no} berhasil dibayar lunas melalui Dompet Ujroh (${formatIDR(orderAmount)})! Tim logistik akan segera memproses pengiriman.`
            : 'Pesanan perlengkapan ibadah berhasil dibayar lunas!'
        );
      }
      await Promise.all([loadProducts(), loadMyOrders()]);
      setActiveTab('orders');
    } catch (err) {
      setError(extractErrorMessage(err, 'Gagal memproses checkout pesanan'));
    } finally {
      setSubmitting(false);
    }
  };

  const handlePayOrderMidtrans = async (order: ShopOrder) => {
    const orderNo =
      (order as ShopOrder & { order_number?: string }).order_number || order.order_no;
    setError(null);
    setSuccessMsg(null);
    setPayingOrderId(order.id);
    try {
      const res = await api.post<ApiEnvelope<MidtransSnapResponse>>('/payments/midtrans/snap', {
        order_type: 'shop_order',
        reference_id: order.id,
      });
      const snap = res.data.data;
      if (!snap?.snap_token) {
        setError('Gagal mendapatkan token Midtrans Sandbox.');
        return;
      }
      const resolvedOrderId = snap.order_id || orderNo;
      await openMidtransSnap(snap.snap_token, snap.client_key ?? '', snap.redirect_url, {
        onSuccess: async () => {
          try {
            await api.post('/payments/midtrans/confirm', {
              order_type: 'shop_order',
              order_id: resolvedOrderId,
              transaction_status: 'settlement',
            });
            setSuccessMsg(`Pembayaran pesanan ${resolvedOrderId} berhasil dikonfirmasi.`);
            await loadMyOrders();
          } catch (confirmErr) {
            setError(extractErrorMessage(confirmErr, 'Gagal mengkonfirmasi pembayaran pesanan'));
          }
        },
        onPending: () => {
          setSuccessMsg(`Pembayaran pesanan ${orderNo} menunggu penyelesaian.`);
        },
        onError: () => {
          setError(`Pembayaran Midtrans untuk pesanan ${orderNo} gagal atau dibatalkan.`);
        },
      });
    } catch (err) {
      setError(extractErrorMessage(err, 'Gagal memulai pembayaran Midtrans Sandbox'));
    } finally {
      setPayingOrderId(null);
    }
  };

  return (
    <div className="space-y-6">
      {/* Header & Tabs */}
      <section className="veylix-card p-6">
        <div className="flex flex-wrap items-center justify-between gap-4">
          <div>
            <PastelBadge tone="amber">
              <ShoppingBag className="h-3.5 w-3.5" />
              <span>Anidar E-Commerce Add-On</span>
            </PastelBadge>
            <h1 className="mt-2 text-2xl font-extrabold text-[#2A261E]">
              Toko Perlengkapan Ibadah
            </h1>
            <p className="mt-1 text-sm text-[#6F685A]">
              Belanja kebutuhan Umroh &amp; Haji (Ihram, Mukena, Koper, Buku Doa) menggunakan saldo Dompet Ujroh atau Transfer Bank.
            </p>
          </div>

          <div className="flex items-center gap-2 rounded-full border border-[#E4DEC9] bg-[#EAE4D6]/60 p-1">
            <button
              type="button"
              onClick={() => setActiveTab('catalog')}
              className={`inline-flex items-center gap-1.5 rounded-full px-4 py-2 text-xs font-bold transition-colors ${
                activeTab === 'catalog'
                  ? 'bg-[#FDE896] text-[#2A261E] shadow-xs'
                  : 'text-[#6F685A] hover:text-[#2A261E]'
              }`}
            >
              <ShoppingBag className="h-3.5 w-3.5" />
              <span>Katalog Produk</span>
            </button>
            <button
              type="button"
              onClick={() => {
                setActiveTab('orders');
                loadMyOrders();
              }}
              className={`inline-flex items-center gap-1.5 rounded-full px-4 py-2 text-xs font-bold transition-colors ${
                activeTab === 'orders'
                  ? 'bg-[#FDE896] text-[#2A261E] shadow-xs'
                  : 'text-[#6F685A] hover:text-[#2A261E]'
              }`}
            >
              <Package className="h-3.5 w-3.5" />
              <span>Pesanan Saya ({orders.length})</span>
            </button>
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
            data-testid="shop-success-banner"
            className="mt-4 flex items-center gap-2 rounded-2xl border border-[#BCEAD3] bg-[#DFF5EA] px-4 py-3 text-sm font-semibold text-[#0F6B46]"
          >
            <CheckCircle2 className="h-4 w-4 shrink-0" />
            <span>{successMsg}</span>
          </div>
        )}
      </section>

      {activeTab === 'catalog' ? (
        <div className="grid grid-cols-1 gap-6 xl:grid-cols-12">
          {/* Left: Filter + Product Grid */}
          <div className="space-y-4 xl:col-span-8">
            <div className="veylix-card p-4">
              <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
                {/* Category Filter Pills */}
                <div className="flex flex-wrap gap-1.5">
                  {CATEGORY_OPTIONS.map((cat) => (
                    <button
                      key={cat.value}
                      type="button"
                      onClick={() => setSelectedCategory(cat.value)}
                      className={`rounded-full px-3.5 py-1.5 text-xs font-bold transition-colors ${
                        selectedCategory === cat.value
                          ? 'bg-[#FDE896] text-[#2A261E] border border-[#D9A404]/40'
                          : 'border border-[#E4DEC9] bg-white text-[#6F685A] hover:text-[#2A261E]'
                      }`}
                    >
                      {cat.label}
                    </button>
                  ))}
                </div>

                {/* Search Input */}
                <div className="relative w-full sm:w-64">
                  <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-[#6F685A]" />
                  <input
                    type="text"
                    value={searchQuery}
                    onChange={(e) => setSearchQuery(e.target.value)}
                    placeholder="Cari nama produk..."
                    aria-label="Cari nama produk"
                    className="veylix-input w-full py-2 pl-9 pr-3 text-xs font-medium"
                  />
                </div>
              </div>
            </div>

            {loadingProducts ? (
              <div className="veylix-card p-10 text-center text-sm text-[#6F685A]">
                Memuat katalog perlengkapan ibadah...
              </div>
            ) : filteredProducts.length === 0 ? (
              <div className="veylix-card p-10 text-center">
                <Package className="mx-auto h-10 w-10 text-[#6F685A]/60" />
                <p className="mt-2 text-sm font-semibold text-[#2A261E]">
                  Produk tidak ditemukan
                </p>
                <p className="mt-1 text-xs text-[#6F685A]">
                  Coba ubah filter kategori atau kata kunci pencarian Anda.
                </p>
              </div>
            ) : (
              <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
                {filteredProducts.map((product) => {
                  const inCart = cart.find((c) => c.product.id === product.id);
                  const remaining = product.stock - (inCart?.quantity ?? 0);
                  const outOfStock = product.stock <= 0 || remaining <= 0;

                  return (
                    <article
                      key={product.id}
                      data-testid={`product-card-${product.id}`}
                      className="veylix-card flex flex-col justify-between p-4 transition-shadow hover:shadow-md"
                    >
                      <div>
                        {/* Visual Thumbnail / Illustrative Icon */}
                        <div className="flex h-36 items-center justify-center overflow-hidden rounded-2xl border border-[#E4DEC9] bg-[#EAE4D6]/45">
                          {product.image_url ? (
                            <img
                              src={product.image_url}
                              alt={product.name}
                              className="h-full w-full object-cover"
                            />
                          ) : (
                            <div className="flex h-16 w-16 items-center justify-center rounded-2xl bg-[#FBF9F4] border border-[#E4DEC9] shadow-xs">
                              {renderCategoryIcon(product.category)}
                            </div>
                          )}
                        </div>

                        <div className="mt-3 flex items-center justify-between gap-2">
                          <PastelBadge tone={CATEGORY_TONES[product.category] ?? 'amber'}>
                            {CATEGORY_LABELS[product.category] ?? product.category}
                          </PastelBadge>
                          <span className="text-[11px] font-semibold text-[#6F685A]">
                            Stok: {product.stock}
                          </span>
                        </div>

                        <h2 className="mt-2 text-base font-extrabold text-[#2A261E]">
                          {product.name}
                        </h2>
                        {product.description && (
                          <p className="mt-1 line-clamp-2 text-xs text-[#6F685A]">
                            {product.description}
                          </p>
                        )}
                      </div>

                      <div className="mt-4 border-t border-[#E4DEC9] pt-3">
                        <div className="flex items-center justify-between">
                          <span className="text-base font-extrabold text-[#2A261E]">
                            {formatIDR(product.price)}
                          </span>
                        </div>
                        <button
                          type="button"
                          onClick={() => addToCart(product)}
                          disabled={outOfStock}
                          className="mt-2.5 flex w-full items-center justify-center gap-1.5 rounded-xl bg-[#FDE896] px-3 py-2 text-xs font-extrabold text-[#2A261E] transition-colors hover:bg-[#f7dc73] disabled:cursor-not-allowed disabled:bg-[#EAE4D6] disabled:text-[#6F685A]"
                        >
                          <Plus className="h-3.5 w-3.5" />
                          <span>
                            {product.stock <= 0
                              ? 'Stok Habis'
                              : remaining <= 0
                                ? 'Batas Stok di Keranjang'
                                : '+ Tambah ke Keranjang'}
                          </span>
                        </button>
                      </div>
                    </article>
                  );
                })}
              </div>
            )}
          </div>

          {/* Right: Cart Drawer / Summary Card */}
          <aside className="xl:col-span-4">
            <form
              onSubmit={handleCheckout}
              data-testid="cart-summary-panel"
              className="veylix-card sticky top-24 p-5 space-y-4"
            >
              <div className="flex items-center justify-between border-b border-[#E4DEC9] pb-3">
                <div className="flex items-center gap-2">
                  <div className="flex h-9 w-9 items-center justify-center rounded-xl bg-[#FDE896] text-[#2A261E]">
                    <ShoppingCart className="h-4.5 w-4.5" />
                  </div>
                  <div>
                    <h2 className="text-base font-extrabold text-[#2A261E]">
                      Keranjang Belanja
                    </h2>
                    <p className="text-[11px] text-[#6F685A]">
                      {totalCartCount} item dipilih
                    </p>
                  </div>
                </div>
              </div>

              {cart.length === 0 ? (
                <div className="rounded-2xl border border-dashed border-[#E4DEC9] bg-white/60 p-6 text-center text-xs text-[#6F685A]">
                  Belum ada perlengkapan di keranjang. Klik tombol{' '}
                  <span className="font-bold text-[#2A261E]">+ Tambah ke Keranjang</span>{' '}
                  pada produk.
                </div>
              ) : (
                <div className="max-h-64 space-y-2.5 overflow-y-auto pr-1">
                  {cart.map((item) => (
                    <div
                      key={item.product.id}
                      data-testid={`cart-item-${item.product.id}`}
                      className="flex items-center justify-between gap-2 rounded-2xl border border-[#E4DEC9] bg-white p-3"
                    >
                      <div className="min-w-0 flex-1">
                        <p className="truncate text-xs font-bold text-[#2A261E]">
                          {item.product.name}
                        </p>
                        <p className="text-[11px] font-semibold text-[#6F685A]">
                          {formatIDR(item.product.price)} x {item.quantity}
                        </p>
                      </div>

                      <div className="flex items-center gap-1">
                        <button
                          type="button"
                          aria-label={`Kurangi ${item.product.name}`}
                          onClick={() => updateCartQuantity(item.product.id, -1)}
                          className="flex h-7 w-7 items-center justify-center rounded-lg border border-[#E4DEC9] bg-[#FBF9F4] text-[#2A261E] hover:bg-[#EAE4D6]"
                        >
                          <Minus className="h-3 w-3" />
                        </button>
                        <span className="w-6 text-center text-xs font-extrabold text-[#2A261E]">
                          {item.quantity}
                        </span>
                        <button
                          type="button"
                          aria-label={`Tambah ${item.product.name}`}
                          onClick={() => updateCartQuantity(item.product.id, 1)}
                          disabled={item.quantity >= item.product.stock}
                          className="flex h-7 w-7 items-center justify-center rounded-lg border border-[#E4DEC9] bg-[#FBF9F4] text-[#2A261E] hover:bg-[#EAE4D6] disabled:opacity-40"
                        >
                          <Plus className="h-3 w-3" />
                        </button>
                        <button
                          type="button"
                          aria-label={`Hapus ${item.product.name}`}
                          onClick={() => removeFromCart(item.product.id)}
                          className="ml-1 flex h-7 w-7 items-center justify-center rounded-lg bg-[#FCE8DF] text-[#9E4221] hover:bg-[#f7d5c6]"
                        >
                          <Trash2 className="h-3.5 w-3.5" />
                        </button>
                      </div>
                    </div>
                  ))}
                </div>
              )}

              {/* Alamat Pengiriman */}
              <div>
                <label
                  htmlFor="shipping-address"
                  className="block text-xs font-bold text-[#2A261E]"
                >
                  Alamat Pengiriman Lengkap
                </label>
                <textarea
                  id="shipping-address"
                  rows={2}
                  value={shippingAddress}
                  onChange={(e) => setShippingAddress(e.target.value)}
                  placeholder="Contoh: Jl. Merdeka No. 10, Kel. Kebon Jeruk, Jakarta Barat 11530"
                  className="veylix-input mt-1.5 w-full px-3 py-2 text-xs font-medium"
                />
              </div>

              {/* Metode Pembayaran */}
              <div>
                <p className="text-xs font-bold text-[#2A261E]">Metode Pembayaran</p>
                <div className="mt-1.5 grid grid-cols-1 gap-2">
                  <label
                    className={`flex cursor-pointer items-center justify-between rounded-xl border p-3 text-xs transition-colors ${
                      paymentMethod === 'wallet_ujroh'
                        ? 'border-[#D9A404] bg-[#FDF2C5]/60'
                        : 'border-[#E4DEC9] bg-white'
                    }`}
                  >
                    <div className="flex items-center gap-2">
                      <input
                        type="radio"
                        name="payment_method"
                        value="wallet_ujroh"
                        checked={paymentMethod === 'wallet_ujroh'}
                        onChange={() => setPaymentMethod('wallet_ujroh')}
                        className="accent-[#D9A404]"
                      />
                      <Wallet className="h-4 w-4 text-[#0F6B46]" />
                      <span className="font-bold text-[#2A261E]">Potong Dompet Ujroh</span>
                    </div>
                    {agent && (
                      <span className="text-[11px] font-bold text-[#0F6B46]">
                        {formatIDR(agent.wallet_balance)}
                      </span>
                    )}
                  </label>

                  <label
                    className={`flex cursor-pointer items-center gap-2 rounded-xl border p-3 text-xs transition-colors ${
                      paymentMethod === 'transfer'
                        ? 'border-[#D9A404] bg-[#FDF2C5]/60'
                        : 'border-[#E4DEC9] bg-white'
                    }`}
                  >
                    <input
                      type="radio"
                      name="payment_method"
                      value="transfer"
                      checked={paymentMethod === 'transfer'}
                      onChange={() => setPaymentMethod('transfer')}
                      className="accent-[#D9A404]"
                    />
                    <Building2 className="h-4 w-4 text-[#1B5E91]" />
                    <span className="font-bold text-[#2A261E]">Transfer Bank</span>
                  </label>
                </div>
              </div>

              {/* Total & Checkout */}
              <div className="border-t border-[#E4DEC9] pt-3">
                <div className="flex items-center justify-between">
                  <span className="text-xs font-semibold text-[#6F685A]">
                    Total Belanja
                  </span>
                  <span
                    data-testid="cart-total-amount"
                    className="text-lg font-extrabold text-[#2A261E]"
                  >
                    {formatIDR(cartTotal)}
                  </span>
                </div>

                <button
                  type="submit"
                  disabled={submitting || cart.length === 0}
                  className="mt-3 flex w-full items-center justify-center gap-2 rounded-2xl bg-[#2A261E] px-4 py-3 text-xs font-extrabold text-[#FDE896] transition-opacity hover:opacity-95 disabled:cursor-not-allowed disabled:opacity-50"
                >
                  <ShoppingBag className="h-4 w-4" />
                  <span>{submitting ? 'Memproses Pesanan...' : 'Checkout Sekarang'}</span>
                </button>
              </div>
            </form>
          </aside>
        </div>
      ) : (
        /* Tab: Pesanan Saya */
        <section className="veylix-card p-6">
          <div className="flex flex-wrap items-center justify-between gap-3 mb-4">
            <div>
              <h2 className="text-lg font-extrabold text-[#2A261E]">
                Riwayat Pesanan Saya
              </h2>
              <p className="text-xs text-[#6F685A]">
                Pantau status pembayaran, kurir ekspedisi, dan nomor resi pengiriman perlengkapan Anda.
              </p>
            </div>
            <button
              type="button"
              onClick={loadMyOrders}
              disabled={loadingOrders}
              className="inline-flex items-center gap-1.5 rounded-full border border-[#E4DEC9] bg-white px-4 py-2 text-xs font-bold text-[#2A261E]"
            >
              <RefreshCw className={`h-3.5 w-3.5 ${loadingOrders ? 'animate-spin' : ''}`} />
              Segarkan
            </button>
          </div>

          {loadingOrders ? (
            <p className="py-8 text-center text-sm text-[#6F685A]">
              Memuat pesanan Anda...
            </p>
          ) : orders.length === 0 ? (
            <div className="rounded-2xl border border-dashed border-[#E4DEC9] bg-white/60 p-8 text-center">
              <Package className="mx-auto h-10 w-10 text-[#6F685A]/60" />
              <p className="mt-2 text-sm font-bold text-[#2A261E]">
                Belum ada pesanan perlengkapan ibadah
              </p>
              <p className="mt-1 text-xs text-[#6F685A]">
                Silakan pilih perlengkapan Umroh dari tab Katalog Produk.
              </p>
            </div>
          ) : (
            <div className="space-y-4">
              {orders.map((order) => (
                <div
                  key={order.id}
                  data-testid={`my-order-${order.id}`}
                  className="rounded-2xl border border-[#E4DEC9] bg-white p-4 space-y-3"
                >
                  <div className="flex flex-wrap items-center justify-between gap-2 border-b border-[#E4DEC9] pb-3">
                    <div>
                      <span className="font-mono text-sm font-extrabold text-[#2A261E]">
                        {order.order_no}
                      </span>
                      <p className="text-[11px] text-[#6F685A]">
                        {formatDateTime(order.created_at)}
                      </p>
                    </div>

                    <div className="flex flex-wrap items-center gap-2">
                      {renderPaymentBadge(order.payment_status)}
                      {renderShippingBadge(order.shipping_status)}
                      {order.payment_status === 'pending' && (
                        <button
                          type="button"
                          disabled={payingOrderId === order.id}
                          onClick={() => handlePayOrderMidtrans(order)}
                          className="inline-flex items-center gap-1.5 rounded-xl bg-[#2A261E] px-3 py-1.5 text-xs font-bold text-[#FDE896] hover:bg-[#3B362C] disabled:opacity-50"
                        >
                          <CreditCard className="h-3.5 w-3.5" />
                          <span>
                            {payingOrderId === order.id
                              ? 'Memproses...'
                              : 'Bayar via Midtrans Sandbox'}
                          </span>
                        </button>
                      )}
                    </div>
                  </div>

                  <div className="grid grid-cols-1 gap-3 md:grid-cols-2">
                    <div className="space-y-1">
                      <p className="text-[11px] font-bold uppercase tracking-wider text-[#6F685A]">
                        Item Pesanan
                      </p>
                      <ul className="space-y-1 text-xs text-[#2A261E]">
                        {order.items.map((item, idx) => (
                          <li key={item.id ?? `${order.id}-${idx}`} className="flex justify-between">
                            <span>
                              {item.product_name ?? item.product_id} x{item.quantity}
                            </span>
                            <span className="font-semibold">
                              {formatIDR(item.subtotal ?? item.unit_price * item.quantity)}
                            </span>
                          </li>
                        ))}
                      </ul>
                    </div>

                    <div className="space-y-1.5 rounded-xl bg-[#FBF9F4] border border-[#E4DEC9] p-3 text-xs">
                      <p>
                        <span className="font-semibold text-[#6F685A]">Alamat: </span>
                        <span className="text-[#2A261E]">{order.shipping_address}</span>
                      </p>
                      <p>
                        <span className="font-semibold text-[#6F685A]">Kurir: </span>
                        <span className="font-bold text-[#2A261E]">
                          {order.courier || 'Menunggu penugasan kurir'}
                        </span>
                      </p>
                      <p>
                        <span className="font-semibold text-[#6F685A]">Nomor Resi: </span>
                        <span className="font-mono font-bold text-[#1B5E91]">
                          {order.tracking_number || '-'}
                        </span>
                      </p>
                      <p className="pt-1 border-t border-[#E4DEC9] flex justify-between">
                        <span className="font-semibold text-[#6F685A]">Total Dibayar:</span>
                        <span className="font-extrabold text-[#2A261E]">
                          {formatIDR(order.total_amount)}
                        </span>
                      </p>
                    </div>
                  </div>
                </div>
              ))}
            </div>
          )}
        </section>
      )}
    </div>
  );
};
