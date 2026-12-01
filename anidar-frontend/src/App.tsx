import React, { Suspense, lazy, useEffect } from 'react';
import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom';
import { useAuthStore } from './store/authStore';
import { useLangStore } from './store/langStore';
import { ProtectedRoute } from './components/ProtectedRoute';
import { VeylixLayout } from './layouts/VeylixLayout';
import { AnidarChatbot } from './components/AnidarChatbot';

const LoginPage = lazy(() =>
  import('./pages/auth/LoginPage').then((m) => ({ default: m.LoginPage }))
);
const RegisterPage = lazy(() =>
  import('./pages/auth/RegisterPage').then((m) => ({ default: m.RegisterPage }))
);
const RegisterWelcomePage = lazy(() =>
  import('./pages/auth/RegisterWelcomePage').then((m) => ({ default: m.RegisterWelcomePage }))
);
const OverviewPage = lazy(() =>
  import('./pages/dashboard/OverviewPage').then((m) => ({ default: m.OverviewPage }))
);
const LeaderboardPage = lazy(() =>
  import('./pages/dashboard/LeaderboardPage').then((m) => ({ default: m.LeaderboardPage }))
);
const PaymentPage = lazy(() =>
  import('./pages/payment/PaymentPage').then((m) => ({ default: m.PaymentPage }))
);
const DisbursementPage = lazy(() =>
  import('./pages/disbursement/DisbursementPage').then((m) => ({ default: m.DisbursementPage }))
);
const FinanceApprovalPage = lazy(() =>
  import('./pages/admin/FinanceApprovalPage').then((m) => ({ default: m.FinanceApprovalPage }))
);
const GenealogyAdminPage = lazy(() =>
  import('./pages/admin/GenealogyAdminPage').then((m) => ({ default: m.GenealogyAdminPage }))
);
const NotificationLogsPage = lazy(() =>
  import('./pages/admin/NotificationLogsPage').then((m) => ({ default: m.NotificationLogsPage }))
);
const FraudMonitorPage = lazy(() =>
  import('./pages/admin/FraudMonitorPage').then((m) => ({ default: m.FraudMonitorPage }))
);
const AdminITPage = lazy(() =>
  import('./pages/admin/AdminITPage').then((m) => ({ default: m.AdminITPage }))
);
const VoiceDoaPage = lazy(() =>
  import('./pages/doa/VoiceDoaPage').then((m) => ({ default: m.VoiceDoaPage }))
);
const PassportOcrPage = lazy(() =>
  import('./pages/passport/PassportOcrPage').then((m) => ({ default: m.PassportOcrPage }))
);
const ShopPage = lazy(() =>
  import('./pages/shop/ShopPage').then((m) => ({ default: m.ShopPage }))
);
const LogisticsOrdersPage = lazy(() =>
  import('./pages/admin/LogisticsOrdersPage').then((m) => ({ default: m.LogisticsOrdersPage }))
);
const UmrohPackagesPage = lazy(() =>
  import('./pages/packages/UmrohPackagesPage').then((m) => ({ default: m.UmrohPackagesPage }))
);
const ProfilePage = lazy(() =>
  import('./pages/profile/ProfilePage').then((m) => ({ default: m.ProfilePage }))
);

const PageLoader: React.FC = () => (
  <div className="flex min-h-[40vh] items-center justify-center">
    <div className="h-8 w-8 animate-spin rounded-full border-4 border-[#E4DEC9] border-t-[#2A261E]" />
  </div>
);

export const AppRoutes: React.FC = () => (
  <Suspense fallback={<PageLoader />}>
    <Routes>
    <Route path="/login" element={<LoginPage />} />
    <Route path="/register" element={<RegisterPage />} />
    <Route path="/register/welcome" element={<RegisterWelcomePage />} />

    <Route element={<ProtectedRoute />}>
      <Route element={<VeylixLayout />}>
        <Route element={<ProtectedRoute menuKey="dashboard" />}>
          <Route path="/dashboard" element={<OverviewPage />} />
        </Route>
        <Route element={<ProtectedRoute allowedRoles={['agent', 'jamaah']} menuKey="packages" />}>
          <Route path="/packages" element={<UmrohPackagesPage />} />
        </Route>
        <Route element={<ProtectedRoute allowedRoles={['agent', 'jamaah']} menuKey="payment" />}>
          <Route path="/payment" element={<PaymentPage />} />
        </Route>
        <Route element={<ProtectedRoute allowedRoles={['agent', 'jamaah']} menuKey="disbursement" />}>
          <Route path="/disbursement" element={<DisbursementPage />} />
        </Route>
        <Route element={<ProtectedRoute allowedRoles={['agent', 'jamaah']} menuKey="voice_doa" />}>
          <Route path="/voice-doa" element={<VoiceDoaPage />} />
        </Route>
        <Route element={<ProtectedRoute menuKey="passport_ocr" />}>
          <Route path="/passport-ocr" element={<PassportOcrPage />} />
        </Route>
        <Route element={<ProtectedRoute allowedRoles={['agent', 'jamaah']} menuKey="shop" />}>
          <Route path="/shop" element={<ShopPage />} />
        </Route>
        <Route element={<ProtectedRoute menuKey="profile" />}>
          <Route path="/profile" element={<ProfilePage />} />
        </Route>

        <Route element={<ProtectedRoute allowedRoles={['super_admin', 'finance']} menuKey="admin_finance" />}>
          <Route path="/admin/finance" element={<FinanceApprovalPage />} />
        </Route>
        <Route element={<ProtectedRoute allowedRoles={['super_admin', 'finance']} menuKey="admin_notifications" />}>
          <Route path="/admin/notifications" element={<NotificationLogsPage />} />
        </Route>

        <Route element={<ProtectedRoute allowedRoles={['logistics', 'super_admin']} menuKey="admin_logistics" />}>
          <Route path="/admin/logistics" element={<LogisticsOrdersPage />} />
        </Route>

        <Route element={<ProtectedRoute allowedRoles={['admin_it', 'super_admin']} menuKey="admin_it" />}>
          <Route path="/admin/it" element={<AdminITPage />} />
        </Route>

        <Route element={<ProtectedRoute allowedRoles={['super_admin']} menuKey="admin_genealogy" />}>
          <Route path="/admin/genealogy" element={<GenealogyAdminPage />} />
          <Route path="/leaderboard" element={<LeaderboardPage />} />
        </Route>
        <Route element={<ProtectedRoute allowedRoles={['super_admin']} menuKey="admin_fraud" />}>
          <Route path="/admin/fraud" element={<FraudMonitorPage />} />
        </Route>
      </Route>
    </Route>

    <Route path="/" element={<Navigate to="/dashboard" replace />} />
    <Route path="*" element={<Navigate to="/dashboard" replace />} />
    </Routes>
  </Suspense>
);

export function App() {
  const { accessToken, user, fetchProfile } = useAuthStore();
  const detectLocaleFromIP = useLangStore((s) => s.detectLocaleFromIP);

  useEffect(() => {
    detectLocaleFromIP();
  }, [detectLocaleFromIP]);

  useEffect(() => {
    if (accessToken && !user) {
      fetchProfile();
    }
  }, [accessToken, user, fetchProfile]);

  return (
    <BrowserRouter>
      <AppRoutes />
      <AnidarChatbot />
    </BrowserRouter>
  );
}

export default App;
