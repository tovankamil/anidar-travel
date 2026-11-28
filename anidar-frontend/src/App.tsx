import React, { useEffect } from 'react';
import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom';
import { useAuthStore } from './store/authStore';
import { ProtectedRoute } from './components/ProtectedRoute';
import { VeylixLayout } from './layouts/VeylixLayout';
import { LoginPage } from './pages/auth/LoginPage';
import { RegisterPage } from './pages/auth/RegisterPage';
import { OverviewPage } from './pages/dashboard/OverviewPage';
import { PaymentPage } from './pages/payment/PaymentPage';
import { DisbursementPage } from './pages/disbursement/DisbursementPage';
import { FinanceApprovalPage } from './pages/admin/FinanceApprovalPage';
import { GenealogyAdminPage } from './pages/admin/GenealogyAdminPage';
import { NotificationLogsPage } from './pages/admin/NotificationLogsPage';
import { FraudMonitorPage } from './pages/admin/FraudMonitorPage';
import { VoiceDoaPage } from './pages/doa/VoiceDoaPage';
import { PassportOcrPage } from './pages/passport/PassportOcrPage';
import { ShopPage } from './pages/shop/ShopPage';
import { LogisticsOrdersPage } from './pages/admin/LogisticsOrdersPage';
import { UmrohPackagesPage } from './pages/packages/UmrohPackagesPage';
import { ProfilePage } from './pages/profile/ProfilePage';

export const AppRoutes: React.FC = () => (
  <Routes>
    <Route path="/login" element={<LoginPage />} />
    <Route path="/register" element={<RegisterPage />} />

    <Route element={<ProtectedRoute />}>
      <Route element={<VeylixLayout />}>
        <Route path="/dashboard" element={<OverviewPage />} />
        <Route path="/packages" element={<UmrohPackagesPage />} />
        <Route path="/payment" element={<PaymentPage />} />
        <Route path="/disbursement" element={<DisbursementPage />} />
        <Route path="/voice-doa" element={<VoiceDoaPage />} />
        <Route path="/passport-ocr" element={<PassportOcrPage />} />
        <Route path="/shop" element={<ShopPage />} />
        <Route path="/profile" element={<ProfilePage />} />

        <Route element={<ProtectedRoute allowedRoles={['super_admin', 'finance']} />}>
          <Route path="/admin/finance" element={<FinanceApprovalPage />} />
          <Route path="/admin/notifications" element={<NotificationLogsPage />} />
        </Route>

        <Route element={<ProtectedRoute allowedRoles={['logistics', 'super_admin']} />}>
          <Route path="/admin/logistics" element={<LogisticsOrdersPage />} />
        </Route>

        <Route element={<ProtectedRoute allowedRoles={['super_admin']} />}>
          <Route path="/admin/genealogy" element={<GenealogyAdminPage />} />
          <Route path="/admin/fraud" element={<FraudMonitorPage />} />
        </Route>
      </Route>
    </Route>

    <Route path="/" element={<Navigate to="/dashboard" replace />} />
    <Route path="*" element={<Navigate to="/dashboard" replace />} />
  </Routes>
);

export function App() {
  const { accessToken, user, fetchProfile } = useAuthStore();

  useEffect(() => {
    if (accessToken && !user) {
      fetchProfile();
    }
  }, [accessToken, user, fetchProfile]);

  return (
    <BrowserRouter>
      <AppRoutes />
    </BrowserRouter>
  );
}

export default App;
