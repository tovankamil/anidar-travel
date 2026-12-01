export type UserRole = 'super_admin' | 'admin_it' | 'finance' | 'logistics' | 'agent' | 'jamaah';

export type AgentRank = 'CNPB' | 'PB' | 'KD' | 'M' | 'ME' | 'GM';

export interface ApiEnvelope<T> {
  success: boolean;
  message: string;
  data?: T;
  error?: unknown;
}

export interface AgentProfile {
  id: string;
  referral_code: string;
  rank_code: AgentRank | string;
  has_completed_umrah: boolean;
  wallet_balance: number;
  savings_balance?: number;
  nik: string;
  bank_name: string;
  bank_account_number: string;
  bank_account_holder: string;
  status: string;
  upline_id?: string | null;
  created_at: string;
}

export interface UserProfile {
  id: string;
  name: string;
  email: string;
  phone: string;
  role: UserRole;
  is_active: boolean;
  agent?: AgentProfile | null;
  created_at: string;
}

export interface LoginResponse {
  access_token: string;
  refresh_token: string;
  token_type: string;
  expires_in: number;
  user: UserProfile;
}

export interface TokenPair {
  access_token: string;
  refresh_token: string;
  token_type: string;
  expires_in: number;
}

export interface RegisterPayload {
  name: string;
  email: string;
  phone: string;
  password: string;
  nik: string;
  referral_code?: string;
  bank_name: string;
  bank_account_number: string;
  bank_account_holder: string;
}

export interface AgentDashboardData {
  agent_id: string;
  name: string;
  referral_code: string;
  referral_link: string;
  rank_code: string;
  has_completed_umrah: boolean;
  wallet_balance: number;
  savings_balance?: number;
  total_direct_syiar: number;
  status: string;
  can_withdraw: boolean;
  withdraw_notice?: string;
  direct_downlines?: Array<{
    agent_id: string;
    name: string;
    rank_code: string;
    status: string;
    joined_at?: string;
  }>;
}

export interface TransactionDPResponse {
  id?: string;
  transaction_id: string;
  invoice_no: string;
  amount: number;
  status: string;
  created_at?: string;
}

export interface VAPaymentResponse {
  transaction_id: string;
  invoice_no: string;
  bank: string;
  va_number: string;
  amount: number;
  expired_at: string;
  status: string;
}

export interface QRISPaymentResponse {
  transaction_id: string;
  invoice_no: string;
  qris_string: string;
  qr_code_url: string;
  amount: number;
  expired_at: string;
  status: string;
}

export interface SplitBreakdownItem {
  category: string;
  label?: string;
  recipient_name?: string;
  amount: number;
  percentage?: number;
}

export interface TransactionBreakdownResponse {
  transaction_id: string;
  invoice_no?: string;
  total_amount: number;
  status: string;
  allocations?: SplitBreakdownItem[];
  tabungan_virtual?: number;
  plafon_merchandise?: number;
  cadangan_reward?: number;
  total_ujroh_distributed?: number;
  company_net_margin?: number;
  zero_deficit_verified?: boolean;
}

export interface ManualConfirmationItem {
  id: string;
  transaction_id: string;
  invoice_no: string;
  sender_bank_name: string;
  sender_account_name: string;
  transfer_amount: number;
  transfer_time: string;
  receipt_image_url: string;
  ocr_extracted_data?: {
    matched?: boolean;
    confidence?: number;
    detected_amount?: number;
    detected_bank?: string;
    notes?: string;
  } | null;
  admin_notes?: string;
  status: 'pending' | 'approved' | 'rejected';
  created_at: string;
}

export interface WithdrawalItem {
  id: string;
  withdrawal_no: string;
  agent_id: string;
  agent_name?: string;
  referral_code?: string;
  amount: number;
  disbursement_fee: number;
  net_amount: number;
  bank_code: string;
  account_number: string;
  account_name: string;
  gateway_reference?: string;
  status: 'processing' | 'success' | 'failed' | 'rejected';
  wallet_balance_after?: number;
  completed_at?: string | null;
  created_at: string;
}

export interface ConvertSavingsResponse {
  agent_id: string;
  user_id: string;
  savings_account_number: string;
  converted_amount: number;
  wallet_balance_after: number;
  savings_balance_after: number;
  converted_at: string;
}

export interface GenealogyNode {
  agent_id: string;
  user_id: string;
  name: string;
  email: string;
  phone: string;
  referral_code: string;
  rank_code: string;
  has_completed_umrah: boolean;
  wallet_balance: number;
  status: string;
  upline_id?: string | null;
  depth: number;
  direct_downlines: number;
  children?: GenealogyNode[];
}

export interface AgentAdminItem {
  agent_id: string;
  user_id: string;
  name: string;
  email: string;
  phone: string;
  referral_code: string;
  rank_code: string;
  has_completed_umrah: boolean;
  wallet_balance: number;
  nik: string;
  bank_name: string;
  bank_account_number: string;
  bank_account_holder: string;
  status: string;
  upline_id?: string | null;
  upline_name?: string;
  direct_downlines: number;
  total_leg_agents?: number;
  max_generation?: number;
  created_at: string;
}

export interface NotificationLogItem {
  id: string;
  channel: 'whatsapp' | 'email' | string;
  recipient: string;
  event_type: string;
  subject?: string;
  message_preview?: string;
  status: 'sent' | 'queued' | 'failed' | string;
  error_message?: string;
  created_at: string;
}

export interface ParseMRZRequest {
  mrz_line1: string;
  mrz_line2: string;
  image_base64?: string;
}

export interface PassportRecord {
  id: string;
  user_id?: string;
  passport_number: string;
  full_name: string;
  surname?: string;
  given_names?: string;
  nationality: string;
  issuing_country?: string;
  date_of_birth: string;
  gender: 'M' | 'F' | 'X' | string;
  expiry_date: string;
  mrz_line1: string;
  mrz_line2: string;
  icao_check_digit_valid: boolean;
  is_umrah_compliant: boolean;
  months_remaining?: number;
  compliance_message?: string;
  image_url?: string;
  created_at: string;
}

export interface FraudLogItem {
  id: string;
  user_id?: string | null;
  device_fingerprint: string;
  ip_address: string;
  nik?: string;
  attempted_nik?: string;
  event_type: 'duplicate_nik_attempt' | 'device_limit_exceeded' | string;
  risk_score: number;
  is_blocked?: boolean;
  status?: 'Blocked' | 'Resolved' | 'blocked' | 'resolved' | string;
  reason?: string;
  details?: string;
  resolved_by?: string | null;
  resolved_at?: string | null;
  created_at: string;
}

export type ShopCategory = 'ihram' | 'mukena' | 'koper' | 'aksesoris' | 'buku_doa';

export type ShopPaymentMethod = 'wallet_ujroh' | 'transfer';

export type ShippingStatus = 'processing' | 'shipped' | 'delivered';

export interface ShopProduct {
  id: string;
  name: string;
  description?: string;
  category: ShopCategory | string;
  price: number;
  stock: number;
  image_url?: string;
  is_active?: boolean;
  created_at?: string;
}

export interface ShopOrderItem {
  id?: string;
  product_id: string;
  product_name?: string;
  quantity: number;
  unit_price: number;
  subtotal?: number;
}

export interface ShopOrder {
  id: string;
  order_no: string;
  user_id?: string;
  customer_name?: string;
  customer_phone?: string;
  user?: { name?: string; phone?: string };
  shipping_address: string;
  payment_method: ShopPaymentMethod | string;
  payment_status: 'paid' | 'pending' | 'failed' | string;
  shipping_status: ShippingStatus | string;
  courier_name?: string | null;
  courier?: string | null;
  tracking_number?: string | null;
  total_amount: number;
  items: ShopOrderItem[];
  created_at: string;
  updated_at?: string;
}

export interface CreateShopOrderRequest {
  items: Array<{
    product_id: string;
    quantity: number;
  }>;
  shipping_address: string;
  payment_method: ShopPaymentMethod | string;
}

export interface UpdateShippingRequest {
  shipping_status: ShippingStatus | string;
  courier?: string;
  tracking_number?: string;
}

export type UmrohPackageCategory = 'REGULER' | 'VIP' | 'KEAGENAN';

export type UmrohBookingStatus =
  | 'pending_dp'
  | 'dp_paid'
  | 'paid_in_full'
  | 'departed'
  | 'cancelled';

export interface UmrohPackage {
  id: string;
  name: string;
  description?: string;
  category: UmrohPackageCategory | string;
  duration_days: number;
  airline: string;
  hotel_makkah: string;
  hotel_madinah: string;
  departure_date: string;
  quota: number;
  available_seats: number;
  price: number;
  dp_amount?: number;
  is_active?: boolean;
  image_url?: string;
  created_at?: string;
  updated_at?: string;
}

export interface UmrohBooking {
  id: string;
  booking_code: string;
  package_id: string;
  package_name?: string;
  package?: UmrohPackage;
  user_id?: string;
  customer_name?: string;
  customer_phone?: string;
  pax_count: number;
  total_price: number;
  savings_deducted: number;
  ujroh_deducted: number;
  remaining_amount: number;
  notes?: string;
  status: UmrohBookingStatus | string;
  created_at: string;
  updated_at?: string;
}

export interface CreateUmrohBookingRequest {
  package_id: string;
  pax_count: number;
  use_savings: boolean;
  use_ujroh: boolean;
  notes?: string;
  target_user_id?: string;
  target_username?: string;
}

export interface AdminSavePackageRequest {
  name: string;
  description?: string;
  category: UmrohPackageCategory | string;
  duration_days: number;
  airline: string;
  hotel_makkah: string;
  hotel_madinah: string;
  departure_date: string;
  quota: number;
  available_seats?: number;
  price: number;
  is_active?: boolean;
}

export interface DPBonusBeneficiaryItem {
  beneficiary_agent_id: string;
  beneficiary_name: string;
  beneficiary_referral_code: string;
  generation_level: number;
  rank_code: string;
  amount: number;
  is_rank_upgraded: boolean;
}

export interface DPBonusHistoryItem {
  transaction_id: string;
  invoice_no: string;
  amount: number;
  payment_method: string;
  payment_channel?: string;
  payment_source_label: string;
  verified_by_name?: string;
  paid_at?: string;
  payer_user_id: string;
  payer_name: string;
  payer_email: string;
  payer_phone: string;
  pos1_savings: number;
  pos2_merchandise: number;
  pos3_reward_pool: number;
  total_commissions: number;
  commissions: DPBonusBeneficiaryItem[];
}

export interface AdminDPBonusSummary {
  total_paid_dp_count: number;
  total_dp_amount: number;
  total_pos1_savings: number;
  total_pos2_merchandise: number;
  total_pos3_reward_pool: number;
  total_pos45_commissions: number;
}

export interface AdminDPBonusHistoryResponse {
  items: DPBonusHistoryItem[];
  total: number;
  summary: AdminDPBonusSummary;
}

export interface AgentBonusHistoryItem {
  commission_id: string;
  transaction_id: string;
  invoice_no: string;
  payer_name: string;
  payer_phone: string;
  payment_method: string;
  payment_channel?: string;
  payment_source_label: string;
  generation_level: number;
  commission_type: string;
  amount: number;
  is_rank_upgraded: boolean;
  status: string;
  created_at: string;
  paid_at?: string;
}

export interface AgentBonusHistoryResponse {
  items: AgentBonusHistoryItem[];
  total: number;
}

export interface ApproveSplitBreakdownResponse {
  transaction_id: string;
  invoice_no: string;
  package_code: string;
  total_paid: number;
  total_spent: number;
  is_zero_deficit: boolean;
  pos_1_savings: {
    account_number: string;
    amount: number;
    total_balance: number;
  };
  pos_2_merchandise: {
    budget_allocated: number;
    upgrade_count: number;
    package_items: string;
    shipping_status: string;
  };
  pos_3_reward_pool: {
    base_amount: number;
    undistributed_amount: number;
    total_amount: number;
    description?: string;
  };
  pos_4_5_commissions: Array<{
    generation_level: number;
    agent_id?: string;
    agent_name?: string;
    referral_code?: string;
    rank_code?: string;
    base_amount: number;
    final_amount: number;
    is_rank_upgraded: boolean;
    status: string;
  }>;
  total_commission: number;
  upgrade_count: number;
  paid_at?: string;
}

export interface TrafficHistoryPoint {
  timestamp: string;
  requests: number;
  blocked: number;
  rps?: number;
}

export interface TopIPItem {
  ip_address: string;
  requests_last_10s: number;
  requests_last_60s: number;
  is_blocked: boolean;
  // Optional legacy aliases for backwards compatibility
  ip?: string;
  requests?: number;
  rps?: number;
  status?: 'normal' | 'warning' | 'blocked' | string;
  country?: string;
  country_code?: string;
  region?: string;
  city?: string;
  isp?: string;
  last_seen?: string;
}

export interface ServerTelemetry {
  cpu_percent: number;
  num_cpu?: number;
  num_goroutines?: number;
  memory_alloc_mb?: number;
  memory_sys_mb?: number;
  host_mem_total_mb?: number;
  host_mem_used_mb?: number;
  host_mem_percent?: number;
  requests_per_sec?: number;
  total_requests: number;
  total_client_errors?: number;
  total_server_errors?: number;
  active_blocked_ips?: number;
  total_waf_events?: number;
  db_open_conns?: number;
  db_in_use_conns?: number;
  db_idle_conns?: number;
  uptime_seconds?: number;
  ddos_alert: boolean;
  ddos_message?: string;
  traffic_history: TrafficHistoryPoint[];
  top_ips: TopIPItem[];
  updated_at?: string;
  // Optional legacy aliases
  cpu_cores?: number;
  goroutines?: number;
  memory_process_mb?: number;
  memory_host_used_mb?: number;
  memory_host_total_mb?: number;
  memory_host_percent?: number;
  rps?: number;
  blocked_requests?: number;
}

export interface WafEvent {
  id: string;
  ip_address: string;
  user_id?: string | null;
  username?: string;
  role?: string;
  country?: string;
  country_code?: string;
  region?: string;
  city?: string;
  isp?: string;
  threat_type?:
    | 'BRUTE_FORCE_CRACK'
    | 'PRIVILEGE_ESCALATION'
    | 'JWT_TAMPER'
    | 'SQL_INJECTION'
    | 'XSS_INJECTION'
    | 'PATH_TRAVERSAL'
    | 'DDOS_FLOOD'
    | 'SCANNER_PROBE'
    | 'SQLi'
    | 'XSS'
    | string;
  attack_type?: string;
  severity: 'critical' | 'high' | 'medium' | 'low' | string;
  method?: string;
  path: string;
  payload_snippet?: string;
  payload?: string;
  action_taken?: string;
  blocked?: boolean;
  created_at: string;
}

export interface BlockedIP {
  id?: string;
  ip_address: string;
  reason: string;
  blocked_by?: string;
  expires_at?: string | null;
  is_permanent?: boolean;
  created_at: string;
}

export interface ActivityLogItem {
  id: string;
  user_id?: string;
  username: string;
  role: string;
  ip_address: string;
  method: string;
  path: string;
  status_code: number;
  latency_ms: number;
  user_agent: string;
  created_at: string;
}

export interface DBTableRowsResponse {
  table: string;
  columns: string[];
  primary_key?: string;
  rows: Array<Record<string, unknown>>;
  total: number;
  page: number;
  limit: number;
}

export interface MyMenusResponse {
  role: UserRole;
  allowed_menus: string[];
}

export interface RBACMenuDefinition {
  key: string;
  label: string;
  label_en: string;
  group: 'mitra' | 'admin' | 'general';
}

export interface RBACRoleDefinition {
  key: UserRole;
  label: string;
  label_en: string;
}

export interface RBACMatrixResponse {
  roles: RBACRoleDefinition[];
  menus: RBACMenuDefinition[];
  permissions: Record<string, Record<string, boolean>>;
}

export interface OnlineUserSession {
  user_id: string;
  name: string;
  email: string;
  role: string;
  ip_address: string;
  country?: string;
  city?: string;
  last_path: string;
  last_seen_at: string;
}

export interface OnlineUsersResponse {
  total_online: number;
  mitra_online: number;
  users: OnlineUserSession[];
}

export interface DirectSponsorItem {
  agent_id: string;
  name: string;
  email: string;
  phone: string;
  referral_code: string;
  rank_code: string;
  has_completed_umrah: boolean;
  status: string;
  leg_agents_count: number;
  created_at: string;
}

export interface DirectSponsorsResponse {
  total_direct_sponsors: number;
  total_leg_agents: number;
  sponsors: DirectSponsorItem[];
}

export interface LeaderboardEntry {
  agent_id: string;
  name: string;
  referral_code: string;
  rank_code: string;
  direct_sponsors_count: number;
  total_leg_agents: number;
  max_generation: number;
}

export interface LeaderboardResponse {
  top_sponsors: LeaderboardEntry[];
  top_leg_agents: LeaderboardEntry[];
  top_generasi: LeaderboardEntry[];
}

export interface GenerationSummaryItem {
  generation_level: number;
  label: string;
  total_records: number;
  total_amount: number;
}

export interface GenerationCommissionRow {
  commission_id: string;
  invoice_no: string;
  generation_level: number;
  commission_type: string;
  amount: number;
  status: string;
  beneficiary_name: string;
  beneficiary_code: string;
  beneficiary_rank: string;
  payer_name: string;
  payment_method?: string;
  payment_source_label?: string;
  created_at: string;
}

export interface AdminFinancialLedgerResponse {
  total_paid_dp_count: number;
  total_dp_gross: number;
  total_ujroh_allocated: number;
  total_ujroh_withdrawn: number;
  total_ujroh_pending_wd: number;
  total_ujroh_remaining: number;
  total_pos1_savings: number;
  pos1_savings_remaining: number;
  total_pos2_merchandise: number;
  total_pos3_reward_pool: number;
  pos3_reward_withdrawn: number;
  pos3_reward_remaining: number;
  generations: GenerationSummaryItem[];
  generation_rows: GenerationCommissionRow[];
}
